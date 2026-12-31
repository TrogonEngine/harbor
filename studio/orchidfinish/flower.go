package main

import (
	"fmt"
	"math"

	"github.com/go-gl/mathgl/mgl64"
)

type vec = mgl64.Vec3

const deg = math.Pi / 180

func (m *mesh) check() error {
	for i, p := range m.pos {
		n := m.norm[i]
		uv := m.uv[i]
		if !(math.Abs(vec{float64(n[0]), float64(n[1]), float64(n[2])}.Len()-1) < .015 && uv[0] >= 0 && uv[0] <= 1 && uv[1] >= 0 && uv[1] <= 1 && p[1] >= 0 && p[1] < .64 && math.Abs(float64(p[0])) < .34 && math.Abs(float64(p[2])) < .29) {
			return fmt.Errorf("invalid orchid vertex %d at %v, normal %v, uv %v", i, p, n, uv)
		}
	}
	return nil
}

// The model measurements below are in millimetres. Differentiate the
// parametric surface so lighting stays smooth across the low-poly grid.
func (m *mesh) patch(tile, cols, rows int, surface func(u, v float64) vec) {
	const h = .0001
	for j := 0; j <= rows; j++ {
		for i := 0; i <= cols; i++ {
			u, v := float64(i)/float64(cols), float64(j)/float64(rows)
			p := surface(u, v).Mul(.001)
			du := surface(u+h, v).Sub(surface(u-h, v))
			dv := surface(u, v+h).Sub(surface(u, v-h))
			n := du.Cross(dv).Normalize()
			k := uint32(len(m.pos))
			s := uint32(cols + 1)
			m.pos = append(m.pos, [3]float32{float32(p[0]), float32(p[1]), float32(p[2])})
			m.norm = append(m.norm, [3]float32{float32(n[0]), float32(n[1]), float32(n[2])})
			m.uv = append(m.uv, [2]float32{.75 + .25*float32(.045+.91*u), .25 * float32(float64(tile)+.045+.91*v)})
			if i*j > 0 {
				m.indices = append(m.indices, k-s-1, k-s, k, k-s-1, k, k-1)
			}
		}
	}
}

// A bent stalk or an unopened bud. Extend both ends into the adjoining
// surfaces to hide the cut at the attachment even on the coarser meshes.
func (m *mesh) stem(a, b vec, rise, radius float64, segments int, bud bool) {
	delta := b.Sub(a)
	up := vec{0, rise, 0}
	side := delta.Cross(vec{0, 0, 1}).Normalize()
	rings := 5
	if bud {
		rings = 8
	}
	m.patch(3, segments, rings, func(u, v float64) vec {
		center := a.Add(delta.Mul(u)).Add(up.Mul(4 * u * (1 - u)))
		axis := delta.Add(up.Mul(4 - 8*u)).Normalize()
		s, c := math.Sincos(2 * math.Pi * v)
		r := radius * (1 - .22*u)
		if bud {
			r = radius * (.08 + math.Sin(math.Pi*u)*(.72+.42*u)) * (1 + .06*math.Cos(6*math.Pi*v))
		}
		return center.Add(side.Mul(c * r)).Add(side.Cross(axis).Mul(s * r))
	})
}

type flower struct {
	center                vec
	yaw, tilt, roll, size float64
}

func (m *mesh) flower(h flower, name string) {
	// Rotate each flower independently around its column.
	a, b := math.Sincos(h.yaw * deg)
	c, d := math.Sincos(h.tilt * deg)
	forward := vec{a * d, c, b * d}
	right := vec{b, 0, -a}
	up := forward.Cross(right)
	point := func(x, y, z float64) vec {
		return h.center.Add(right.Mul(x * h.size)).Add(up.Mul(y * h.size)).Add(forward.Mul(z * h.size))
	}
	cattleya, mini := name == "cattleya", name == "pintada"
	// Dorsal sepal, lower sepals, lateral petals. Each pair cups the
	// preceding layer, with more pronounced edge folds on the Cattleya.
	for j, angle := range []float64{0, -133, 133, -69, 69} {
		length, width, lift := .91, .354, .076
		cols, rows := 8, 4
		if j == 0 {
			length = .98
			width = .387
		}
		if j >= 3 {
			length = 1.013
			width = .552
			lift = .176
			cols = 10
			rows = 8
		}
		if mini {
			cols, rows = 6, 4
			if j >= 3 {
				cols, rows = 8, 5
			}
			width *= .86
		}
		if cattleya {
			width = .23
			length = 1.01
			lift = -.037
			if j == 0 {
				length = 1.081
			}
			if j >= 3 {
				angle *= .90
				width = .436
				length = 1.075
				lift = .132
				cols = 11
				rows = 9
			}
		}
		phase := float64(j)*2.3 + h.roll*.64
		sn, cs := math.Sincos((angle + h.roll + 2.4*math.Sin(phase)) * deg)
		length *= 1 + .03*math.Cos(phase)
		m.patch(0, cols, rows, func(u, v float64) vec {
			t := 2*v - 1
			side := t
			flute := math.Sin(phase + 9*side + 5*u)
			edge := math.Sin(math.Pi * u)
			// Narrow bases and rolled edges. Keep the sampling dense at both
			// ends, where the silhouette is almost perpendicular to the axis.
			r := (1 - math.Cos(.069+u*2.994)) * .5
			cup := 4 * r * (1 - r)
			wide := width * (.01 + edge*(.77+.43*r))
			x := wide*side + .017*r*math.Sin(phase+4*u)
			y := length*r + .008*cup*flute
			z := .024 + lift*r + cup*(.038+.037*t*t-.013*math.Cos(5*side)+.009*flute)
			if j >= 3 {
				z += .049*(1-math.Exp(-16*r)) + cup*(.064+.031*t*t)
			}
			if cattleya && j >= 3 {
				wave := math.Sin(phase+11*t+8*u) + .43*math.Cos(8*t-15*u)
				scallop := .039 * wave * (t*t + .4*r) * cup
				z += 1.12*scallop + .051*t*r
				x += 1.29 * scallop * t
				y += .026 * wave * r * edge
			}
			return point(sn*y-cs*x, cs*y+sn*x, z)
		})
	}
	// The labellum is a curved funnel. Fold the sides up as they leave
	// the throat, then flare the lip and turn its scalloped rim outwards.
	cols, rows := 9, 10
	if cattleya {
		cols, rows = 10, 20
	}
	if mini {
		cols, rows = 7, 8
	}
	m.patch(1, cols, rows, func(u, v float64) vec {
		t := 2*v - 1
		flare := math.Sin(math.Pi * u)
		x := t * (.063 + .15*flare + .088*math.Sin(8*u)*u)
		y := -.02 - .442*u + .33*t*t*flare + .039*u*math.Cos(5*t)
		z := .069 + .353*math.Sin(1.65*u) - .092*t*t*flare + .079*t*t*u
		if cattleya {
			ripple := .043 * u * u * math.Sin(21*t+4*u+h.roll*.25)
			x = t * (.083 + .167*flare + .362*u*u + ripple)
			y = -.01 - .832*u + (.28*flare+.174*u)*t*t + .048*u*u*math.Cos(5*t) + ripple
			z = .055 + .373*math.Sin(2.1*u) + .174*t*t*flare + ripple
		}
		return point(x, y, z)
	})
	// Waxy pollen cap. The two sides meet at the back of the column.
	m.patch(2, 5, 6, func(u, v float64) vec {
		sn, cs := math.Sincos((v - .5) * 2 * math.Pi)
		r := .083 * (.01 + math.Sin(math.Pi*u))
		return point(r*sn, .092-.139*u+r*cs, .016+.265*u)
	})
}

func (m *mesh) bloom(name string) {
	if name == "cattleya" {
		for i, h := range []flower{
			{vec{-179, 417, 150}, -19, 4, -10, 87},
			{vec{0, 494, 89}, 3, 6, 1, 98},
			{vec{182, 426, 132}, 23, 9, 14, 86},
		} {
			start := [...]vec{{-145, 386, 119}, {0, 477, 77}, {85, 355, 51}}
			m.stem(start[i], h.center.Add(vec{0, 1, 8}), 9, 5, 5, false)
			m.flower(h, name)
		}
		return
	}
	spine := []vec{{-89, 302, -35}, {-90, 364, -32}, {-60, 427, -18}, {7, 474, -3}, {90, 488, -8}, {168, 460, -3}, {232, 413, 16}}
	heads := []flower{
		{vec{-187, 370, 22}, -23, 8, -15, 57},
		{vec{-142, 472, 21}, -16, 10, -3, 58},
		{vec{-37, 522, 36}, -4, 10, 2, 77},
		{vec{-48, 389, 65}, -9, 3, -8, 66},
		{vec{62, 423, 50}, 13, 3, 3, 62},
		{vec{102, 520, 12}, 22, 9, 9, 58},
		{vec{173, 453, 30}, 30, 5, 14, 51},
	}
	joins := []int{1, 2, 3, 2, 3, 4, 5}
	radius := 5.2
	if name == "pintada" {
		spine = []vec{{-43, 261, -12}, {-40, 313, -11}, {-6, 371, 3}, {46, 379, -4}, {94, 364, -6}, {137, 329, 2}}
		heads = []flower{
			{vec{-100, 354, 31}, -24, 7, -14, 36},
			{vec{-44, 333, 57}, -14, 4, -9, 36},
			{vec{-12, 409, 35}, 4, 14, -6, 42},
			{vec{57, 398, 20}, 26, 12, 4, 39},
			{vec{41, 326, 52}, 19, 4, 10, 36},
			{vec{116, 360, 14}, 34, 5, 14, 35},
		}
		joins = []int{1, 1, 2, 3, 3, 4}
		radius = 4
	}
	// One continuous flowering spike. Share the Hermite tangent across
	// joints so branches can emerge from a curved stem without a kink.
	last := len(spine) - 1
	curve := func(t float64) vec {
		i := min(last-1, max(0, int(t)))
		a, b := spine[i], spine[i+1]
		da := b.Sub(spine[max(0, i-1)]).Mul(.5)
		db := spine[min(last, i+2)].Sub(a).Mul(.5)
		x := t - float64(i)
		return a.Add(b.Sub(a).Mul(x * x * (3 - 2*x))).Add(da.Mul(x * sq(1-x))).Sub(db.Mul(x * x * (1 - x)))
	}
	m.patch(3, last*5, 5, func(u, v float64) vec {
		t := u * float64(last)
		axis := curve(t + .001).Sub(curve(t - .001)).Normalize()
		side := axis.Cross(vec{0, 0, 1}).Normalize()
		s, c := math.Sincos(2 * math.Pi * v)
		r := radius * (1 - .65*u)
		return curve(t).Add(side.Mul(c * r)).Add(side.Cross(axis).Mul(s * r))
	})
	for i, h := range heads {
		m.stem(spine[joins[i]], h.center.Add(vec{0, 0, 7}), 6, radius*.61, 4, false)
		m.flower(h, name)
	}
	tip := spine[len(spine)-1]
	for i, dir := range []vec{{.77, -.61, .38}, {-.14, -.87, .61}} {
		r := radius * (6 - float64(i))
		end := tip.Add(dir.Mul(r * 1.12))
		m.stem(tip, end, 5, 1.7, 3, false)
		m.stem(end.Sub(dir.Mul(r*.8)), end.Add(dir.Mul(.2*r)), 0, .35*r, 6, true)
	}
}
