package game

import (
	"math"
	"math/rand/v2"

	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// Peonies have a tightly folded centre. The zinc pail's imported mesh
// supplies the large guard petals. Fill each cup with overlapping shorter
// petals, using the centres of the nine colour clusters in peonias.glb.
func peonyPetals() *gfx.MeshData {
	m := &gfx.MeshData{Label: "peony petals", Format: gfx.MeshPosNormalUVTangentUV1Color}
	blush := vec{.92, .385, .493}
	coral := vec{.93, .149, .114}
	berry := vec{.49, .013, .082}
	heads := [...]struct {
		center, axis, tint vec
		radius             float32
	}{
		{vec{.109, .326, -.016}, vec{.7, .68, .1}, blush, .038},
		{vec{.122, .269, .031}, vec{.83, .24, .57}, berry, .038},
		{vec{.033, .355, .022}, vec{.18, .87, .61}, berry, .044},
		{vec{-.103, .258, .047}, vec{-.73, .26, .7}, berry, .043},
		{vec{-.072, .338, .017}, vec{-.45, .72, .66}, coral, .043},
		{vec{-.011, .301, .101}, vec{-.09, .54, .85}, blush, .044},
		{vec{.069, .252, .11}, vec{.36, .21, .92}, coral, .042},
		{vec{-.078, .214, .139}, vec{-.39, -.12, .92}, blush, .043},
		{vec{.021, .279, -.12}, vec{.23, .43, -.87}, coral, .043},
	}
	rng := rand.New(rand.NewPCG(203, 44))
	for _, h := range heads {
		axis := h.axis.Normalize()
		x := axis.Cross(vec{0, 1, 0}).Normalize()
		y := axis.Cross(x)
		for row, count := range [...]int{8, 7, 5, 3} {
			f := float32(row) / 3
			for j := range count {
				phase := rng.Float32() * 2 * math.Pi
				a := float32(j)*2*math.Pi/float32(count) + 1.43*f + .135*rng.Float32()
				radial := sweepAngle(x, y, a)
				side := axis.Cross(radial)
				color := h.tint.Mul(.64 + .32*rng.Float32())
				height := .74 + .284*f + .107*rng.Float32()
				reach := .82 - .66*f + .06*rng.Float32()
				coloredPatch(m, 4, 4, func(u, v float32) (vec, vec) {
					edge := 2*v - 1
					fold := edge * edge
					flare := u * (1 - u)
					width := (.42 - .23*f) * (.25 + .53*u + 1.49*flare)
					r := reach*(.62+.23*u+1.1*flare-.162*fold) + .135*edge*u
					lift := height*(.22+.78*u) - .088*u*fold + .038*u*plantSin(phase+6*edge)
					point := radial.Mul(r).Add(side.Mul(width * edge)).Add(axis.Mul(lift))
					tint := blend(color, white, .047*u*u).Mul(.54 + .46*u)
					return h.center.Add(point.Mul(h.radius)), tint
				})
			}
		}
	}
	return m
}
