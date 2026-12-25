package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/core/contracts/gfx"
)

// A step-through delivery bicycle. Local X points to the front wheel,
// Y is height above the paving, and the chain runs on the -Z side.
const (
	bikeX       = 3.36
	bikeZ       = 3.52
	bikeYaw     = 2.03
	rearAxle    = -.535
	frontAxle   = .55
	wheelHeight = .34
)

const (
	bikePaint = iota
	bikeMetal
	bikeMatte
	bikeLeather
	bikeCane
	bikeTrim
	bikeParts
)

type bicycle [bikeParts]detailMesh

var bikeGreen = vec{.052, .49, .38}
var bikeHide = vec{.57, .213, .092}
var bikeTyre = vec{.037, .03, .026}
var bikeAlloy = vec{.91, .905, .86}

func bicycleMeshes() bicycle {
	var b bicycle
	for i, name := range [...]string{"enamel", "nickel", "rubber and linen", "saddle", "basket", "brass"} {
		b[i] = detailMesh{&gfx.MeshData{Label: "delivery bicycle " + name, Format: gfx.MeshPosNormalUVTangentUV1Color}}
	}
	b.wheel(rearAxle)
	b.wheel(frontAxle)
	b.frame()
	b.drive()
	b.basket()
	return b
}

func (b bicycle) wheel(x float32) {
	paint, metal, rubber := b[bikePaint], b[bikeMetal], b[bikeMatte]
	center := vec{x, wheelHeight, 0}
	rubber.hoop(bikeTyre, center, .317, .023, 64, 12)
	metal.hoop(bikeAlloy, center, .289, .009, 64, 8)
	metal.rod(bikeAlloy, .019, center.Sub(vec{0, 0, .036}), center.Add(vec{0, 0, .036}))
	for _, side := range []float32{-1, 1} {
		rubber.hoop(vec{.68, .452, .236}, center.Add(vec{0, 0, side * .016}), .309, .008, 64, 8)
		hub := center.Add(vec{0, 0, .033 * side})
		metal.hoop(bikeAlloy, hub, .023, .005, 16, 6)
		metal.dome(bikeAlloy, center.Add(vec{0, 0, side * .051}), vec{.018, .018, .013})
		// Stagger the flanges by one spoke. Alternate leading and trailing
		// spokes, crossing twice between the hub and rim.
		for j := range 16 {
			a := (float64(j) + .25*float64(side)) * math.Pi / 8
			lead := float64(1-2*(j%2)) * math.Pi / 4
			metal.sweep(bikeAlloy, .00135, 6, false, arcPoint(hub, .023, a+lead), arcPoint(center, .285, a))
		}
		// A pressed steel mudguard and its rolled edges.
		start, end := .54, 3.43
		if x < 0 {
			start, end = .33, 3.71
		}
		if side > 0 {
			coloredPatch(paint.MeshData, 40, 8, func(u, v float32) (vec, vec) {
				angle := start + (end-start)*float64(u)
				q := 2*v - 1
				p := arcPoint(center, .369-.013*q*q, angle)
				p[2] = .031 * q
				return p, vec{.9, .771, .52}.Mul(1 - .18*q*q)
			})
		}
		var lip []vec
		for j := range 41 {
			p := arcPoint(center, .356, start+(end-start)*float64(j)/40)
			p[2] = .031 * side
			lip = append(lip, p)
		}
		metal.rod(bikeAlloy, .0028, lip...)
		metal.rod(bikeAlloy, .003, center.Add(vec{0, 0, .048 * side}), lip[len(lip)-3])
	}
}

func (b bicycle) frame() {
	paint, metal, leather, trim := b[bikePaint], b[bikeMetal], b[bikeLeather], b[bikeTrim]
	bb, seat := vec{-.09, .284, 0}, vec{-.24, .824, 0}
	paint.rod(bikeGreen, .019, bb, seat)
	metal.rod(bikeAlloy, .014, seat, vec{-.267, .92, 0})
	paint.rod(bikeGreen, .026, vec{.437, .712, 0}, vec{.368, .935, 0})
	// Twin curved down tubes and lug collars at the head and seat.
	for _, d := range []float32{0, .118} {
		path := make([]vec, 17)
		for i := range path {
			t := float32(i) / 16
			path[i] = vec{bb[0] - .28*d + .585*t - .081*t*t, bb[1] + d + .094*t + .406*t*t, 0}
		}
		paint.sweep(bikeGreen, .022-.075*d, 12, false, path...)
	}
	for _, p := range []vec{seat, {.43, .735, 0}, {.376, .91, 0}} {
		r := float32(.0275)
		if p == seat {
			r = .021
		}
		trim.rod(white, r, p.Sub(vec{-.003, .01, 0}), p.Add(vec{-.003, .01, 0}))
	}
	for _, side := range []float32{-1, 1} {
		z := side * .045
		rear, front := vec{rearAxle, wheelHeight, z}, vec{frontAxle, wheelHeight, z}
		paint.rod(bikeGreen, .012, rear, vec{-.263, .751, .032 * side}, vec{-.225, .776, 0})
		paint.rod(bikeGreen, .013, rear, vec{-.21, .304, z}, bb.Add(vec{0, 0, z * .65}))
		paint.rod(bikeGreen, .016, front, vec{.514, .45, z}, vec{.47, .655, z}, vec{.453, .709, z * .78}, vec{.438, .72, 0})
		// Rear carrier, rack legs and spring clip.
		metal.rod(bikeAlloy, .005, rear, vec{-.716, .757, side * .071}, vec{-.404, .757, side * .071}, rear.Add(vec{.004, 0, 0}))
		metal.rod(bikeAlloy, .004, vec{-.405, .757, side * .071}, vec{-.26, .748, .034 * side})
		paint.rod(bikeGreen, .007, vec{-.752, .757, side * .071}, vec{-.367, .757, side * .071})
		for j := range 2 {
			metal.rod(bikeAlloy, .005, vec{-.342 + .164*float32(j), .922, side * .053}, vec{-.266, .899, .019 * side})
		}
		// Centre stand. Both feet and both tyres touch the same paving.
		metal.rod(bikeAlloy, .009, vec{-.18, .292, z}, vec{-.227, .034, side * .135})
		b[bikeMatte].block(bikeTyre, vec{-.227, .019, side * .135}, vec{.02, .019, .013}, .006)
	}
	for i := range 5 {
		x := float32(-.748 + .094*float32(i))
		paint.rod(bikeGreen, .006, vec{x, .757, -.071}, vec{x, .757, .071})
	}
	metal.block(bikeAlloy, vec{-.755, .735, 0}, vec{.012, .026, .048}, .01)
	paint.block(vec{.81, .023, .011}, vec{-.771, .735, 0}, vec{.007, .019, .041}, .006)
	// Leather saddle, broad at the springs and tapering to the nose.
	leather.dome(bikeHide, vec{-.307, .944, 0}, vec{.102, .039, .103})
	leather.dome(bikeHide, vec{-.209, .94, 0}, vec{.106, .027, .042})
	for _, side := range []float32{-1, 1} {
		for i := range 3 {
			a := .52 * float64(i)
			trim.dome(white, vec{-.307 - .1*float32(math.Sin(a)), .943, .102 * side * float32(math.Cos(a))}, vec{.005, .005, .005})
		}
	}
	metal.rod(bikeAlloy, .016, vec{.368, .935, 0}, vec{.335, 1.04, 0}, vec{.355, 1.074, 0}, vec{.395, 1.074, 0})
	metal.rod(bikeAlloy, .012, vec{.395, 1.074, -.089}, vec{.395, 1.074, .089})
	for _, side := range []float32{-1, 1} {
		metal.rod(bikeAlloy, .012, vec{.395, 1.074, side * .089}, vec{.386, 1.083, side * .148}, vec{.342, 1.106, side * .219}, vec{.29, 1.119, side * .244}, vec{.169, 1.127, side * .269})
		leather.rod(bikeHide, .019, vec{.289, 1.119, side * .244}, vec{.164, 1.127, side * .27})
		trim.dome(white, vec{.164, 1.127, side * .27}, vec{.008, .019, .019})
		metal.rod(bikeAlloy, .005, vec{.308, 1.117, side * .237}, vec{.287, 1.077, side * .286}, vec{.201, 1.075, side * .306})
		b[bikeMatte].rod(bikeTyre, .003, vec{.31, 1.11, side * .235}, vec{.386, 1.038, side * .23}, vec{.425, .973, side * .171}, vec{.43, .91, side * .081}, vec{.407, .861, 0})
	}
	trim.dome(white, vec{.329, 1.142, -.213}, vec{.031, .026, .031})
	metal.dome(bikeAlloy, vec{.332, 1.168, -.214}, vec{.008, .005, .008})
}

func (b bicycle) drive() {
	metal, rubber := b[bikeMetal], b[bikeMatte]
	pivot, cog := vec{-.09, .284, -.071}, vec{rearAxle, wheelHeight, -.071}
	metal.rod(bikeAlloy, .027, pivot, pivot.Add(vec{0, 0, .142}))
	metal.hoop(bikeAlloy, pivot, .089, .007, 32, 8)
	metal.hoop(bikeAlloy, cog, .04, .006, 20, 8)
	for i := range 5 {
		angle := float64(i) * 2 * math.Pi / 5
		metal.rod(bikeAlloy, .007, pivot, arcPoint(pivot, .089, angle))
		metal.rod(bikeAlloy, .005, cog, arcPoint(cog, .04, angle))
	}
	var chain []vec
	for i := range 13 {
		chain = append(chain, arcPoint(pivot, .096, float64(i-6)*math.Pi/12-.12))
	}
	for i := range 13 {
		chain = append(chain, arcPoint(cog, .047, float64(i+6)*math.Pi/12-.12))
	}
	metal.sweep(vec{.35, .29, .23}, .004, 6, true, chain...)
	for _, side := range []float32{-1, 1} {
		p := vec{-.09, .284, side * .084}
		end := p.Add(vec{.122 * side, .117 * side, 0})
		metal.rod(bikeAlloy, .013, p, end)
		metal.rod(bikeAlloy, .009, end, end.Add(vec{0, 0, .106 * side}))
		metal.dome(bikeAlloy, p, vec{.019, .019, .019})
		end[2] = side * .142
		rubber.block(bikeTyre, end, vec{.045, .014, .054}, .006)
		b[bikePaint].block(vec{.99, .42, .035}, end.Add(vec{0, 0, .054 * side}), vec{.031, .008, .003}, .002)
	}
}

const basketX = .609

func (b bicycle) basket() {
	cane, metal := b[bikeCane], b[bikeMetal]
	for _, side := range []float32{-1, 1} {
		metal.rod(bikeAlloy, .005, vec{frontAxle, wheelHeight, side * .056}, vec{.644, .759, side * .087}, vec{.458, .759, side * .087}, vec{.407, .815, side * .016})
	}
	const stakes = 24
	amber := vec{.96, .69, .42}
	at := func(a float64, h, d float32) vec {
		s, c := math.Sincos(a)
		return vec{basketX + (.133+h*.031+d)*float32(c), .773 + h*.231, (.177 + h*.042 + d) * float32(s)}
	}
	cane.dome(amber, vec{basketX, .773, 0}, vec{.139, .014, .182})
	for j := range stakes {
		a := float64(j) * 2 * math.Pi / stakes
		cane.rod(amber, .005, at(a, 0, 0), at(a, 1, 0))
	}
	// Alternate the horizontal reeds over and under the uprights.
	for j := range 17 {
		h := float32(j+1) / 18
		loop := make([]vec, 2*stakes)
		for i := range loop {
			a := float64(i) * math.Pi / stakes
			depth := .009 * float32(1-2*(j%2)) * float32(math.Cos(a*stakes/2))
			loop[i] = at(a, h, depth)
		}
		cane.sweep(amber.Mul(.82+.18*coastNoise(float32(j), 5)), .0062, 6, true, loop...)
	}
	for _, h := range []float32{0, 1} {
		loop := make([]vec, 48)
		for i := range loop {
			loop[i] = at(float64(i)*math.Pi/24, h, 0)
		}
		cane.sweep(amber, .011, 10, true, loop...)
	}
	// A striped linen liner folds over the near rim. The free edge
	// hangs lower at one corner and the pleats deepen below the binding.
	coloredPatch(b[bikeMatte].MeshData, 32, 32, func(u, v float32) (vec, vec) {
		angle := float64(1.22*u - 2.08)
		pleat := float32(math.Sin(18*float64(u) + 1.4*float64(v)))
		var drop, offset float32
		switch {
		case v < .25:
			drop = .33 * (.25 - v)
			offset = -.024
		case v < .5:
			s, c := math.Sincos(float64(v-.25) * 4 * math.Pi)
			drop = -.024 * float32(s)
			offset = -.024 * float32(c)
		default:
			drop = (v - .5) * (.185 + .118*u + .018*pleat)
			offset = .024 + drop*.06
		}
		h := 1 - drop/.231
		pos := at(angle, h, offset+(.004+.005*v)*pleat)
		c := vec{.99, .923, .763}
		warp, weft := int(math.Round(32*float64(u))), int(math.Round(32*float64(v)))
		if warp == 2 || warp == 3 || weft == 27 || weft == 28 || weft == 30 {
			c = vec{.68, .04, .018}
		}
		return pos, c
	})
	// A small, unlit dynamo lamp below the basket.
	metal.rod(bikeAlloy, .008, vec{.645, .76, 0}, vec{.757, .733, 0})
	metal.dome(bikeAlloy, vec{.77, .737, 0}, vec{.066, .048, .048})
	b[bikePaint].dome(vec{.93, .86, .69}, vec{.817, .737, 0}, vec{.02, .039, .039})
	b[bikeTrim].rod(white, .011, vec{.609, .76, -.091}, vec{.609, .76, .091})
}

func (s *harbor) parkBicycle() {
	s.bikeHidden = !s.bikeSpace()
	if s.bikeHidden {
		return
	}
	base := vec{bikeX, pavementHeight(bikeX, bikeZ), bikeZ}
	facing := mgl32.HomogRotate3DY(bikeYaw)
	materials := [bikeParts]gfx.MaterialID{s.enamel, s.zinc, s.canvas, s.brightwork, s.weave, s.bronze}
	for i, mat := range materials {
		tint := white
		if i == bikeCane {
			tint = vec{1.41, 1.62, 1.8}
		}
		s.add(s.bike[i], mat, tint, base, white, facing)
	}
	for i, h := range []float32{.247, .291, .261} {
		side := float32(i - 1)
		rot := mgl32.HomogRotate3DX(.224 * side).Mul4(mgl32.HomogRotate3DZ(.18 - .47*side*side)).Mul4(mgl32.HomogRotate3DY(-1.42 + .48*side))
		bottom := vec{basketX - .034 + .062*side*side, .781, .064 * side}
		center := bottom.Add(rot.Mat3().Mul3x1(vec{0, h, 0}))
		s.add(s.baguette, s.crust, vec{2.01, 2.38, 2.23}.Mul(1-.12*side), base.Add(facing.Mat3().Mul3x1(center)), vec{1, h / .28, 1}, facing.Mul4(rot))
	}
}

// Keep the collision footprint aligned with the wheels. The handlebars
// project beyond the frame, but either end can still be walked around.
var bikeSin, bikeCos = float32(math.Sin(bikeYaw)), float32(math.Cos(bikeYaw))

func bikeLocal(x, z float32) mgl32.Vec2 {
	dx, dz := x-bikeX, z-bikeZ
	return mgl32.Vec2{dx*bikeCos - dz*bikeSin, dx*bikeSin + dz*bikeCos}
}

func (s *harbor) bikeSpace() bool {
	if s.stage == nil {
		return true
	}
	// A relocated palm in a custom stage takes priority over the prop.
	for i := range 2 * len(palmRows) {
		base := s.palmBase(i)
		p := bikeLocal(base[0], base[2])
		p[0] -= max(-.77, min(.77, p[0]))
		if p.LenSqr() < 1 {
			return false
		}
	}
	return true
}

func (s *harbor) slideBike(x, z float32) (float32, float32) {
	if mgl32.Abs(x-bikeX) > 1 || mgl32.Abs(z-bikeZ) > 1.3 || s.bikeHidden {
		return x, z
	}
	p := bikeLocal(x, z)
	prev := p
	for _, zone := range [...]mgl32.Vec2{{max(-.77, min(.77, p[0])), .44}, {.255, .544}} {
		d := p.Sub(mgl32.Vec2{zone[0], 0})
		if d.LenSqr() >= zone[1]*zone[1] {
			continue
		}
		if d.LenSqr() < 1e-9 {
			d = mgl32.Vec2{0, -1}
		}
		p = mgl32.Vec2{zone[0], 0}.Add(d.Normalize().Mul(zone[1]))
	}
	d := p.Sub(prev)
	return x + d[0]*bikeCos + d[1]*bikeSin, z - d[0]*bikeSin + d[1]*bikeCos
}

// Clip rain against the large horizontal surfaces. In particular the
// entire space between the frame tubes must remain open to rainfall.
func bikeRain(x, z float32) float32 {
	p := bikeLocal(x, z)
	u, v := p[0], p[1]
	if (u-basketX)*(u-basketX)/(.164*.164)+v*v/(.219*.219) < 1 {
		return 1.015
	}
	if d := 1 - (u+.307)*(u+.307)/(.102*.102) - v*v/(.103*.103); d > 0 {
		return .944 + .039*float32(math.Sqrt(float64(d)))
	}
	if mgl32.Abs(v) < .031 {
		for _, axle := range []float32{rearAxle, frontAxle} {
			if d := u - axle; mgl32.Abs(d) < .3 {
				return wheelHeight + float32(math.Sqrt(float64(.369*.369-d*d)))
			}
		}
	}
	return 0
}
