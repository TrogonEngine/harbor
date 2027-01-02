package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render/lighting/dynamicgi/windfield"
)

const pennantSections = 20

func mastPennant() *gfx.MeshData {
	m := &gfx.MeshData{Label: "masthead wind pennant", Format: gfx.MeshPosNormalUVTangentUV1Color}
	for i := range pennantSections + 1 {
		u := float32(i) / pennantSections
		col := vec{.72, .044, .016}
		if i == 0 || i == 4 || i == 5 {
			col = cream
		}
		for _, side := range []float32{-1, 1} {
			y := side * (.131 - .126*u)
			m.Vertices = append(m.Vertices, u, y, 0, 0, 0, 1, u, y+.5, 1, 0, 0, 1, 0, 0, col[0], col[1], col[2], 1)
			m.Skin = append(m.Skin, gfx.Influence{Joints: [4]uint16{uint16(i)}, Weights: [4]float32{1}})
		}
		if i != 0 {
			k := uint32(i * 2)
			m.Indices = append(m.Indices, k-2, k, k+1, k-2, k+1, k-1)
		}
	}
	return m
}

// A narrow wind indicator has only one fixed edge. Bend a strip of
// constant length along the local flow, letting it drape in a lull.
func flyPennant(p *gfx.FramePacket, o *gfx.Instance) {
	var joints []mgl32.Mat4
	o.Palette, joints = p.AddPalette(pennantSections + 1)
	origin := o.Transform.Col(3).Vec3()
	up := o.Transform.Col(1).Vec3().Normalize()
	w := p.Environment.Wind
	field := windfield.Pack(w)
	inv := o.Transform.Inv()
	// Inverting a rigid transform with cofactors can round w to
	// 0.99999994. Keep the joint affine even after a long voyage.
	inv[3], inv[7], inv[11], inv[15] = 0, 0, 0, 1
	at := origin
	for i := range joints {
		u := float32(i) / pennantSections
		flow := windfield.Offset(&field, gfx.WindBend{Sway: 1, Flutter: .22}, at, 0, 1).Sub(at)
		breeze := flow.Sub(up.Mul(flow.Dot(up)))
		speed := breeze.Len()
		// In still air the strip hangs down in its last prevailing
		// direction instead of flipping with the deck heading.
		dir := vec{2.1, 0, 6.85}
		dir = dir.Sub(up.Mul(dir.Dot(up))).Normalize()
		if speed > .001 {
			dir = breeze.Mul(1 / speed)
		}
		cross := dir.Cross(up)
		sn, cs := math.Sincos(float64(12*u - 16*w.Seconds + .26*origin[2]))
		lift := ease(speed / .38)
		along := dir.Mul(.035 + speed).Add(cross.Mul(.31 * speed * u * float32(sn))).Add(up.Mul(.11*u*lift*float32(cs) - u*(.25-.19*lift))).Normalize()
		out := along.Cross(up).Normalize()
		across := out.Cross(along)
		m := mgl32.Mat4FromCols(along.Vec4(0), across.Vec4(0), out.Vec4(0), at.Sub(along.Mul(u)).Vec4(1))
		joints[i] = inv.Mul4(m)
		at = at.Add(along.Mul(1.0 / pennantSections))
	}
}
