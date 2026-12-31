package game

import "math"

func sweepAngle(x, y vec, angle float32) vec {
	sn, cs := math.Sincos(float64(angle))
	return x.Mul(float32(cs)).Add(y.Mul(float32(sn)))
}

func (s *harbor) flowers(at facade) {
	// The paving is 103 mm above the road. The slats finish at 426 mm.
	for i := range 4 {
		s.box(s.wood, timber, at(.202+.127*float32(i), .405, .58), vec{.06, .021, .935})
	}
	for _, end := range []float32{-1, 1} {
		s.box(s.wood, timber, at(.39, .36, .58+.82*end), vec{.244, .034, .041})
		for _, x := range []float32{.204, .586} {
			s.box(s.wood, timber, at(x, .229, .58+.82*end), vec{.033, .126, .033})
		}
	}
	b := &s.flowerStand
	b.origin = at(.39, benchTop, .58)
	for i := range b.pieces {
		p := &b.pieces[i]
		s.add(p.mesh, p.material, p.tint, b.origin, white, p.transform)
		if p.name == "peonias" {
			s.add(b.petals, s.petals, white, b.origin, white, p.transform)
		}
		if p.name == "hortensia" {
			s.add(b.florets, s.petals, white, b.origin, white, p.transform)
		}
	}
}
