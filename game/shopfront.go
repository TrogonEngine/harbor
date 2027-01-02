package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// Share the joinery across the street. Local +Z is towards the viewer,
// Y starts at street level and the door and window have separate origins.
type shopfront struct {
	diffuser                            gfx.MeshID
	casing, leaf, trim, arch, fan, step gfx.MeshID
	frame, plate, lip, corners, foyer   gfx.MeshID
}

func threshold() *gfx.MeshData {
	m := &gfx.MeshData{Label: "limestone threshold", Format: gfx.MeshPosNormalUVTangent}
	roundedBlock(m, vec{0, .134, .021}, vec{.56, .05, .259}, .015)
	roundedBlock(m, vec{0, .109, .287}, vec{.62, .021, .094}, .012)
	return m
}

func doorCasing() *gfx.MeshData {
	m := &gfx.MeshData{Label: "stepped door casing", Format: gfx.MeshPosNormalUVTangent}
	for _, k := range []float32{-1, 1} {
		roundedBlock(m, vec{k * .493, 1.339, -.08}, vec{.071, 1.21, .159}, .008)
		roundedBlock(m, vec{k * .524, 1.348, .084}, vec{.022, 1.17, .018}, .006)
		roundedBlock(m, vec{k * .435, 1.348, .079}, vec{.019, 1.174, .019}, .008)
		roundedBlock(m, vec{k * .492, .284, .066}, vec{.085, .126, .051}, .011)
		roundedBlock(m, vec{k * .492, .409, .069}, vec{.091, .019, .057}, .008)
	}
	roundedBlock(m, vec{0, 2.1, -.078}, vec{.426, .042, .131}, .009)
	roundedBlock(m, vec{0, 2.097, .054}, vec{.431, .017, .017}, .007)
	roundedBlock(m, vec{0, 2.481, -.084}, vec{.428, .038, .159}, .006)
	return m
}

// The two upper lights are open all the way through the stiles. The lower
// panels sit behind the raised field and the edge of the applied bead.
func panelDoor() *gfx.MeshData {
	m := &gfx.MeshData{Label: "painted shop door", Format: gfx.MeshPosNormalUVTangent}
	roundedBlock(m, vec{0, .687, -.167}, vec{.441, .526, .04}, .006)
	for _, k := range []float32{-1, 1} {
		roundedBlock(m, vec{k * .375, 1.127, -.151}, vec{.061, .948, .044}, .006)
		roundedBlock(m, vec{k * .158, .642, -.121}, vec{.111, .287, .014}, .009)
	}
	roundedBlock(m, vec{0, .245, -.146}, vec{.32, .061, .041}, .008)
	roundedBlock(m, vec{0, 1.093, -.139}, vec{.319, .125, .041}, .007)
	roundedBlock(m, vec{0, 2.034, -.151}, vec{.322, .047, .041}, .005)
	roundedBlock(m, vec{0, .637, -.136}, vec{.022, .351, .035}, .007)
	roundedBlock(m, vec{0, 1.601, -.153}, vec{.021, .402, .04}, .006)
	return m
}

func doorBeads() *gfx.MeshData {
	m := &gfx.MeshData{Label: "door panel mouldings", Format: gfx.MeshPosNormalUVTangent}
	for _, k := range []float32{-1, 1} {
		for _, e := range []float32{-1, 1} {
			roundedBlock(m, vec{k*.158 + e*.126, .642, -.108}, vec{.013, .317, .014}, .006)
			roundedBlock(m, vec{k * .158, .642 + e*.305, -.108}, vec{.118, .013, .014}, .006)
		}
		roundedBlock(m, vec{k * .312, 1.601, -.12}, vec{.013, .39, .022}, .006)
		roundedBlock(m, vec{0, 1.601 + k*.38, -.12}, vec{.314, .014, .023}, .006)
	}
	roundedBlock(m, vec{0, 1.764, -.139}, vec{.307, .013, .024}, .005)
	return m
}

const fanBase = 2.134

// The translucent backing scatters light from the vestibule. The radial
// falloff lives in the vertex colours, leaving the brass bars in relief.
func frostedFanlight() *gfx.MeshData {
	m := &gfx.MeshData{Label: "etched amber glass", Format: gfx.MeshPosNormalUVTangentUV1Color}
	coloredPatch(m, 24, 12, func(u, v float32) (vec, vec) {
		x := 2*u - 1
		falloff := max(.18, 1-.72*x*x-.63*v*v)
		return vec{.425 * x, fanBase + .34*v, -.143}, white.Mul(falloff)
	})
	return m
}

func archPoint(u float32) (vec, vec) {
	s, c := math.Sincos(float64(u) * math.Pi)
	return vec{.854*u - .427, fanBase + .318*float32(s), 0}, vec{.854, .318 * math.Pi * float32(c), 0}.Normalize()
}

func fanlightArch() *gfx.MeshData {
	m := &gfx.MeshData{Label: "fanlight spandrels", Format: gfx.MeshPosNormalUVTangentUV1Color}
	coloredPatch(m, 32, 2, func(u, v float32) (vec, vec) {
		p, _ := archPoint(u)
		p[1] += v * (2.493 - p[1])
		p[2] = .061
		return p, white
	})
	// Return the inner edge all the way to the plane of the glass.
	coloredPatch(m, 32, 2, func(u, v float32) (vec, vec) {
		p, _ := archPoint(u)
		p[2] = -.161 + .222*v
		return p, white.Mul(.58 + .42*v)
	})
	return m
}

func fanlightBars() *gfx.MeshData {
	m := &gfx.MeshData{Label: "sunburst fanlight", Format: gfx.MeshPosNormalUVTangent}
	axis := vec{0, 0, 1}
	hub := vec{0, fanBase, -.07}
	for j := 1; j < 8; j++ {
		p, _ := archPoint(float32(j) / 8)
		d := p.Sub(vec{0, fanBase, 0})
		appendTube(m, 1, .009, func(u float32) (vec, vec, vec) {
			return hub.Add(d.Mul(.21 + .8*u)), d.Normalize(), axis
		})
	}
	for _, r := range []float32{.22, 1} {
		appendTube(m, 32, .013, func(u float32) (vec, vec, vec) {
			p, t := archPoint(u)
			return hub.Add(p.Sub(vec{0, fanBase, 0}).Mul(r)), t, axis
		})
	}
	return m
}

func (s *harbor) entrance(at facade, face mgl32.Mat4, accent vec, lit bool) {
	const u = -1.55
	origin := at(0, 0, u)
	f := s.front
	s.add(f.step, s.wall, cream, origin, white, face)
	s.add(f.casing, s.paint, accent, origin, white, face)
	s.add(f.leaf, s.patina, white, origin, white, face)
	s.add(f.trim, s.paint, accent.Mul(1.65), origin, white, face)
	s.add(f.arch, s.paint, accent, origin, white, face)
	s.add(f.fan, s.bronze, cream, origin, white, face)
	room, drape := s.dimRoom, s.drawn
	glow := float32(0)
	if lit {
		glow = 1
		room, drape = s.shops[2], s.drapes
		// A broad, short throw tints the recess and the backs of the
		// curtains. Let the lantern light the pavement outside the door.
		s.lights = append(s.lights, gfx.Light{Type: gfx.LightPoint, Position: at(-.087, 1.83, u),
			Color: vec{1, .51, .216}, Intensity: .24, Radius: .32, Range: 1.05})
	}
	s.add(f.diffuser, s.frost, vec{glow, 1, 1}, origin, white, face)
	s.add(f.foyer, room, timber, at(-.261, 1.736, u), white, face)
	s.add(drape, s.canvas, cream, at(-.317, 1.528, u), vec{.61, .58, .7}, face)
	s.add(s.panel, s.glass, white, at(-.158, 1.604, u), vec{.347, .41, 1}, face)
	s.add(s.panel, s.glass, white, at(-.115, 2.295, u), vec{.43, .171, 1}, face)
	// Flush letter plate and a spindle with a projecting brass knob.
	s.box(s.bronze, white, at(-.089, 1.074, u), vec{.012, .049, .135})
	s.box(s.brass, iron, at(-.075, 1.073, u), vec{.004, .017, .11})
	s.box(s.bronze, timber, at(-.098, 1.075, u-.37), vec{.013, .112, .036})
	s.rod(at(-.09, 1.111, u-.37), at(-.047, 1.111, u-.37), .017, s.brass, brass)
	s.ball(s.brass, brass, at(-.031, 1.111, u-.37), vec{.037, .041, .041})
}

func displayFrame(divided bool) *gfx.MeshData {
	m := &gfx.MeshData{Label: "shop window and transom", Format: gfx.MeshPosNormalUVTangent}
	for _, k := range []float32{-1, 1} {
		roundedBlock(m, vec{k * 1.21, 1.61, -.032}, vec{.07, .94, .154}, .009)
		roundedBlock(m, vec{k * 1.21, 1.56, .119}, vec{.037, .74, .019}, .009)
		roundedBlock(m, vec{k * 1.21, .824, .108}, vec{.077, .061, .039}, .008)
		roundedBlock(m, vec{k * 1.21, 2.183, .107}, vec{.079, .043, .041}, .007)
		roundedBlock(m, vec{0, 1.61 + k*.864, .015}, vec{1.23, .056, .096}, .01)
		if divided {
			roundedBlock(m, vec{k * .67, 1.61, -.009}, vec{.027, .89, .051}, .006)
			roundedBlock(m, vec{k * .67, 1.488, .042}, vec{.015, .679, .012}, .005)
		}
		roundedBlock(m, vec{k * .325, 2.31, .003}, vec{.014, .12, .036}, .004)
	}
	roundedBlock(m, vec{0, 2.193, .012}, vec{1.166, .032, .061}, .008)
	roundedBlock(m, vec{0, 2.171, .068}, vec{1.171, .016, .018}, .006)
	return m
}

func displaySill() *gfx.MeshData {
	m := &gfx.MeshData{Label: "sill and drip moulding", Format: gfx.MeshPosNormalUVTangent}
	roundedBlock(m, vec{0, .701, .076}, vec{1.309, .039, .202}, .012)
	roundedBlock(m, vec{0, .643, .072}, vec{1.274, .024, .107}, .008)
	roundedBlock(m, vec{0, .155, .039}, vec{1.265, .061, .061}, .008)
	roundedBlock(m, vec{0, .223, .062}, vec{1.263, .014, .053}, .006)
	for _, k := range []float32{-1, 1} {
		roundedBlock(m, vec{k * 1.21, .428, .059}, vec{.049, .194, .044}, .006)
	}
	return m
}

// Each brass quadrant returns into the side post and the bottom bead
// of the transom. Keep the large central pane clear of the pendants.
func displayCorners() *gfx.MeshData {
	m := &gfx.MeshData{Label: "brass corner lights", Format: gfx.MeshPosNormalUVTangent}
	for _, k := range []float32{-1, 1} {
		for _, r := range []float32{.105, .257} {
			appendTube(m, 14, .011, func(u float32) (vec, vec, vec) {
				sn, cs := math.Sincos(float64(u) * math.Pi / 2)
				s, c := float32(sn), float32(cs)
				return vec{k * (1.145 - r*c), 2.171 - r*s, .031}, vec{k * s, -c, 0}, vec{0, 0, 1}
			})
		}
		for j := 1; j <= 3; j++ {
			sn, cs := math.Sincos(float64(j) * math.Pi / 8)
			t := vec{-k * float32(cs), -float32(sn), 0}
			appendTube(m, 1, .0075, func(u float32) (vec, vec, vec) {
				return vec{k * 1.145, 2.171, .031}.Add(t.Mul(.105 + .152*u)), t, vec{0, 0, 1}
			})
		}
	}
	return m
}
