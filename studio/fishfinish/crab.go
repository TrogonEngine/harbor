package main

import "math"

// Three brown crabs with their claws folded against the front of the shell.
// The back pair sit lower. Turn the front crab to break the line of pincers.
func (m *mesh) crabs() {
	m.patch(1, 1, func(u, v float64) vec { return vec{.933 * (u - .5), .206, .673 * (.5 - v)} }, func(u, v float64) uv { return uv{.76 + .23*float32(u), .885 + .105*float32(v)} })
	// Fold wet sea lettuce around the catch along the two exposed edges.
	for _, side := range []float64{-1, 1} {
		for i := 0; i < 5; i++ {
			t := float64(i)
			m.patch(3, 2, func(u, v float64) vec {
				if side > 0 {
					v = 1 - v
				}
				x := .163 + .26*u + .024*math.Sin(t*3+5*v)*u
				y := .179 + .052*u + .024*math.Sin(7*u+8*v+3*t) + .033*math.Sin(3*v)
				z := .015 + .059*t + .111*(v-.5) + .024*math.Sin(t+4*u)
				return vec{x * side, y, z}
			}, func(u, v float64) uv { return uv{.76 + .23*float32(u), .885 + .105*float32(v)} })
		}
	}
	m.crab(vec{-.227, .185, -.154}, .211, .21)
	m.crab(vec{.226, .185, -.157}, .215, -.155)
	m.crab(vec{.005, .19, .108}, .249, -.158)
}

// Work in local coordinates scaled to the leg span. Use the upper half
// atlas for the shell, three strips underneath for the articulated limbs.
func (m *mesh) crab(origin vec, span, yaw float64) {
	sy, cy := math.Sincos(yaw)
	place := func(p vec) vec { return origin.Add(vec{cy*p[0] + sy*p[2], p[1], cy*p[2] - sy*p[0]}.Mul(span)) }
	m.patch(44, 10, func(u, v float64) vec {
		a := tau * u
		s, c := math.Sincos(a)
		r := math.Sin(.012 + (math.Pi-.024)*v)
		scallop := math.Cos(22 * a)
		// Projecting lateral teeth and the pie-crust edge of the carapace.
		lip := math.Exp(-sq((v - .5) * 12))
		r *= 1 + lip*(.027+.049*scallop+.074*sq(s))
		ridge := .034*math.Cos(4*a)*r*r + .022*math.Cos(16*r)*r
		y := .622 + .436*math.Cos(math.Pi*v) + ridge + .048*lip*scallop - .033*c*r
		return place(vec{-.822 * s * r * (1 + .13*c), y, .606*c*r - .086})
	}, func(u, v float64) uv { return uv{.52 + .46*float32(u), .02 + .46*float32(v)} })

	for _, sign := range []float64{-1, 1} {
		// Each tube follows an arched centre line with a distinct knuckle,
		// cuff and taper. The second radial axis is chosen in world space
		// to keep the lighter underside of every limb facing the tray.
		limb := func(a, b, bend vec, wide, high float64, cols, rows, strip int, radius func(float64) float64) {
			axis := b.Sub(a)
			perp := vec{0, 1, 0}.Cross(axis).Normalize()
			m.patch(cols, rows, func(u, v float64) vec {
				if sign < 0 {
					u = .5 - u
				}
				t := axis.Add(bend.Mul(4 - 8*v)).Normalize()
				up := t.Cross(perp).Normalize()
				side := up.Cross(t)
				s, c := math.Sincos(tau * u)
				center := a.Add(axis.Mul(v)).Add(bend.Mul(4 * v * (1 - v)))
				p := center.Add(side.Mul(c * wide * radius(v))).Add(up.Mul(s * high * radius(v)))
				p[0] *= sign
				return place(p)
			}, func(u, v float64) uv { return uv{.52 + .46*float32(u), .51 + .125*float32(strip) + .105*float32(v)} })
		}
		for i := 0; i < 4; i++ {
			t := float64(i) / 3
			z := -.455 + .598*t
			limb(vec{.348, .32, z * .74}, vec{.62, .03, z - .228}, vec{.426 + .128*math.Sin(t*math.Pi), .217, -.012}, .09, .085, 6, 7, 0, func(v float64) float64 {
				return (.87 + .33*math.Sin(6*math.Pi*v)) * (1 - .91*math.Pow(v, 5))
			})
		}
		round := func(v float64) float64 { return .05 + math.Sin(math.Pi*v) }
		// Arm, crusher and the two black-tipped fingers.
		limb(vec{.59, .32, .038}, vec{.766, .433, .488}, vec{.191, .053, 0}, .127, .141, 7, 5, 0, round)
		limb(vec{.875, .431, .322}, vec{.257, .451, .698}, vec{.034, .13, .091}, .185, .219, 10, 7, 1, func(v float64) float64 {
			return .12 + math.Pow(math.Max(0, math.Sin(math.Pi*v)), .63)*(.72+.44*v)
		})
		finger := func(v float64) float64 { return 1 - .956*v + .165*math.Sin(math.Pi*v) }
		lift := .034 * sy * sign
		limb(vec{.389, .493, .649}, vec{.033, .4 + lift, .648}, vec{0, .082, .031}, .083, .085, 7, 5, 2, finger)
		limb(vec{.362, .371, .665}, vec{.057, .312 + lift, .676}, vec{0, -.072, .04}, .065, .072, 6, 4, 2, finger)
		// Raised sockets and glossy dark eyes.
		limb(vec{.184, .525, .384}, vec{.212, .731, .468}, vec{}, .087, .081, 8, 4, 0, round)
		m.patch(8, 5, func(u, v float64) vec {
			a, b := tau*u, .02+v*(math.Pi-.04)
			r := .064 * math.Sin(b)
			return place(vec{sign*.212 - r*math.Sin(a), .704 + .064*math.Cos(b), .463 + r*math.Cos(a)})
		}, solid(.62, .94))
	}
}
