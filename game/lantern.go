package game

import (
	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

const (
	// Centre and top lip of the upright keg in the pair's local frame.
	kegX        = -.224
	kegZ        = -.073
	kegRim      = .643
	lanternBase = kegRim + .026
	lanternSize = .45
	globeY      = lanternBase + .43*lanternSize
)

var lanternGlow = vec{4.4, 1.53, .34}

func (k *cargoPiece) lantern(b assets.AABB) cargoPiece {
	off := mgl32.Rotate3DY(k.yaw).Mul3x1(vec{kegX, 0, kegZ})
	q := shipment{"lantern", k.x + off[0], k.z + off[2], k.yaw + .615, lanternSize, white}
	return q.fit(b)
}

// Only the pearl glass at the middle of the lamp transmits light. Its blue
// reflectance separates it from the enamel and the wires. Keep the brass
// handle and filler out of the mask even at the coarsest texture mip.
func lanternSurface() *gfx.SurfaceGraph {
	g := &gfx.SurfaceGraph{Outputs: map[string]int{}}
	node := func(op string, inputs ...int) int {
		g.Nodes = append(g.Nodes, gfx.PixelNode{Op: op, Inputs: inputs})
		return len(g.Nodes)
	}
	param := func(v float32) int {
		i := node("parameter")
		g.Nodes[i-1].Value = v
		return i
	}
	// The shared daylight switch drives vertex red. Restore the actual
	// red pigment from the texture even when the lantern is off.
	g.Outputs["red"] = node("base_r")
	pale := node("smoothstep", node("multiply", node("subtract", node("base_b"), param(.09)), param(3.1)))
	dy := node("abs", node("subtract", node("world_y"), param(globeY)))
	// Let the frosted globe fall off towards the cap and the outer edge.
	band := node("smoothstep", node("multiply", dy, param(1/(.17*lanternSize))))
	center := node("multiply", node("invert", band), node("facing"))
	glass := node("multiply", node("step", dy, param(.164*lanternSize)), node("mix", param(.25), param(1), center))
	gain := node("multiply", node("vertex_r"), node("multiply", glass, pale))
	for i, ch := range []string{"glow.red", "glow.green", "glow.blue"} {
		g.Outputs[ch] = node("multiply", gain, param(lanternGlow[i]))
	}
	return g
}

func (s *harbor) placeLantern(k cargoPiece) {
	p := s.kegLamp
	if p.mesh == 0 {
		return
	}
	// Three planks span the raised rim and clear the valve underneath.
	rot := mgl32.HomogRotate3DY(k.yaw)
	for i := -1; i <= 1; i++ {
		at := vec{p.x, (kegRim + lanternBase) / 2, p.z}.Add(rot.Col(2).Vec3().Mul(.107 * float32(i)))
		s.add(s.cube, s.wood, cream, at, vec{.214, .013, .052}, rot)
	}
	s.objects = append(s.objects, gfx.Instance{Mesh: p.mesh, Material: p.material, Color: white.Vec4(1), Transform: p.transform})
	s.lights = append(s.lights, gfx.Light{Type: gfx.LightPoint, Position: vec{p.x, globeY, p.z}, Color: filament, Intensity: .28, Range: 2.15, Radius: .085})
}

func kegRain(v mgl32.Vec2, rim float32) float32 {
	d := v.Sub(mgl32.Vec2{kegX, kegZ})
	if d.LenSqr() < .096*.096 {
		return lanternBase + .82*lanternSize
	}
	if mgl32.Abs(d[0]) <= .214 && mgl32.Abs(d[1]) <= .159 {
		return lanternBase
	}
	return rim
}
