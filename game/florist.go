package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/core/contracts/gfx"
)

func sweepAngle(x, y vec, angle float32) vec {
	sn, cs := math.Sincos(float64(angle))
	return x.Mul(float32(cs)).Add(y.Mul(float32(sn)))
}

// One mesh per arrangement, including cut stems, folded leaves and the
// pollen disks. Outer stems lean away from the centre of the bunch.
func bouquet(kind int) *gfx.MeshData {
	m := &gfx.MeshData{Label: "cut flowers", Format: gfx.MeshPosNormalUVTangentUV1Color}
	rng := rand.New(rand.NewPCG(uint64(kind), 908))
	up := vec{0, 1, 0}
	count := [...]int{17, 23, 13}[kind]
	for i := range count {
		angle := float32(i)*2.39996 + rng.Float32()*.22
		outer := float32(math.Sqrt(float64(i) / float64(count-1)))
		radial := sweepAngle(vec{1, 0, 0}, vec{0, 0, 1}, angle)
		side := up.Cross(radial)
		base := radial.Mul(.073 * outer)
		head := radial.Mul(.213 * outer).Add(vec{0, .456 - .16*outer*outer + .068*rng.Float32(), 0})
		d := head.Sub(base)
		stem := d.Normalize()
		green := vec{.068, .19, .032}.Mul(.56 + .42*rng.Float32())
		coloredPatch(m, 5, 1, func(u, v float32) (vec, vec) {
			r := sweepAngle(side, stem.Cross(side), 2*math.Pi*u)
			return base.Add(d.Mul(v)).Add(r.Mul(.003)), green.Mul(.36 + .6*v)
		})
		for j := range 3 {
			root := base.Add(d.Mul(.31 + .173*float32(j) + rng.Float32()*.09))
			out := sweepAngle(radial, side, float32(j)*2.4-.83)
			length := .113 + .08*rng.Float32()
			coloredPatch(m, 3, 2, func(u, v float32) (vec, vec) {
				fold := 2*v - 1
				w := .008 + 4*u*(1-u)
				p := root.Add(out.Mul(length * u)).Add(up.Mul(.115*u - .081*u*u + .012*fold*fold*w))
				p = p.Add(up.Cross(out).Mul(.034 * fold * w))
				return p, green.Mul((.46 + .55*u) * (1 - .36*fold*fold))
			})
		}
		axis := up.Add(radial.Mul(1.18 * outer)).Add(vec{.46, 0, 0}).Add(side.Mul(rng.Float32() - .5)).Normalize()
		size := [...]float32{.071, .052, .085}[kind] * (.79 + .33*rng.Float32())
		tint := [...]vec{{.98, .058, .136}, {1, .72, .23}, {1, .425, .26}}[kind]
		tint[1] *= .68 + .66*rng.Float32()
		blossom(m, kind, head, axis, tint, size, angle)
	}
	return m
}

func blossom(m *gfx.MeshData, kind int, head, axis, tint vec, size, angle float32) {
	x := axis.Cross(vec{0, 0, 1}).Normalize()
	y := axis.Cross(x)
	petals := [...]int{10, 15, 6}[kind]
	for j := range petals {
		a := angle + 2*math.Pi*float32(j)/float32(petals)
		radial := sweepAngle(x, y, a)
		side := axis.Cross(radial)
		reach := size * (.92 + .074*float32(math.Sin(5*float64(j)+float64(angle))))
		width := [...]float32{.485, .215, .467}[kind]
		cup := [...]float32{.37, .084, .53}[kind]
		if kind == 0 && j%2 == 1 {
			reach *= .76
			cup += .21
		}
		coloredPatch(m, 4, 4, func(u, v float32) (vec, vec) {
			w := 2*v - 1
			flare := .093 + 3.16*u*(1.185-u)
			if kind == 2 {
				flare = .045 + 3.92*u*(1-u)
			}
			h := cup*u*(2.3-1.56*u) + .13*w*w*u + .077*w*u + .034*float32(math.Sin(float64(7*u+a)))*u
			ruffle := .028 * float32(math.Sin(float64(7*w+a))) * u * u
			p := radial.Mul(.06 + u - .151*w*w*u + ruffle).Add(side.Mul(width * w * flare)).Add(axis.Mul(h))
			color := tint.Mul((.29 + .71*u) * (.88 + .12*w*w)).Add(white.Mul(.073 * u * u * u))
			return head.Add(p.Mul(reach)), color
		})
	}
	// A domed centre with a darker edge and a warm core.
	coloredPatch(m, 10, 4, func(u, v float32) (vec, vec) {
		r := sweepAngle(x, y, 2*math.Pi*u)
		p := r.Mul(.237 - .218*v*v).Add(axis.Mul(.041 + .225*v))
		return head.Add(p.Mul(size)), vec{.96, .428, .027}.Mul(.25 + .75*v)
	})
}

func flowerPail() *gfx.MeshData {
	m := turned("florist pail", 32, ring{.006, 0}, ring{.112, 0}, ring{.115, .009}, ring{.111, .016}, ring{.116, .083}, ring{.123, .087}, ring{.123, .096}, ring{.118, .1}, ring{.151, .317}, ring{.156, .321}, ring{.156, .331}, ring{.153, .334}, ring{.161, .38}, ring{.169, .382}, ring{.169, .393}, ring{.154, .393}, ring{.146, .319}, ring{.001, .271})
	appendTube(m, 18, .004, func(u float32) (vec, vec, vec) {
		sn, cs := math.Sincos(math.Pi * float64(u))
		s, c := float32(sn), float32(cs)
		p := vec{.169 * s, .332 - .067*s, .164 * c}
		t := vec{.169 * c, -.067 * c, -.164 * s}.Normalize()
		return p, t, vec{.067, .169, 0}.Normalize()
	})
	return m
}

func (s *harbor) flowers(at facade) {
	// Three pails on the slatted bench, two underneath the front edge.
	for i := range 4 {
		s.box(s.wood, timber, at(.202+.127*float32(i), .405, .58), vec{.06, .021, .935})
	}
	for _, end := range []float32{-1, 1} {
		s.box(s.wood, timber, at(.39, .36, .58+.82*end), vec{.244, .034, .041})
		for _, x := range []float32{.204, .586} {
			s.box(s.wood, timber, at(x, .229, .58+.82*end), vec{.033, .126, .033})
		}
	}
	for j := range 5 {
		x, y := float32(.39), float32(.426)
		if j%2 == 1 {
			x, y = .83, .103
		}
		u := -.079 + float32(j)*.333
		s.add(s.pail, s.zinc, white, at(x, y, u), white, mgl32.HomogRotate3DY(.28*float32(j-2)))
		kind := [...]int{0, 1, 2, 0, 1}[j]
		scale := vec{1, .93 + .09*float32((j+1)%3), 1}
		s.add(s.bunch[kind], s.petals, white, at(x, y+.272, u), scale, mgl32.HomogRotate3DY(.22*float32(2-j)))
	}
}
