package main

import "math"

// The mango export is 6.2 m wide but its upper branches all sit in the
// same 30 cm plane. Fan the branches out in depth above the fork. Leave
// the roots and lower trunk in place and keep the painted UVs intact.
func spreadMango(m mesh) {
	depth := func(x, y, z float64) float64 {
		t := min(1., max(0., (y-.78)/1.44))
		t = t * t * (3 - 2*t)
		return z + t*(1.08*z+.63*math.Sin(1.63*x+.63*y)+.39*math.Sin(1.6*y-.91*x))
	}
	for i, p := range m.positions {
		x, y, z := float64(p[0]), float64(p[1]), float64(p[2])
		value := depth(x, y, z)
		m.positions[i][2] = float32(value)
		// Inverse transpose of the local deformation for the shading normal.
		const e = .0001
		dx := (depth(x+e, y, z) - value) / e
		dy := (depth(x, y+e, z) - value) / e
		dz := (depth(x, y, z+e) - value) / e
		n := vector(m.normals[i])
		n[2] /= dz
		n[0] -= dx * n[2]
		n[1] -= dy * n[2]
		n = n.Normalize()
		m.normals[i] = point{float32(n[0]), float32(n[1]), float32(n[2])}
	}
}
