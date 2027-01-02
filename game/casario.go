package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// Use one local frame for the four exposed shop ends and for the cottages.
// All dimensions below are relative to the finished face of the plaster.
type elevation struct {
	base vec
	face mgl32.Mat4
}

func (e elevation) at(x, y, z float32) vec {
	return e.base.Add(e.face.Mat3().Mul3x1(vec{x, y, z}))
}

func (s *harbor) cornice(e elevation, w, h float32, gable bool) {
	t := s.town
	s.add(t.corner, s.dressed, white, e.base, vec{w / 2, h - .16, 1}, e.face)
	s.add(t.course, s.dressed, white, e.at(0, h-.11, .028), vec{w + .058, 1, 1}, e.face)
	if gable {
		f := vec{w / 2, w / 2, 1}
		p := e.at(0, h, 0)
		s.add(t.gable, s.dressed, white, p, f, e.face)
		s.add(t.attic, s.dressed, white, p, f, e.face)
		s.add(s.cube, s.paint, iron, e.at(0, h+.33*f[1], .028), vec{.29 * f[0], .165 * f[1], .045}, e.face)
		s.add(s.shutter, s.patina, timber, e.at(0, h+.33*f[1], .075), vec{1.45 * f[0], .176 * f[1], .63}, e.face)
	}
}

func (s *harbor) casement(e elevation, accent vec, open, lit bool) {
	t := s.town
	if !open {
		s.joinery(e, t.art.shuttered, -.97, -.026)
		return
	}
	s.add(t.casing, s.dressed, white, e.base, white, e.face)
	// The pocket projects just beyond the solid end wall. Keep all folds
	// between the back of the room at 0.024 and the glass at 0.154 m.
	room, drape := s.dimRoom, s.drawn
	if lit {
		room, drape = s.shops[2], s.drapes
		s.lights = append(s.lights, gfx.Light{Type: gfx.LightPoint, Position: e.at(0, .02, .36), Color: vec{1, .51, .235}, Intensity: .64, Radius: .28, Range: 1.85})
	}
	s.add(t.room, room, white, e.at(0, 0, .144), white, e.face)
	s.add(drape, s.canvas, cream, e.at(0, 0, .094), vec{.82, .79, .64}, e.face)
	s.add(s.panel, s.glass, white, e.at(0, 0, .154), vec{.461, .71, 1}, e.face)
	s.add(s.frameWood, s.patina, accent, e.at(0, 0, .139), vec{.846, .813, .592}, e.face)

	for _, k := range []float32{-1, 1} {
		// Pivot the two shutters around their outside jambs. Stagger their
		// angles, keeping a clear gap between adjacent pairs of leaves.
		r := e.face.Mul4(mgl32.HomogRotate3DY(-k*.626 + .138))
		p := e.at(k*.48, 0, .239).Add(r.Mat3().Mul3x1(vec{k * .225, 0, 0}))
		s.add(t.shutter, s.paint, accent, p, white, r)
		s.add(s.shutter, s.patina, accent.Mul(1.26), p, vec{.955, .749, .72}, r)
	}
}

func (s *harbor) flowerGuard(e elevation, flowers bool) {
	// The balcony deck lies just above the midpoint of the export.
	s.joinery(e, s.town.art.balcony, -.625, -.039)
	if flowers {
		s.add(s.boxRim, s.clay, white, e.at(0, .391, .679), vec{.903, .83, .786}, e.face)
		for _, k := range []float32{-1, 1} {
			s.add(s.cube, s.brass, iron, e.at(.305*k, .318, .669), vec{.022, .016, .153}, e.face)
			s.add(s.cube, s.brass, iron, e.at(.305*k, .388, .81), vec{.018, .094, .014}, e.face)
		}
		s.shrub(e.at(-.097, .46, .657), .633, 0, e.base[0])
		s.shrub(e.at(.251, .466, .725), .61, 4, e.base[2])
	}
}

func (s *harbor) sideEntrance(e elevation) {
	s.add(s.cube, s.dressed, cream, e.at(0, .039, .076), vec{.679, .045, .321}, e.face)
	s.add(s.front.step, s.dressed, white, e.base, vec{1.13, .93, 1.12}, e.face)
	s.joinery(e, s.town.art.door, .146, -.033)
}

func (s *harbor) wallLantern(e elevation) {
	s.add(s.town.lanternArm, s.bronze, timber, e.base, white, e.face)
	s.plazaLantern(e.at(0, 0, .436), 1, 1.36)
}

// A shop facing the promenade is on a corner at either end of the block.
// Alternate a painted upper floor and cobalt tilework across the lane.
func (s *harbor) shopEnd(e elevation, h float32, accent vec, style int) {
	t := s.town
	s.cornice(e, 2, h, true)
	y := h - 1.46
	belt := y - 1.084
	s.add(t.course, s.dressed, white, e.at(0, belt, 0), vec{2.043, 1, 1}, e.face)
	if style == 0 || style == 3 {
		s.add(t.field, t.glaze, white, e.at(0, (belt+h-.175)/2, .013), vec{1.851, (h - belt - .175) / 2, 1}, e.face)
	} else {
		s.add(t.ribbon, t.glaze, white, e.at(0, belt-.242, .01), vec{1.843, .152, 1}, e.face)
	}
	for j, k := range []float32{-1, 1} {
		x := k * .925
		if j == 1 && (style == 1 || style == 2) {
			s.sideEntrance(elevation{e.at(x, 0, 0), e.face})
			for _, sign := range []float32{-1, 1} {
				s.add(s.cube, s.slate, timber, e.at(x+.773*sign, .275, .021), vec{.162, .275, .051}, e.face)
			}
		} else {
			s.add(s.cube, s.slate, timber, e.at(x, .275, .022), vec{.935, .275, .051}, e.face)
			s.casement(elevation{e.at(x, 1.548, 0), e.face}, accent, j == style%2, style%2 == 0)
		}
		open := j == style%2 || style == 1
		s.casement(elevation{e.at(x, y, 0), e.face}, accent, open, j == style%2)
		if open || style == 0 {
			s.flowerGuard(elevation{e.at(x, y-.79, 0), e.face}, j == style%2)
		}
	}
	s.wallLantern(elevation{e.at(0, 2.034, 0), e.face})
}

// The uphill wall and the two narrow alleys are visible from the stairs.
// A small service window gives the tower side a shallower clearance.
func (s *harbor) cottageReturn(at facade, i int, w, height float32, accent vec) {
	if i < 2 {
		e := elevation{at(0, 0, 4.8), mgl32.Ident4()}
		s.cornice(e, w, height, true)
		s.add(s.cube, s.slate, timber, e.at(0, .226, .018), vec{w, .226, .047}, e.face)
		s.add(s.town.dado, s.town.glaze, white, e.at(0, .668, .012), vec{w - .14, .222, 1}, e.face)
		for _, k := range []float32{-1, 1} {
			x := k * w * .47
			s.casement(elevation{e.at(x, 1.756, 0), e.face}, accent, k < 0, true)
			if height > 5 {
				s.casement(elevation{e.at(x, height-1.42, 0), e.face}, accent, k > 0, false)
				if k > 0 {
					s.flowerGuard(elevation{e.at(x, height-2.218, 0), e.face}, true)
				}
			}
		}
		return
	}
	k := float32(1)
	if i == 3 || i == 4 {
		k = -1
	}
	e := elevation{at(k*w, 0, 2.4), mgl32.HomogRotate3DY(k * math.Pi / 2)}
	s.cornice(e, 2.4, height, false)
	s.add(s.cube, s.slate, timber, e.at(0, .206, .031), vec{2.405, .206, .061}, e.face)
	for _, j := range []float32{-1, 1} {
		s.casement(elevation{e.at(j*1.098, 1.52, 0), e.face}, accent, j < 0, true)
		if height > 5 {
			s.casement(elevation{e.at(j*1.098, height-1.393, 0), e.face}, accent, j > 0, false)
		}
	}
}
