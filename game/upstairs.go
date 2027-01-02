package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func windowSash() *gfx.MeshData {
	m := &gfx.MeshData{Label: "timber sash", Format: gfx.MeshPosNormalUVTangent}
	for _, k := range []float32{-1, 1} {
		roundedBlock(m, vec{.585 * k, 0, .018}, vec{.056, .946, .083}, .009)
		roundedBlock(m, vec{0, .906 * k, .019}, vec{.537, .048, .081}, .009)
		roundedBlock(m, vec{.275 * k, -.32, .092}, vec{.014, .543, .017}, .005)
	}
	roundedBlock(m, vec{0, 0, .105}, vec{.026, .893, .032}, .007)
	roundedBlock(m, vec{0, .23, .079}, vec{.572, .032, .024}, .007)
	roundedBlock(m, vec{0, -.318, .073}, vec{.555, .014, .018}, .004)
	return m
}

// Gather two drops of linen near the sill. The hems and fold crests
// continue behind the sash, so they separate from it at oblique angles.
func curtains(closed bool) *gfx.MeshData {
	m := &gfx.MeshData{Label: "linen curtains", Format: gfx.MeshPosNormalUVTangentUV1Color}
	for _, k := range []float32{-1, 1} {
		coloredPatch(m, 24, 8, func(u, v float32) (vec, vec) {
			w := .115 + .24*(v-.34)*(v-.34)*2.45 + .115*(1-ease(v/.34))
			if closed {
				w = .505 + .018*k + .059*v
			}
			wave := float32(math.Cos(float64(32*u + .62*k + u*v)))
			dz := (.017+.013*v)*wave + .043*v*(1-v)
			p := vec{k * (.562 - w*u), 1.799*v - .894 + .009*wave, dz}
			color := (.706 + .268*wave) * (.78 + .21*u)
			if v == 0 || v == 1 {
				color *= .69
			}
			return p, white.Mul(color)
		})
	}
	return m
}

func (s *harbor) upperStory(at facade, face mgl32.Mat4, height float32, wall, accent vec, index, side int) {
	// Leave two real openings in the wall, from the sill to the header.
	y := height - 1.30
	s.box(s.wall, wall, at(-.095, (y-.883+2.51)*.5, 0), vec{.108, (y - .883 - 2.51) * .5, 2.495})
	s.box(s.wall, wall, at(-.095, height-.2085, 0), vec{.108, .2085, 2.495})
	s.box(s.wall, wall, at(-.095, y, 0), vec{.108, .883, .6})
	for j := range 2 {
		k := float32(2*j - 1)
		u := k * 1.15
		s.box(s.wall, wall, at(-.095, y, k*2.0975), vec{.108, .883, .3975})
		room, drape, linen := s.dimRoom, s.drawn, vec{.39, .443, .419}
		if (index+side+j)%2 == 0 {
			room, drape, linen = s.shops[2], s.drapes, vec{.96, .78, .56}
			// Soft spill reaches the recess, sill, and balcony but stops
			// above the shop. The existing shadow budget stays on the street.
			s.lights = append(s.lights, gfx.Light{
				Type: gfx.LightPoint, Position: at(.22, y-.093, u), Color: vec{1, .506, .213},
				Intensity: .574, Radius: .42, Range: 1.71,
			})
		} else if (index+j)%3 == 0 {
			drape = s.drapes
		}
		s.add(s.room, room, white, at(-.064, y, u), white, face)
		s.add(drape, s.canvas, linen, at(-.117, y, u), white, face)
		s.add(s.panel, s.glass, white, at(.049, y, u), vec{.539, .875, 1}, face)
		s.add(s.frameWood, s.wood, timber, at(0, y, u), white, face)
		s.add(s.town.lintel, s.dressed, white, at(0, y, u), white, face)
		s.box(s.wall, cream, at(.123, y-.932, u), vec{.17, .063, .74})
		if index == 2 && side == 0 {
			// Independent balconies above the striped canopy.
			s.flowerGuard(elevation{at(0, y-.945, u), face}, false)
		}
		for _, edge := range []float32{-1, 1} {
			o := u + edge*.857
			s.box(s.paint, accent, at(.074, y, o), vec{.054, .91, .223})
			s.add(s.shutter, s.patina, accent.Mul(1.96), at(.128, y, o), white, face)
		}
	}
}

func ironwork() *gfx.MeshData {
	m := &gfx.MeshData{Label: "wrought iron railing", Format: gfx.MeshPosNormalUVTangent}
	for _, h := range []float32{.128, .736, .845} {
		appendTube(m, 1, .018, func(u float32) (vec, vec, vec) {
			return vec{4.36*u - 2.18, h, 0}, vec{1, 0, 0}, vec{0, 1, 0}
		})
	}
	for j := range 15 {
		x := float32(j-7) * 2.18 / 7
		appendTube(m, 1, .012, func(u float32) (vec, vec, vec) {
			return vec{x, .847 * u, 0}, vec{0, 1, 0}, vec{1, 0, 0}
		})
		if j == 14 {
			break
		}
		// Elliptical bows meet the lower and upper rails.
		appendTube(m, 18, .011, func(u float32) (vec, vec, vec) {
			sn, cs := math.Sincos(2 * math.Pi * float64(u))
			s, c := float32(sn), float32(cs)
			return vec{x + 2.18/14 + .136*c, .431 + .288*s, 0}, vec{-.136 * s, .288 * c, 0}.Normalize(), vec{0, 0, 1}
		})
	}
	return m
}

func trough() *gfx.MeshData {
	m := &gfx.MeshData{Label: "window box", Format: gfx.MeshPosNormalUVTangent}
	roundedBlock(m, vec{}, vec{.486, .098, .15}, .024)
	roundedBlock(m, vec{0, .07, 0}, vec{.504, .024, .165}, .008)
	roundedBlock(m, vec{0, -.078, 0}, vec{.492, .012, .152}, .006)
	return m
}

type balconyStyle int

const (
	plainRails balconyStyle = iota
	shellRails
	clockRails
)

func (s *harbor) balcony(at facade, y float32, accent vec, face mgl32.Mat4, style balconyStyle) {
	ornate := style != plainRails
	s.box(s.wood, timber, at(.44, y, 0), vec{.46, .061, 2.226})
	s.add(s.town.brackets, s.wood, timber, at(0, y, 0), white, face)
	if ornate {
		// Leave the corners and the intermediate upright proud of both panels.
		for _, u := range []float32{-1.09, 1.09} {
			s.joinery(elevation{at(.83, y, u), face}, s.town.art.railing, .064, 0)
		}
	} else {
		s.add(s.railing, s.brass, iron, at(.862, y, 0), white, face)
	}
	s.box(s.wood, timber, at(.862, y+.871, 0), vec{.041, .023, 2.215})
	for _, k := range []float32{-2.18, 2.18} {
		for _, h := range []float32{.128, .736, .845} {
			s.rod(at(0, y+h, k), at(.862, y+h, k), .018, s.brass, iron)
		}
		for j := range 3 {
			x := .211 * float32(j+1)
			s.rod(at(x, y, k), at(x, y+.848, k), .012, s.brass, iron)
		}
	}
	for j := range 3 {
		o := 2.18 * float32(j-1)
		s.box(s.paint, accent, at(.856, y+.431, o), vec{.034, .445, .035})
		s.ball(s.bronze, white, at(.856, y+.915, o), vec{.053, .065, .053})
		s.rod(at(.08, y-.462, o), at(.822, y-.05, o), .031, s.brass, iron)
	}
	boxes := [2]float32{-1.26, 1.22}
	if ornate {
		// Keep the central gilt shell of each iron panel clear.
		boxes = [2]float32{-1.63, 1.62}
	}
	for _, u := range boxes {
		s.add(s.boxRim, s.clay, white, at(1.018, y+.59, u), white, face)
		for _, edge := range []float32{-.338, .338} {
			s.box(s.brass, iron, at(1.012, y+.487, u+edge), vec{.184, .012, .019})
			s.box(s.brass, iron, at(1.186, y+.58, u+edge), vec{.009, .105, .019})
			s.box(s.brass, iron, at(.844, y+.628, u+edge), vec{.017, .159, .019})
		}
		s.shrub(at(1.006, y+.672, u), .79, 0, u)
		// Trail the vine from the inner end of the box beside the clock.
		offset := float32(.251)
		if style == clockRails && u > 0 {
			offset = -.261
		}
		s.shrub(at(1.16, y+.686, u+offset), .708, 4, u+.53)
	}
}
