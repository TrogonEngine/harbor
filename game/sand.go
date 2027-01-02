package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render/scene/surfaces"
)

// Reuse the actual eroded triangles rather than floating a second sheet
// above the tideline. Vertices shared with the bluff keep identical positions,
// normals and sky occlusion on both sides of the material boundary.
func splitStrand(terrain *gfx.MeshData) *gfx.MeshData {
	return takeSand(terrain, "foreshore", false)
}

// Only subdivide the two stretches that receive footsteps. Shells and
// offshore geometry stay outside the displacement pass.
func takeSand(terrain *gfx.MeshData, label string, soft bool) *gfx.MeshData {
	shore := &gfx.MeshData{Label: label, Format: terrain.Format}
	stride := terrain.Format.Floats()
	remap := make([]uint32, len(terrain.Vertices)/stride)
	kept := terrain.Indices[:0]
	for i := 0; i < len(terrain.Indices); i += 3 {
		tri := terrain.Indices[i : i+3]
		p := terrain.Vertices[int(tri[0])*stride:]
		x, z := mgl32.Abs(p[0]), p[2]+coastZ
		selected := z <= -8 && p[1] <= 1.14
		if soft {
			selected = x >= 5.65 && x < 19.48 && z > -22.42 && z < -15.74
		}
		if !selected {
			kept = append(kept, tri...)
			continue
		}
		for _, src := range tri {
			if remap[src] == 0 {
				remap[src] = uint32(len(shore.Vertices)/stride) + 1
				start := int(src) * stride
				shore.Vertices = append(shore.Vertices, terrain.Vertices[start:start+stride]...)
			}
			shore.Indices = append(shore.Indices, remap[src]-1)
		}
	}
	terrain.Indices = kept
	return shore
}

// Fold the fine ripples and the coarser shell beds into a single
// texture set. The height term lets high grains show through the drift.
func beachFinish() (surfaces.Set, error) {
	fine, err := scan("aerial_beach_01")
	if err != nil {
		return surfaces.Set{}, err
	}
	coarse, err := scan("coast_sand_01")
	if err != nil {
		return surfaces.Set{}, err
	}
	mask := make([]byte, int(fine.Color.Width)*int(fine.Color.Height))
	for i := range mask {
		mask[i] = 116
	}
	set, err := fine.Blend(surfaces.Layer{Finish: coarse, Mask: mask, HeightBias: .48, Transition: .84})
	if err == nil {
		limitTexture(&set.Packed, 512)
	}
	return set, err
}

// Run the mineral texture across the whole beach. A wind-dried patch
// is rough, while a thin film near sea level reflects the sky. Basing
// the edge on elevation keeps the sheen inside hollows between waves.
func tidalSurface() *gfx.SurfaceGraph {
	g := &gfx.SurfaceGraph{OceanCaustics: true, UVScale: .296, Parallax: .004, Outputs: make(map[string]int)}
	node := func(op string, inputs ...int) int {
		g.Nodes = append(g.Nodes, gfx.PixelNode{Op: op, Inputs: inputs})
		return len(g.Nodes)
	}
	value := func(x float32) int {
		g.Nodes = append(g.Nodes, gfx.PixelNode{Op: "parameter", Value: x})
		return len(g.Nodes)
	}
	mul := func(a, b int) int { return node("multiply", a, b) }
	add := func(a, b int) int { return node("add", a, b) }
	x, y, z := node("world_x"), node("world_y"), node("world_z")
	mottling := node("noise", mul(x, value(1.4)), mul(z, value(3.9)))
	elevation := add(y, add(value(.292), mul(mottling, value(.084))))
	dry := node("smoothstep", mul(elevation, value(4.6)))
	// The seabed has no air interface. Its specular highlight belongs
	// to the water surface above it, not the sand an entire metre below.
	under := node("smoothstep", mul(add(value(seaLevel+.03), mul(y, value(-1))), value(6.25)))
	g.Outputs["roughness"] = mul(node("roughness_map"), add(add(value(.46), mul(dry, value(.47))), mul(under, value(.54))))
	g.Outputs["weather_exposure"] = mul(dry, value(.55))
	flecks := node("noise", mul(x, value(154)), mul(z, value(154)))
	tint := mul(add(value(.83), mul(mottling, value(.32))), add(value(.81), mul(flecks, value(.38))))
	// Balance the iron-rich scan with lighter quartz. Raise the dark
	// end a little to keep the grain visible under the water film.
	for i, c := range []string{"red", "green", "blue"} {
		gain := vec{1.68, 1.79, 1.74}[i]
		quartz := vec{.118, .091, .071}[i]
		grain := add(mul(node("base_"+c[:1]), value(gain)), value(quartz))
		albedo := mul(grain, node("vertex_"+c[:1]))
		g.Outputs[c] = mul(albedo, tint)
		g.Outputs["glow."+c] = mul(albedo, mul(dry, value(.067)))
	}
	return g
}

// Shell fragments and flat pebbles gather in short pockets along the
// previous tide line. Use one indexed batch with the beach, no instances
// or separate shadow draws. Embed their perimeter into the actual surface.
func (a shelf) tideDebris(m *gfx.MeshData) {
	if len(m.Indices) == 0 {
		return
	}
	r := rand.New(rand.NewPCG(441, 893))
	for _, side := range []float32{-1, 1} {
		for group := range 54 {
			x := side * (6.71 + float32(group)*.43 + .29*r.Float32())
			advance := 2.32 - .32*coastNoise(x*.68, 1.2) + .29*(r.Float32()-.5)
			if group%4 == 0 {
				advance += 1.58 + 1.31*r.Float32()
			}
			if group%7 == 0 {
				advance -= 1.25
			}
			count := 3 + r.IntN(11)
			for range count {
				px := x + .91*(r.Float32()-.5)
				pz := beachLine(px) + advance + .503*(r.Float32()-.5)
				y := a.faceHeight(px, pz)
				if y < seaLevel+.065 || y > .61 || mgl32.Abs(px) < 6.48 {
					continue
				}
				radius := .015 + .051*r.Float32()*r.Float32()
				if r.Float32() < .093 {
					radius *= 1.81
				}
				c := []vec{{1.27, 1.18, 1.01}, {.134, .104, .083}, {.655, .419, .235}, {.24, .199, .152}, {1.1, .82, .56}}[r.IntN(5)]
				yaw := r.Float64() * math.Pi * 2
				// The high point is off-centre, leaving one exposed lip.
				axis := groveDir(yaw)
				across := vec{axis[2], 0, -axis[0]}
				start := uint32(len(m.Vertices) / gfx.MeshExtraVertexFloats)
				for j := range 7 {
					u, v := float32(.22), float32(.03)
					if j > 0 {
						sn, cs := math.Sincos(float64(j) * math.Pi / 3)
						u, v = float32(cs), float32(sn)
					}
					q := vec{px, 0, pz}.Add(axis.Mul(radius * u)).Add(across.Mul(radius * .68 * v))
					h := a.faceHeight(q[0], q[2])
					n := vec{0, 1, 0}
					color := c
					if j == 0 {
						h += radius * (.38 + .38*r.Float32())
					} else {
						h -= .002
						n = n.Add(axis.Mul(u * 1.48)).Add(across.Mul(v * 1.48)).Normalize()
						color = c.Mul(.51)
					}
					t := vec{n[1], -n[0], 0}.Normalize()
					m.Vertices = append(m.Vertices, q[0], h, q[2]-coastZ, n[0], n[1], n[2], q[0], q[2], t[0], t[1], t[2], -1, 0, 0, color[0], color[1], color[2], 1)
					if j > 0 {
						m.Indices = append(m.Indices, start, start+uint32(j), start+uint32(j%6)+1)
					}
				}
			}
		}
	}
}
