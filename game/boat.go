package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

const (
	hullHalf   = 2.43
	hullBeam   = .77
	waterScale = .86
)

// Stations run from a broad transom at -1 to a narrow stem at +1.
// Return the half-breadth and its derivative in deck coordinates so
// the foam can follow the same curve as the planking.
func boatBreadth(u float32) (float32, float32) {
	if u < 0 {
		return 1 - u*u*(.39+.055*u*u), -u * (.78 + .22*u*u)
	}
	return 1 - u*u*(.70+.278*u), -u * (1.4 + .834*u)
}

// h=0 is the resting waterline, h=1 the rail. Flare the topsides
// above the turn of the bilge. Sheer lifts the bow more than the stern.
func hullPoint(u, h, side float32) vec {
	b, _ := boatBreadth(u)
	breadth := waterScale + h*(.245-.105*h)
	if h < 0 {
		breadth = waterScale + h*(.51-.2*h)
	}
	rise := u * u * (.146 + .063*u)
	return vec{hullHalf * u * (waterScale + .14*h), seaLevel + .545*h + max(h, 0)*rise, side * hullBeam * b * breadth}
}

func hullMesh() *gfx.MeshData {
	m := &gfx.MeshData{Label: "painted lapstrake hull", Format: gfx.MeshPosNormalUVTangentUV1Color}
	// Each plank overlaps the one below. Shaded laps and the dark band
	// at the waterline are in hull space, so they follow a pitching boat.
	type plank struct{ base, top, light float32 }
	for _, p := range []plank{{-1, 0, .28}, {0, .16, .56}, {.16, .39, .86}, {.39, .60, 1}, {.60, .81, .92}, {.81, 1, .84}} {
		rows := 4
		if p.base < 0 {
			rows = 8
		}
		for _, side := range []float32{-1, 1} {
			coloredPatch(m, 32, rows, func(x, y float32) (vec, vec) {
				u := (2*x - 1) * side
				h := p.base + (p.top-p.base)*y
				pos := hullPoint(u, h, side)
				lip := ease(y*4) * (1 - y)
				pos[2] += side * .013 * lip * (1 - u*u)
				fade := .76 + .24*ease(y*4)
				weather := .95 + .09*coastNoise(11*u, h*3.8) + .07*coastNoise(u*17, h*.8)
				return pos, white.Mul(p.light * fade * weather)
			})
		}
		// Close the transom and the vertical face of the stem.
		for _, end := range []float32{-1, 1} {
			coloredPatch(m, 6, rows, func(x, y float32) (vec, vec) {
				return hullPoint(end, p.base+(p.top-p.base)*y, end*(1-2*x)), white.Mul(p.light * (.72 + .22*ease(y*4)))
			})
		}
	}
	coloredPatch(m, 32, 4, func(x, y float32) (vec, vec) {
		return hullPoint(2*x-1, -1, 2*y-1), white.Mul(.17)
	})
	return m
}

// Narrow raised rubbing strips protect the hull. The two separated
// painted lines and the brightwork all follow the sheer of the deck.
func hullTrim() *gfx.MeshData {
	m := &gfx.MeshData{Label: "boot stripe and rubbing strips", Format: gfx.MeshPosNormalUVTangentUV1Color}
	for _, band := range []struct {
		lo, hi float32
		color  vec
	}{
		{.177, .225, vec{.54, .4, .26}}, {.61, .724, cream}, {.774, .802, cream},
		{.929, 1, vec{.33, .147, .062}},
	} {
		for _, side := range []float32{-1, 1} {
			coloredPatch(m, 32, 4, func(x, y float32) (vec, vec) {
				pos := hullPoint(side*(2*x-1), band.lo+(band.hi-band.lo)*y, side)
				pos[2] += side * (.002 + .024*4*y*(1-y))
				return pos, band.color.Mul(.78 + .22*ease(y*3))
			})
		}
		for _, end := range []float32{-1, 1} {
			coloredPatch(m, 4, 2, func(x, y float32) (vec, vec) {
				p := hullPoint(end, band.lo+(band.hi-band.lo)*y, end*(1-2*x))
				p[0] += end * .006
				p[2] += (.002 + .024*4*y*(1-y)) * end * (1 - 2*x)
				return p, band.color
			})
		}
	}
	return m
}

func boatDeck() *gfx.MeshData {
	m := &gfx.MeshData{Label: "cambered deck", Format: gfx.MeshPosNormalUVTangentUV1Color}
	coloredPatch(m, 32, 12, func(x, y float32) (vec, vec) {
		u, v := 2*x-1, 1-2*y
		p := hullPoint(u, 1, v)
		p[1] += .023 * (1 - v*v)
		shade := .92 - .34*ease((1.07-mgl32.Abs(p[0]+.41))/.22)*ease((.62-mgl32.Abs(p[2]))/.22)
		return p, vec{1.05, .82, .61}.Mul(shade)
	})
	// Planar mapping keeps the wood grain straight at the narrowing bow.
	for k := 0; k < len(m.Vertices); k += m.Format.Floats() {
		v := m.Vertices[k:]
		v[6], v[7] = v[0]*.65, -v[2]*.65
	}
	return m
}

func cabinRoof() *gfx.MeshData {
	m := &gfx.MeshData{Label: "cambered coachroof", Format: gfx.MeshPosNormalUVTangentUV1Color}
	// A rounded overhang catches a thin highlight along each side.
	coloredPatch(m, 12, 20, func(x, y float32) (vec, vec) {
		u, v := 2*x-1, 1-2*y
		round := 1 - .084*u*u*u*u
		edge := float32(math.Pow(math.Abs(float64(v)), 12))
		return vec{u * .965, .552 - .052*v*v - .035*edge, .564 * v * round}, white.Mul(1 - .42*edge)
	})
	for _, end := range []float32{-1, 1} {
		coloredPatch(m, 20, 2, func(x, y float32) (vec, vec) {
			v := end * (1 - 2*x)
			return vec{.965 * end, .457 + y*(.095-.052*v*v-.035*float32(math.Pow(math.Abs(float64(v)), 12))), .564 * v * .916}, white.Mul(.79)
		})
	}
	return m
}

// Everything between the first plank and the masthead is attached to
// the same rigid pose. Only the pennant and canvas have extra joints.
func (s *harbor) fittedBoat(x, z float32, paint vec) {
	origin := vec{x, 0, z}
	at := func(dx, y, dz float32) vec { return origin.Add(vec{dx, y, dz}) }
	s.add(s.hull, s.enamel, paint, origin, white, mgl32.Ident4())
	s.add(s.strake, s.enamel, white, origin, white, mgl32.Ident4())
	s.add(s.deck, s.brightwork, white, origin, white, mgl32.Ident4())
	s.box(s.brightwork, vec{1, .76, .51}, at(-.41, .298, 0), vec{.92, .16, .488})
	s.add(s.coachroof, s.enamel, cream, at(-.41, 0, 0), white, mgl32.Ident4())
	// Hatch and coaming forward of the deckhouse, companionway aft.
	s.box(s.brightwork, timber, at(1.092, .224, 0), vec{.303, .050, .26})
	s.box(s.bronze, brass, at(1.092, .277, 0), vec{.289, .009, .249})
	s.box(s.sea, white, at(1.092, .29, 0), vec{.237, .009, .193})
	s.box(s.brightwork, vec{.46, .29, .16}, at(-1.338, .316, 0), vec{.023, .146, .22})
	for j := range 4 {
		s.box(s.brightwork, timber, at(-1.364, .241+float32(j)*.051, 0), vec{.016, .019, .187})
	}
	// Tiller, rudder stock, and raised stern seat.
	s.box(s.brightwork, timber, at(-1.926, .288, 0), vec{.136, .034, .448})
	s.rod(at(-2.356, .051, 0), at(-2.398, .415, 0), .033, s.bronze, brass)
	s.rod(at(-2.396, .399, 0), at(-1.657, .355, .105), .029, s.brightwork, cream)
	s.rod(at(-2.287, .204, 0), at(-2.23, .333, 0), .028, s.bronze, brass)
	for index, side := range []float32{-1, 1} {
		for i := range 4 {
			cx := -1.064 + .427*float32(i)
			s.box(s.bronze, cream, at(cx, .335, side*.493), vec{.169, .095, .015})
			s.box(s.cabin, vec{0, 1, 1}, at(cx, .335, side*.512), vec{.143, .071, .009})
			s.rod(at(cx-.156, .238, side*.515), at(cx+.156, .238, side*.515), .012, s.brightwork, cream)
		}
		// Forward-facing lights have glazed fronts and real brass bezels.
		s.box(s.bronze, cream, at(.513, .339, side*.226), vec{.016, .086, .167})
		s.box(s.cabin, vec{0, 1, 1}, at(.537, .339, side*.226), vec{.01, .062, .143})
		s.rod(at(-1.28, .474, side*.50), at(.455, .474, side*.50), .021, s.brightwork, timber)
		s.rod(at(-1.19, .562, side*.338), at(.349, .562, side*.338), .018, s.brightwork, cream)
		for _, dx := range []float32{-1.167, -.44, .326} {
			s.rod(at(dx, .51, side*.338), at(dx, .562, side*.338), .014, s.bronze, brass)
		}
		var prev vec
		for i := range 13 {
			u := (float32(i) - 6) / 6
			p := origin.Add(hullPoint(u, 1, side*.952))
			rail := p.Add(vec{0, .232 + .046*u*u, 0})
			s.rod(p, rail, .012, s.brass, iron)
			if i == 10 {
				base := rail.Add(vec{0, .022, 0})
				s.rod(rail, base, .060, s.bronze, timber)
				s.rod(base, base.Add(vec{0, .076, 0}), .045, s.navigation[index], vec{0, 1, 1})
				s.rod(base.Add(vec{0, .076, 0}), base.Add(vec{0, .09, 0}), .054, s.brass, iron)
			}
			if i > 0 {
				s.rod(prev, rail, .012, s.bronze, cream)
			}
			if side > 0 && (i == 0 || i == 12) {
				other := rail
				other[2] = z - (rail[2] - z)
				s.rod(rail, other, .016, s.bronze, cream)
			}
			prev = rail
		}
		for _, dx := range []float32{-1.25, .81} {
			p := origin.Add(hullPoint(dx/hullHalf, 1, side))
			eye := p.Add(vec{0, .233, -side * .023})
			fender := p.Add(vec{0, -.174, side * .07})
			s.rod(eye, fender, .011, s.weave, cream)
			s.ball(s.enamel, cream, fender, vec{.072, .162, .074})
			for _, dy := range []float32{-.126, .126} {
				s.ball(s.enamel, paint, fender.Add(vec{0, dy, 0}), vec{.049, .044, .049})
			}
		}
	}
}
