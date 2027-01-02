package game

import (
	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// Build a low-frequency model once. Large plaster and timber surfaces set
// the colour of bounced light. The lamps already supply their own flux.
// Hull transforms are added after buoyancy on each extraction.
func (s *harbor) buildBounceGeometry() {
	s.bounce = s.bounce[:0]
	if s.enhanced {
		// The unbounded camera grid can sample the underside of the quay.
		// Anchor the first row over the paving. This also keeps the probes
		// stationary when walking between the stalls and the landing.
		s.quayLight = &gfx.IrradianceVolume{
			Min: vec{-24.3, .42, -19.35}, Max: vec{5.94, 8.52, 23.85},
			Res: [3]int{1, 1, 1}, SH: [][4][3]float32{{{.16, .18, .20}}},
		}
	}
	add := func(model mgl32.Mat4, color vec) {
		s.bounce = append(s.bounce, gfx.Instance{Mesh: s.cube, Transform: model, Color: color.Vec4(1)})
	}
	slab := func(pos, half, color vec) {
		add(mgl32.Translate3D(pos[0], pos[1], pos[2]).Mul4(mgl32.Scale3D(half[0], half[1], half[2])), color)
	}
	// Fit the diffuse receiver to the grade, keeping its upper surface
	// below the cobbles on the downhill side of each segment.
	for i := range 14 {
		z := float32(i)*2.4 - 19.2
		slab(vec{0, roadLevel(z) - .13, z + 1.2}, vec{6, .13, 1.2}, vec{.23, .22, .19})
	}
	slab(vec{0, seaLevel - .2, -51}, vec{60, .2, 31.8}, vec{.025, .10, .12})
	for i, o := range s.objects {
		if o.Mesh != s.cube || o.MotionID != 0 || o.Material == s.glass {
			continue
		}
		// Horizon houses retain sun shadows. Their sealed volumes would
		// enclose probes along the outer edge of the playable area.
		if s.enhanced && i >= s.distantStart && i < s.distantEnd {
			continue
		}
		t := o.Transform
		a, b, c := t.Col(0).Vec3().Len(), t.Col(1).Vec3().Len(), t.Col(2).Vec3().Len()
		if max(a*b, b*c, a*c) < .38 || t[14] < -19 {
			continue
		}
		// One diffuse receiver for the whole square. A second solid for
		// the raised landing would bury the lowest probes under the pots.
		if s.enhanced && (i+1 == s.squareBase || i+1 == s.landingDeck) {
			if i+1 == s.squareBase {
				// Keep the normal offset used by the GI lookup above the
				// proxy, even on the lower curved walls of the urns.
				t[13] -= .72
				add(t, vec{.28, .245, .207})
			}
			continue
		}
		albedo := o.Color.Vec3().Mul(.59)
		if o.Material == s.wood {
			albedo = vec{.23, .102, .055}
		}
		add(t, albedo)
	}
}
