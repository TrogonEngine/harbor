package main

import (
	"math"
	"math/rand/v2"
)

// The split fin belongs to the fifth snapper. Transform it in the same
// frame as the body. Scale uniformly about the bed, so normals only turn.
func layFish(size int, p, n [3]float32) ([3]float32, [3]float32) {
	type pose struct{ center, length, yaw, slide float64 }
	var f pose
	switch size {
	case 1310:
		f = pose{-.414, .925, -.046, .011}
	case 1320:
		f = pose{-.219, .861, .063, -.018}
	case 1288:
		f = pose{-.011, .98, .021, .009}
	case 1294:
		f = pose{.195, .9, -.052, -.009}
	case 1270, 84:
		f = pose{.404, .94, .049, .014}
	default:
		panic("unrecognized snapper")
	}
	s, c := math.Sincos(f.yaw)
	rot := func(v vec) vec { return vec{c*v[0] + s*v[2], v[1], c*v[2] - s*v[0]} }
	center := vec{f.center, .088, 0}
	return f3(rot(v3(p).Sub(center)).Mul(f.length).Add(center).Add(vec{0, 0, f.slide})), f3(rot(v3(n)))
}

func iceUV(x, z float64) uv { return uv{.875 + .215*float32(x), .5 + 1.22*float32(z)} }

// Add irregular, hard-edged ice chips along exposed strips of the bed.
// The bottom perimeter disappears into the planar ice at the lip.
func (m *mesh) ice() {
	rng := rand.New(rand.NewPCG(53, 965))
	randf := rng.Float64
	for i := 0; i < 105; i++ {
		x, z := 0., 0.
		if i < 50 {
			x = (float64(i%10)-4.5)*.103 + .063*(randf()-.5)
			z = .285 + .061*randf()
			if i%4 < 2 {
				z = -z
			}
		} else {
			x = (float64(i%6)-2.5)*.200 + .024*(randf()-.5)
			z = .54 * (randf() - .5)
		}
		dir := tau * randf()
		r := .021 + .016*randf()
		h := .103 + .012*randf()
		var base, top [3]vec
		for j := range base {
			a := dir + tau*float64(j)/3
			dx, dz := r*math.Cos(a), -r*math.Sin(a)
			base[j] = vec{x + dx, .079, z + dz}
			top[j] = vec{x + .59*dx, h + .013*randf(), z + .59*dz}
		}
		// Leave the buried base open, with a sloping top and three sides.
		face := func(a, b, c vec) {
			n := b.Sub(a).Cross(c.Sub(a)).Normalize()
			for _, p := range []vec{a, b, c} {
				k := m.vertex(p, n, iceUV(p[0], p[2]))
				m.indices = append(m.indices, k)
			}
		}
		face(top[0], top[1], top[2])
		for j := range base {
			k := (j + 1) % 3
			face(base[j], base[k], top[k])
			face(base[j], top[k], top[j])
		}
	}
}
