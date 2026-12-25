package game

import (
	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/core/contracts/gfx"
)

// Build a low-frequency model once. Large plaster and timber surfaces set
// the colour of bounced light. The lamps already supply their own flux.
// Hull transforms are added after buoyancy on each extraction.
func (s *harbor) buildBounceGeometry() {
	s.bounce = s.bounce[:0]
	add := func(model mgl32.Mat4, color vec) {
		s.bounce = append(s.bounce, gfx.Instance{Mesh: s.cube, Transform: model, Color: color.Vec4(1)})
	}
	slab := func(pos, half, color vec) {
		add(mgl32.Translate3D(pos[0], pos[1], pos[2]).Mul4(mgl32.Scale3D(half[0], half[1], half[2])), color)
	}
	slab(vec{0, -.13, -2.4}, vec{6, .13, 16.8}, vec{.23, .22, .19})
	slab(vec{0, seaLevel - .2, -51}, vec{60, .2, 31.8}, vec{.025, .10, .12})
	for _, o := range s.objects {
		if o.Mesh != s.cube || o.MotionID != 0 || o.Material == s.glass {
			continue
		}
		t := o.Transform
		a, b, c := t.Col(0).Vec3().Len(), t.Col(1).Vec3().Len(), t.Col(2).Vec3().Len()
		if max(a*b, b*c, a*c) < .38 || t[14] < -19 {
			continue
		}
		albedo := o.Color.Vec3().Mul(.59)
		if o.Material == s.wood {
			albedo = vec{.23, .102, .055}
		}
		add(t, albedo)
	}
}
