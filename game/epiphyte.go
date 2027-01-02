package game

import (
	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// In crown space the sawn limb faces +Z. Sink the tips of the aerial
// roots into the bark and let the new growth lean out towards the light.
func (s *harbor) attachOrchid(tree mgl32.Mat4, orchid treeModel) {
	scale := float32(.56) / orchid.height
	tr := tree.Mul4(mgl32.Translate3D(-.022, 1.625, .77)).
		Mul4(mgl32.HomogRotate3DX(.33)).
		Mul4(mgl32.HomogRotate3DY(.32)).
		Mul4(mgl32.HomogRotate3DZ(.11)).
		Mul4(mgl32.Scale3D(scale, scale, scale)).
		Mul4(mgl32.Translate3D(-orchid.base[0], -orchid.base[1], -orchid.base[2]))
	s.tropical = append(s.tropical, gfx.Instance{Mesh: orchid.mesh, Material: orchid.material, Transform: tr, Color: vec{.68, .60, .70}.Vec4(1)})
}

// Limit the small spurs that poke through the paving. Apply this before
// editor strokes and erosion so the ground and its collision surface agree.
func promenadeBank(x, z, y float32) float32 {
	if x < -18.65 || x > -16.5 || z < 12.5 || z > 17.55 {
		return y
	}
	edge := -18.06 + .163*(z-14)
	grade := max(float32(-.15), (edge-x)*.72)
	w := ease((z-12.5)*2) * ease((17.55-z)*2)
	return y - w*max(0, y-grade)
}

// Two broken outcrops at the base of the bank. Reuse the same block,
// exposing different strata and leaving room for the low rosettes.
var graniteSites = [...]struct {
	x, z, height, heading, depth float32
}{
	{-18.76, 12.16, .39, 1.82, .55},
	{-18.63, 12.47, .18, -.61, .61},
	{-18.29, 13.33, .24, .52, .57},
	{-18.19, 13.87, .47, 1.39, .53},
	{-18.08, 14.27, .16, -1.6, .40},
	{-18.04, 14.46, .14, 2.23, .51},
	{-17.93, 15.63, .28, -1.34, .63},
	{-17.91, 16.29, .44, 2.48, .68},
	{-17.62, 16.55, .15, 1.04, .44},
}

func (s *harbor) placeGranite(block treeModel) {
	for _, p := range graniteSites {
		y := s.seabed(p.x, p.z)
		if y < -.09 {
			continue
		}
		scale := p.height / block.height
		tr := mgl32.Translate3D(p.x, y-p.depth*p.height, p.z).
			Mul4(mgl32.HomogRotate3DY(p.heading)).
			Mul4(mgl32.HomogRotate3DZ(.15 * p.heading)).
			Mul4(mgl32.Scale3D(scale, scale, .8*scale)).
			Mul4(mgl32.Translate3D(-block.base[0], -block.base[1], -block.base[2]))
		s.tropical = append(s.tropical, gfx.Instance{Mesh: block.mesh, Material: block.material, Transform: tr, Color: vec{.53, .60, .47}.Mul(.85 + p.height*.57).Vec4(1)})
	}
}

// The close fork occupies only a few pixels in the original tree atlas.
// Lay a finer grain across UV seams in world metres. Restrict it to the
// brown part of the lower trunk so fruit, leaves and sprays stay intact.
func mangoSurface() *gfx.SurfaceGraph {
	g := foliageExposure()
	node := func(op string, inputs ...int) int {
		g.Nodes = append(g.Nodes, gfx.PixelNode{Op: op, Inputs: inputs})
		return len(g.Nodes)
	}
	val := func(k float32) int {
		g.Nodes = append(g.Nodes, gfx.PixelNode{Op: "parameter", Value: k})
		return len(g.Nodes)
	}
	mul := func(a, b int) int { return node("multiply", a, b) }
	add := func(a, b int) int { return node("add", a, b) }
	sub := func(a, b int) int { return node("subtract", a, b) }
	x, y, z := node("world_x"), node("world_y"), node("world_z")
	r, green, b := node("base_r"), node("base_g"), node("base_b")
	brown := node("smoothstep", mul(val(40), add(val(.008), sub(r, green))))
	low := node("smoothstep", sub(val(3.65), y))
	mask := mul(low, mul(brown, node("step", r, val(.56))))
	// Warp longer vertical fissures with short cross-grain breaks.
	u := add(z, mul(x, val(.68)))
	v := add(y, mul(sub(z, x), val(.27)))
	warp := node("noise", mul(u, val(17)), mul(v, val(9)))
	grain := node("noise", add(mul(u, val(82)), mul(warp, val(2.4))), mul(v, val(13)))
	grit := node("noise", mul(sub(z, x), val(188)), mul(v, val(116)))
	edge := node("abs", sub(add(grain, mul(grit, val(.23))), val(.60)))
	crack := node("invert", node("smoothstep", mul(edge, val(8))))
	detail := add(sub(mul(grit, val(.71)), val(.32)), sub(mul(grain, val(.32)), mul(crack, val(.70))))
	shade := add(val(1), mul(detail, mask))
	g.Outputs["red"] = mul(r, shade)
	g.Outputs["green"] = mul(green, shade)
	g.Outputs["blue"] = mul(b, shade)
	return g
}
