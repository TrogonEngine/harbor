package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// Two cast housings share a back, each with its own enamel face. The
// spindle sits inside the projecting bronze lip, clear of the chapter ring.
const (
	clockRadius = .485
	clockDepth  = .126
	clockY      = 3.526
	dialDepth   = .109
)

type galleryParts struct {
	disc, hour, minute, bracket, border, dado gfx.MeshID
	enamel                                    gfx.MaterialID
	fascia                                    [2]gfx.MaterialID
	hands                                     [2]int
}

// Polar UVs on a flat, circular enamel plate. Match the top of the
// baked artwork to local +Y on both sides of the street.
func clockDial() *gfx.MeshData {
	m := &gfx.MeshData{Label: "enamel dial", Format: gfx.MeshPosNormalUVTangent}
	put := func(x, y float32) {
		m.Vertices = append(m.Vertices, x*.342, y*.342, 0, 0, 0, 1, .5+.5*x, .5-.5*y, 1, 0, 0, -1)
	}
	put(0, 0)
	const n = 96
	for i := range n {
		s, c := math.Sincos(2 * math.Pi * float64(i) / n)
		put(float32(c), float32(s))
		m.Indices = append(m.Indices, 0, uint32(i+1), uint32((i+1)%n+1))
	}
	return m
}

func clockHand(minute bool) *gfx.MeshData {
	m := detailMesh{carvedStone("blued steel clock hand")}
	length, w := float32(.193), float32(.012)
	if minute {
		length, w = .292, .0078
	}
	ink := vec{.015, .031, .047}
	m.block(ink, vec{0, length * .43, 0}, vec{w, length * .48, .003}, .001)
	m.rod(ink, w*.78, vec{0, -.07, 0}, vec{0, .015, 0})
	m.hoop(ink, vec{0, -.056, 0}, .016, .005, 20, 6)
	m.dome(ink, vec{0, .796 * length, 0}, vec{1.77 * w, .173 * length, .004})
	m.dome(brass, vec{0, .796 * length, .0035}, vec{.74 * w, .092 * length, .0018})
	m.block(ink, vec{0, .962 * length, 0}, vec{w * .46, .066 * length, .0024}, .001)
	m.dome(ink, vec{}, vec{.028, .028, .006})
	if minute {
		m.dome(brass, vec{0, 0, .006}, vec{.018, .018, .009})
	}
	return m.MeshData
}

// The iron outrigger is bolted to the end post, just beyond the pots.
func clockBracket() *gfx.MeshData {
	m := detailMesh{carvedStone("gallery clock outrigger")}
	dark := vec{.129, .162, .151}
	m.block(dark, vec{-.752, .297, 0}, vec{.047, .596, .054}, .008)
	m.block(dark, vec{-.106, .721, 0}, vec{.648, .023, .028}, .006)
	m.rod(dark, .018, vec{-.752, -.149, 0}, vec{-.61, .061, 0}, vec{-.571, .387, 0})
	m.rod(dark, .022, vec{-.749, .302, 0}, vec{-.489, .452, 0}, vec{-.267, .718, 0})
	m.dome(brass, vec{.553, .721, 0}, vec{.053, .043, .044})
	for _, k := range []float32{-1, 1} {
		x := k * .236
		m.block(dark, vec{x, .558, 0}, vec{.019, .158, .02}, .005)
		m.hoop(dark, vec{x, .61, 0}, .054, .009, 24, 6)
		for _, y := range []float32{-.163, .336, .831} {
			m.dome(brass, vec{-.752, y, .054 * k}, vec{.023, .023, .009})
		}
		m.dome(brass, vec{x, .726, 0}, vec{.041, .042, .043})
		var curve []vec
		for j := range 44 {
			t := float64(j) / 43
			a := 2 * math.Pi * (.75 + 1.29*t)
			r := float32(.207 - .169*t)
			curve = append(curve, vec{-.1 + k*(.226+r*float32(math.Cos(a))), .926 + r*float32(math.Sin(a)), 0})
		}
		m.sweep(dark, .014, 8, false, curve...)
		m.dome(brass, curve[len(curve)-1], vec{.024, .024, .024})
	}
	m.rod(dark, .012, vec{-.1, .72, 0}, vec{-.1, 1.105, 0})
	m.dome(brass, vec{-.1, 1.108, 0}, vec{.032, .065, .032})
	return m.MeshData
}

func galleryFrame() *gfx.MeshData {
	m := detailMesh{carvedStone("framed gallery lettering")}
	m.block(vec{.129, .072, .043}, vec{0, 0, -.043}, vec{2.232, .175, .04}, .009)
	for _, k := range []float32{-1, 1} {
		m.block(vec{.129, .072, .043}, vec{0, .168 * k, -.014}, vec{2.254, .021, .052}, .006)
		m.block(brass, vec{0, .154 * k, .025}, vec{2.21, .005, .015}, .003)
		m.block(vec{.129, .072, .043}, vec{k * 2.203, 0, -.01}, vec{.029, .157, .034}, .005)
		m.dome(brass, vec{k * 2.204, 0, .022}, vec{.015, .015, .012})
	}
	return m.MeshData
}

func (s *harbor) shopGallery(at facade, face mgl32.Mat4, side int) {
	g := &s.gallery
	pos := at(.987, 2.971, 0)
	s.add(g.border, s.paint, white, pos, white, face)
	s.add(s.panel, g.fascia[side], white, pos, vec{2.18, .151, 1}, face)
	if side != 0 {
		return
	}
	center := at(1.614, clockY, 2.18)
	s.add(g.bracket, s.paint, white, center, white, mgl32.Ident4())
	for i, k := range []float32{1, -1} {
		rot := mgl32.HomogRotate3DY(float32(i) * math.Pi)
		s.joinery(elevation{center, rot}, s.town.art.clock, -clockRadius, 0)
		point := func(z float32) vec { return center.Add(vec{0, 0, k * (dialDepth + z)}) }
		s.add(g.disc, g.enamel, white, point(0), white, rot)
		g.hands[i] = len(s.objects)
		for j, mesh := range []gfx.MeshID{g.hour, g.minute} {
			s.add(mesh, s.paint, white, point(.009+float32(j)*.011), white, rot)
			n := len(s.objects) - 1
			s.objects[n].MotionID = uint64(n + 1)
		}
	}
}

// A fresh packet starts from the unrotated poses. Rotate in face space
// before the shop group transform so both hands stay on their spindles.
func (g *galleryParts) setTime(instances []gfx.Instance, clock dayClock) {
	if g.hands[0] == 0 {
		return
	}
	hour := clock.hour
	if !clock.active {
		hour = evening
	}
	for j, period := range []float64{12, 1} {
		angle := -2 * math.Pi * math.Mod(hour, period) / period
		turn := mgl32.HomogRotate3DZ(float32(angle))
		for _, start := range g.hands {
			obj := &instances[start+j]
			obj.Transform = obj.Transform.Mul4(turn)
		}
	}
}
