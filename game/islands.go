package game

import (
	"math"
	"math/rand/v2"

	"github.com/trogonengine/trogon/core/contracts/gfx"
	"github.com/trogonengine/trogon/render"
	"github.com/trogonengine/trogon/render/landform"
	"github.com/trogonengine/trogon/render/surfaces"
)

// Keep the mesh origin outside the street reflection probe.
const coastZ = -78

// Each shelf holds the same heights used by the shoreline shader. Only
// the visible part of the shelf needs triangles, including one submerged
// ring so waves can reveal the tide line.
type shelf struct {
	x, z, step   float32
	cols, rows   int
	heights, sky []float32
}

type summit struct{ x, z, width, depth, skew, height float32 }

func coastNoise(x, z float32) float32 {
	ix, iz := int32(math.Floor(float64(x))), int32(math.Floor(float64(z)))
	u, v := x-float32(ix), z-float32(iz)
	u, v = u*u*(3-2*u), v*v*(3-2*v)
	hash := func(a, b int32) float32 {
		h := uint32(a)*0x8da6b343 + uint32(b)*0xd8163841
		h = (h ^ (h >> 16)) * 0x7feb352d
		h = (h ^ (h >> 15)) * 0x846ca68b
		return float32(int32(h^(h>>16))) / 2147483648
	}
	return (1-v)*((1-u)*hash(ix, iz)+u*hash(ix+1, iz)) + v*((1-u)*hash(ix, iz+1)+u*hash(ix+1, iz+1))
}

// Broad warped ridges and narrow drainage cuts. Blend overlapping lobes
// to give each spur its own saddle instead of seams between cones.
func ridgeHeight(x, z float32, peaks []summit) float32 {
	u := x + 1.23*coastNoise(x*.18, z*.16) + .21*coastNoise(x*.66, z*.41)
	v := z + 1.51*coastNoise(z*.14, x*.13) + .27*coastNoise(z*.36, x*.53)
	var h float32
	for _, p := range peaks {
		dx := (u - p.x) / p.width
		dz := (v - p.z - (u-p.x)*p.skew) / p.depth
		q := 1 - dx*dx - dz*dz
		if q <= 0 {
			continue
		}
		a := p.height * q * float32(math.Sqrt(float64(q)))
		overlap := max(0, 1-float32(math.Abs(float64(h-a)))*.56)
		h = max(h, a) + .42*overlap*overlap
	}
	// Ribs follow the fall of the rock. Cut narrow clefts across the
	// exposed faces and let them disappear near the foot of the slope.
	joint := coastNoise(u*.64+v*.21, v*.12) + .27*coastNoise(x*1.4, z*.39)
	gully := ease(1 - 4*float32(math.Abs(float64(joint))))
	crags := .081*coastNoise(u*.28, v*.31) - .069*gully + .024*coastNoise(u*.96, v*.69)
	// Beds exposed on the seaward faces descend gently along the bay.
	// Broad ledges break up the slope without carving steps into the beach.
	strata := .19 * float32(math.Sin(float64(h*2.84+x*.61+v*.21))) * min(1, h*.32)
	// Let the shelves taper into deep water, without a rectangular
	// change in wave strength at the edge of a grid.
	drop := max(0, 1-h)
	return h*(1+crags) + strata - 6.22*drop*drop + min(1, h)*(.16*coastNoise(x*2, z*2)+.096*coastNoise(z*4, x*4)) - 1.78
}

// Keep separate bounds so the harbour lights reject distant terrain
// before submitting casters to each shadow map.
func (s *harbor) islands() []*gfx.MeshData {
	var parts []*gfx.MeshData
	s.shelves = nil
	add := func(x, z, step float32, cols, rows int, peaks ...summit) {
		a := shelf{x: x, z: z, step: step, cols: cols, rows: rows, heights: make([]float32, cols*rows)}
		for j := range rows {
			for i := range cols {
				wx, wz := x+float32(i)*step, z+float32(j)*step
				h := ridgeHeight(wx, wz, peaks)
				if s.stage != nil {
					for _, b := range s.stage.Sculpt {
						h += b.Height(wx, wz)
					}
				}
				a.heights[j*cols+i] = h
			}
		}
		// The terrain, tree placement and seabed all use this same eroded field.
		if err := landform.Erode(a.heights, cols, step, .92, 5); err != nil {
			panic(err)
		}
		sky, err := landform.SkyView(a.heights, cols, step, 12)
		if err != nil {
			panic(err)
		}
		a.sky = sky
		m := &gfx.MeshData{Label: "coastal range", Format: gfx.MeshPosNormalUVTangentUV1Color}
		a.mesh(m)
		parts = append(parts, m)
		s.shelves = append(s.shelves, a)
	}
	add(-60, -77, .166, 369, 229,
		summit{-44, -57, 16, 10, .28, 9},
		summit{-29, -60, 18, 12, -.29, 10.9},
		summit{-22, -54, 13, 9, .32, 7.2},
		summit{-16, -55, 10, 6, -.44, 4.8},
		summit{-10, -53, 6, 5, -.14, 3.1},
		summit{-34, -46, 11, 5, -.24, 3.7})
	add(3, -92, .17, 392, 274,
		summit{44, -72, 22, 13, .17, 12.7},
		summit{35, -69, 13, 12, .39, 15.2},
		summit{27, -66, 13, 11, .28, 8.3},
		summit{18, -68, 11, 9, .34, 6.1},
		summit{14, -61, 11, 5, .26, 3.6},
		summit{16.8, -56.5, 3.85, 2.48, -.18, 2.49},
		summit{30, -54, 16, 6, .24, 4.7})
	add(-145, -158, .91, 316, 97,
		summit{-83, -119, 46, 28, -.1, 16},
		summit{-48, -122, 39, 21, .13, 22},
		summit{-27, -114, 27, 18, -.25, 13},
		summit{8, -131, 39, 22, .22, 8},
		summit{22, -122, 21, 15, .34, 12},
		summit{46, -130, 30, 22, -.17, 19},
		summit{76, -114, 42, 19, -.1, 13})
	// The market sits in a saddle. Leave space between the two spurs
	// for the quay, the square and its retaining walls.
	add(-63, -14, .28, 451, 342,
		summit{-35, 18, 21, 23, .06, 9.6},
		summit{-26, 42, 24, 24, .27, 14.1},
		summit{-11, 51, 23, 19, .11, 10.7},
		summit{9, 53, 22, 25, -.29, 9.3},
		summit{29, 42, 20, 27, -.18, 14.8},
		summit{37, 17, 23, 25, -.14, 11.6})
	add(-153, 80, .94, 326, 111,
		summit{-87, 127, 56, 41, .1, 23},
		summit{-45, 122, 45, 31, -.17, 31},
		summit{-20, 118, 27, 24, .26, 21},
		summit{5, 130, 44, 38, -.03, 18},
		summit{46, 114, 41, 25, .18, 28},
		summit{84, 130, 53, 36, -.09, 20})
	return parts
}

func (a shelf) mesh(m *gfx.MeshData) {
	ids := make([]uint32, len(a.heights))
	w := a.cols
	for j := 1; j < a.rows-1; j++ {
		for i := 1; i < w-1; i++ {
			k := j*w + i
			x, y, z := a.x+float32(i)*a.step, a.heights[k], a.z+float32(j)*a.step
			if y < -1.15 && max(a.heights[k-1], a.heights[k+1], a.heights[k-w], a.heights[k+w], a.heights[k-w-1], a.heights[k+w+1]) < -.74 {
				continue
			}
			dx, dz := a.heights[k+1]-a.heights[k-1], a.heights[k+w]-a.heights[k-w]
			n := vec{-dx, 2 * a.step, -dz}.Normalize()
			t := vec{2 * a.step, dx, 0}.Normalize()
			// Broken granite on steep faces, sunlit leaves on shelves,
			// and a darker band of damp stone around the high-water mark.
			span := min(5, i, w-1-i, j, a.rows-1-j)
			slope := vec{a.heights[k-span] - a.heights[k+span], 2 * a.step * float32(span), a.heights[k-span*w] - a.heights[k+span*w]}.Normalize()
			grain := coastNoise(x*6.3, z*6.3)
			patch := coastNoise(x*.65, z*.56)
			green := coverFraction(x, y, z, slope[1])
			granite := coastNoise(x*2.6-.22*y, z*1.7+.4*y)
			seam := coastNoise(x*.48, y*3.7+x*.64+z*.22)
			// Vary mineral colour along inclined bedding planes. Reserve
			// directional highlights for the moving sun and the normal map.
			vein := ease(.45 + 1.65*seam + .52*granite)
			stone := blend(vec{.127, .143, .154}, vec{.29, .226, .175}, vein).Mul(.87 + .13*grain + .23*patch + .16*granite)
			canopy := vec{.033, .078, .049}.Add(vec{.018, .03, .008}.Mul(patch)).Mul(.92 + .35*grain)
			c := stone.Mul(1 - green).Add(canopy.Mul(green))
			// Screen the sky in gullies at two scales.
			for _, r := range []int{1, span} {
				cover := (a.heights[k-r] + a.heights[k+r] + a.heights[k-r*w] + a.heights[k+r*w] - 4*y) / (4 * float32(r) * a.step)
				c = c.Mul(min(1.24, max(.45, 1-.69*cover)))
			}
			c = c.Mul((.26 + .74*ease((y+.38)*2.1)) * (.28 + .79*a.sky[k]))
			ids[k] = uint32(len(m.Vertices)/gfx.MeshExtraVertexFloats) + 1
			m.Vertices = append(m.Vertices, x, y, z-coastZ, n[0], n[1], n[2], x, z, t[0], t[1], t[2], -1, 0, 0, c[0], c[1], c[2], 1)
			nw, sw, se, ne := ids[k-w-1], ids[k-1], ids[k], ids[k-w]
			if nw != 0 && sw != 0 && ne != 0 {
				m.Indices = append(m.Indices, nw-1, sw-1, se-1, nw-1, se-1, ne-1)
			}
		}
	}
}

// The colour of the ground and the distribution of crowns follow the
// same breaks in the cliffs. Leave a strip of bare rock above the tide.
func coverFraction(x, y, z, up float32) float32 {
	density := up - .53 + .15*coastNoise(x*.65, z*.56) + .22*coastNoise(x*.17, z*.19)
	return ease(.48+4*density) * ease((y+.2)*2.1)
}

// Two bent, intersecting leaf sprays per crown. A shared centre column
// rounds the canopy and the root stays fixed as the wind moves its tips.
const sprayVertices = 9

func (a shelf) forest() *gfx.MeshData {
	m := &gfx.MeshData{Label: "coastal forest", Format: gfx.MeshPosNormalUVTangentUV1Color}
	if a.step > .3 {
		return m
	}
	rng := rand.New(rand.NewPCG(392, uint64(a.cols)))
	const span = 5
	for j := span; j < a.rows-2*span; j += span {
		for i := span; i < a.cols-2*span; i += span {
			col, row := i+rng.IntN(span), j+rng.IntN(span)
			x, z := a.x+float32(col)*a.step, a.z+float32(row)*a.step
			k := row*a.cols + col
			y := a.heights[k]
			if y < -.12 || (x-16.8)*(x-16.8)+(z+56.2)*(z+56.2) < 3.6 {
				continue
			}
			dx := a.heights[k-span] - a.heights[k+span]
			dz := a.heights[k-span*a.cols] - a.heights[k+span*a.cols]
			n := vec{dx, 2 * a.step * span, dz}.Normalize()
			cover := coverFraction(x, y, z, n[1])
			if rng.Float32() >= .92*cover {
				continue
			}
			h := (.57 + .83*rng.Float32()) * (.47 + .49*cover + .18*coastNoise(x*.43, z*.58))
			width := h * (1.09 + .68*rng.Float32())
			warm := rng.Float32()
			grove := coastNoise(x*.26, z*.27)
			tint := vec{.37 + .39*warm, .49 + .21*warm, .69 - .21*warm}.Mul((.39 + .61*a.sky[k]) * (.92 + .25*grove))
			angle := rng.Float64()*math.Pi/2 - math.Pi/4
			for b := range 2 {
				sn, cs := math.Sincos(angle + float64(b)*math.Pi/2)
				t := vec{float32(cs), 0, float32(sn)}
				side := vec{-t[2], 0, t[0]}
				tip := h * (.86 + .29*rng.Float32())
				start := uint32(len(m.Vertices) / gfx.MeshExtraVertexFloats)
				for q := range sprayVertices {
					u, v := float32(q%3)*.5, float32(q/3)*.5
					edge := 2*u - 1
					arch := 1 - edge*edge
					lift := tip * v * (.83 + .17*arch + edge*(warm-.5)*.21)
					p := vec{x, y - .14 + lift, z - coastZ}.Add(t.Mul(edge * width * (.36 + .16*v)))
					p = p.Add(side.Mul(tip * v * (.11 + .48*arch*(1.35-v))))
					normal := side.Mul(.72).Add(t.Mul(edge * .85)).Add(vec{0, .14 + v*1.16, 0}).Normalize()
					tangent := t.Sub(normal.Mul(normal.Dot(t))).Normalize()
					c := tint.Mul((.23 + v*.83) * (.80 + .2*arch))
					m.Vertices = append(m.Vertices, p[0], p[1], p[2], normal[0], normal[1], normal[2], u, v, tangent[0], tangent[1], tangent[2], 1, 0, 0, c[0], c[1], c[2], 1)
					if q%3 != 0 && q >= 3 {
						end := start + uint32(q)
						m.Indices = append(m.Indices, end-4, end-3, end-1, end-1, end-3, end)
					}
				}
			}
		}
	}
	return m
}

func (s *harbor) seabed(x, z float32) float32 {
	bed := float32(-8)
	for _, a := range s.shelves {
		u, v := (x-a.x)/a.step, (z-a.z)/a.step
		if u < 0 || v < 0 || u >= float32(a.cols-1) || v >= float32(a.rows-1) {
			continue
		}
		i, j := int(u), int(v)
		u -= float32(i)
		v -= float32(j)
		row := a.heights[i+j*a.cols:]
		bed = max(bed, (1-v)*((1-u)*row[0]+u*row[1])+v*((1-u)*row[a.cols]+u*row[a.cols+1]))
	}
	return bed
}

// Fine weathering lives in a repeating texture, independent of the
// terrain tessellation. The three projections also cover vertical faces.
func paintedCoast() (surfaces.Set, error) {
	const n = 512
	raw := make([]byte, 4*n*n)
	for i := range n * n {
		u, v := float32(i%n)/n, float32(i/n)/n
		// Blend opposite edges of the same noise field to tile it.
		var l float32
		for j, f := range [...]float32{6, 13, 26, 52, 105, 214} {
			x, y := u*f, v*f
			q := (1-v)*((1-u)*coastNoise(x, y)+u*coastNoise(x-f, y)) + v*((1-u)*coastNoise(x, y-f)+u*coastNoise(x-f, y-f))
			l += q * [...]float32{.13, .21, .28, .23, .17, .09}[j]
		}
		a := byte(255 * max(.09, min(1, .71+l*.52)))
		raw[4*i], raw[4*i+1], raw[4*i+2], raw[4*i+3] = a, a, a, 255
	}
	return relief("coastal rock", n, raw, 1.65, .86)
}

func (s *harbor) coastalMaterial(r *render.Renderer) error {
	var set surfaces.Set
	var err error
	brightness := float32(1.82)
	if s.painted {
		set, err = paintedCoast()
	} else {
		set, err = scan("rock_face_03")
		brightness = 3.5
	}
	if err != nil {
		return err
	}
	maps, err := set.Upload(r)
	if err != nil {
		return err
	}
	// Reuse the quarry grain on cut stone, balancing the warm rock
	// scan to a neutral limestone before applying each block's tint.
	gain := vec{2.03, 3.08, 5.06}
	if s.painted {
		gain = white
	}
	s.limestone, err = r.CreateMaterial(&gfx.MaterialDesc{
		Label: "worn promenade stone", Textures: maps,
		Params:  gfx.MaterialParams{BaseColor: gain.Vec4(1), Roughness: .87, NormalScale: .31},
		Surface: &gfx.SurfaceGraph{UVScale: .81, Detail: .18},
	})
	if err != nil {
		return err
	}
	g := indoors(&gfx.SurfaceGraph{Triplanar: true, UVScale: .31})
	// Carry a fraction of the open-sky bounce into shaded gullies,
	// beyond the reach of the street reflection probe.
	g.Nodes = append(g.Nodes, gfx.PixelNode{Op: "parameter", Value: .22})
	for i, c := range []string{"red", "green", "blue"} {
		k := 3 + 4*i
		g.Nodes = append(g.Nodes, gfx.PixelNode{Op: "vertex_" + c[:1]}, gfx.PixelNode{Op: "base_" + c[:1]}, gfx.PixelNode{Op: "multiply", Inputs: []int{k, k + 1}}, gfx.PixelNode{Op: "multiply", Inputs: []int{2, k + 2}})
		g.Outputs["glow."+c] = len(g.Nodes)
	}
	s.cliff, err = r.CreateMaterial(&gfx.MaterialDesc{Label: "granite and forest", Surface: g, Textures: maps, Params: gfx.MaterialParams{BaseColor: white.Mul(brightness).Vec4(1), Roughness: 1}})
	return err
}
