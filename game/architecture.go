package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/core/contracts/gfx"
)

var (
	iron   = vec{.055, .063, .061}
	cream  = vec{.87, .77, .56}
	brass  = vec{.63, .34, .12}
	timber = vec{.72, .66, .57}
)

type facade func(depth, y, along float32) vec

func (s *harbor) rod(a, b vec, rad float32, mat gfx.MaterialID, c vec) {
	d := b.Sub(a)
	s.add(s.shaft, mat, c, a.Add(b).Mul(.5), vec{rad, d.Len() * .505, rad}, mgl32.QuatBetweenVectors(vec{0, 1, 0}, d.Normalize()).Mat4())
}

func (s *harbor) populate() {
	rng := rand.New(rand.NewPCG(78, 541))
	var anchors [4][2]float32
	// The stone courses cross the road. One repeat is about 2.4 metres.
	for z := -8; z <= 5; z++ {
		for x := -2; x <= 2; x++ {
			s.add(s.panel, s.stone, vec{.81, .87, .91}, vec{float32(x) * 2.4, 0, float32(z)*2.4 + 1.2}, vec{1.2, 1.2, 1}, mgl32.HomogRotate3DX(-math.Pi/2))
		}
	}
	s.waterfront()
	streetStart := len(s.objects)
	plaster := []vec{{.75, .46, .29}, {.89, .74, .5}, {.38, .58, .64}, {.86, .54, .18}, {.65, .3, .21}}
	shutters := []vec{{.15, .25, .2}, {.028, .17, .16}, {.12, .17, .27}, {.26, .078, .041}, {.1, .23, .18}}
	for side, sign := range []float32{-1, 1} {
		s.box(s.slate, vec{.81, .83, .86}, vec{sign * (curbX + .116 + 1.85), .034, -2.5}, vec{1.85, .067, 14.95})
		for j := range 40 {
			z := float32(j)*.75 - 17
			s.add(s.kerb, s.wall, vec{.32, .35, .37}.Mul(.69+rng.Float32()*.37), vec{sign * curbX, .048, z}, white, mgl32.Ident4())
			if j%7 == 1 {
				s.box(0, vec{.006, .006, .006}, vec{sign * (curbX - .23), .002, z}, vec{.106, .003, .224})
				s.add(s.grate, s.bronze, vec{.62, .68, .69}, vec{sign * (curbX - .23), 0, z}, white, mgl32.Ident4())
			}
		}
		for i := range 5 {
			slot := side*5 + i
			s.beginGroup(slot)
			h := []float32{5.85, 5.52, 6.15, 5.4, 5.92}[(i+2*side)%5]
			x := sign * (setback + []float32{3.61, 3.46, 3.85, 3.53, 3.66}[(i+3*side)%5])
			y, z := float32(0), float32(7-5*i)
			if s.stage != nil {
				p := s.stage.Shops[side*5+i]
				x, y, z = p[0], p[1], p[2]
			}
			if i > 0 {
				anchors[i-1][side] = x
			}
			at := func(d, height, u float32) vec { return vec{x - sign*d, y + height, z + u} }
			c := (i + side*3) % 5
			face := mgl32.HomogRotate3DY(-sign * math.Pi / 2)
			s.house(at, face, h, plaster[c], shutters[c], i, side)
			stopHere := i > 0 && i <= len(stations) && sign*stations[i-1][0] > 0
			s.doorLantern(at, sign, stopHere)
			if i == 1 || i == 3 {
				u := float32(.59) - 1.27*float32(side)
				if i == 3 {
					u = -1.56 + 1.48*float32(side)
				}
				s.hangingSign(at, side+2*(i/2), u, 2.67+.07*float32(side))
			}
			if (i+side)%3 != 2 && i != 1 {
				s.balcony(at, 3.14, shutters[c], face)
			}
			if i == 2 || i == 4 {
				s.awning(at, sign, shutters[c])
			}
			if i == 0 || i == 2 || i == 4 || side == 1 {
				s.pot(at(.73, .103, -1.94), .78+.29*rng.Float32(), rng.Float32()*6, (i+side+2)%4)
			}
			if i == 1 && side == 0 || i == 3 {
				s.pot(at(.64, .103, 2.03), .91, rng.Float32()*6, 1)
			}
			if i == 1 && side == 1 {
				s.pot(at(.675, .103, 2.09), .955, 1.8, 0)
				s.pot(at(1.04, .103, 1.52), .69, .72, 1)
				s.shrub(at(.4, 3.07, 1.43), 1.116, 0, 1)
				s.shrub(at(.47, 3.08, 2.18), .817, 2, 2)
				s.box(s.clay, white, at(.38, 3.145, 1.72), vec{.227, .128, .682})
			}
			if i == 1 && side == 0 {
				s.cafe(at)
				s.chalkboard(at(1.016, .103, -1.14))
			} else if i == 2 && side == 1 {
				s.fruitStand(at)
			} else if i == 3 && side == 0 {
				s.flowers(at)
			}
			if stopHere {
				// Keep the cone on the merchandise and clear of the awning.
				stop := &s.stops[i-1]
				u := []float32{.21, .56, .61}[i-1]
				s.rod(at(.16, 2.609, u), at(.716, 2.609, u), .019, s.brass, iron)
				s.rod(at(.716, 2.609, u), at(.716, 2.45, u), .016, s.brass, iron)
				stop.bracket = len(s.lights)
				s.downlight(at(.716, 2.302, u), vec{0, -1, 0}, 1.86, 3.17)
				stop.window = len(s.lights)
			}
			s.lights = append(s.lights, gfx.Light{Type: gfx.LightRect, Shadows: true, Position: at(.39, 1.73, .64), Direction: vec{-sign, -.12, 0}, Width: 2.08, Height: 1.38, Color: vec{1, .56, .28}, TwoSided: true, Intensity: 2.76, Range: 3.06})
			s.endGroup(slot)
		}
		for row := range palmRows {
			slot := 10 + side*5 + row
			s.beginGroup(slot)
			s.streetPalmAt(sign, s.palmBase(side*5+row), 6.32+1.25*rng.Float32(), rng.Float32()*6)
			s.endGroup(slot)
		}
	}
	for j, z := range []float32{2.65, -2.64, -7.76, -13.38} {
		wire := func(x float32) vec { return vec{x, 3.66 + .031*x*x + .11*float32(j), z + x*(.084-.032*float32(j))} }
		for side, x := range anchors[j] {
			here := wire(x)
			s.rod(here, wire(float32(2*side-1)*5.58), .008, 0, iron)
			s.ball(s.brass, brass, here, vec{.103, .047, .047})
		}
		for i := -30; i <= 30; i++ {
			at := wire(float32(i) * .186)
			if i < 30 {
				s.rod(at, wire(float32(i+1)*.186), .008, 0, iron)
			}
			if i%4 == 0 {
				drop := .069 + .065*rng.Float32()
				s.rod(at, at.Sub(vec{0, drop, 0}), .009, 0, iron)
				s.rod(at.Sub(vec{0, drop - .042, 0}), at.Sub(vec{0, drop, 0}), .024, s.brass, iron)
				center := at.Sub(vec{0, drop + .054, 0})
				s.ball(s.lamp, white, center, vec{.048, .064, .048})
				// Short reach for the wire, foliage and walls. The shared
				// shadow cone below handles the longer throw onto the street.
				s.lights = append(s.lights, gfx.Light{Position: center, Color: filament, Intensity: .38, Range: 1.63, Radius: .051})
			}
		}
		// Each row lights the walkway below it. One broad cone covers
		// the row with one shadow face instead of a six-face point light.
		s.lights = append(s.lights, gfx.Light{Type: gfx.LightSpot, Position: wire(0).Sub(vec{0, .22, 0}), Direction: vec{0, -1, 0}, Inner: .99, Outer: 1.35, Color: filament, Intensity: 6.3, Range: 5.8, Radius: .38, Shadows: true, Volumetric: .23})
	}
	if s.stage != nil && s.stage.ReflectBuildings {
		for i := streetStart; i < len(s.objects); i++ {
			s.objects[i].ReflectInWater = true
		}
	}
}

func (s *harbor) house(at facade, face mgl32.Mat4, h float32, wall, accent vec, i, side int) {
	s.box(s.wall, wall, at(-2.47, h/2, 0), vec{1.53, h / 2, 2.499})
	for _, u := range []float32{-2.412, 2.412} {
		s.box(s.wall, wall, at(-.552, h/2, u), vec{.401, h / 2, .084})
	}
	// Piers and lintels stand proud of the recessed shopfront.
	s.upperStory(at, face, h, wall, accent, i, side)
	for _, u := range []float32{-2.29, -.82, 2.18} {
		w := float32(.214)
		if u > 0 {
			w = .313
		}
		s.box(s.wall, wall, at(-.086, 1.26, u), vec{.114, 1.26, w})
		s.box(s.wall, cream, at(-.04, .235, u), vec{.142, .135, w + .014})
		s.box(s.wall, cream, at(-.04, 2.46, u), vec{.134, .1, w + .02})
	}
	for _, k := range []float32{-1, 1} {
		s.box(s.wall, cream, at(0, 3.06+k*.093, 0), vec{.132 - .041*k, .045, 2.495})
		s.box(s.wall, cream, at(0, h-.19+k*.068, 0), vec{.15 - .025*k, .048, 2.49})
		tilt := float32(side*2-1) * k * .33
		s.add(s.cube, s.roof, white, at(-1.95+k*1.25, h+.38, 0), vec{1.42, .081, 2.53}, mgl32.HomogRotate3DZ(-tilt))
	}
	s.rod(at(.107, .15, 2.312), at(.107, h-.123, 2.312), .061, s.brass, iron)
	for _, y := range []float32{.33, 1.932, 2.877, h - .626} {
		s.rod(at(.107, y, 2.312), at(.107, y+.038, 2.312), .072, s.brass, brass)
	}
	s.box(s.wood, timber, at(.09, 2.57, 0), vec{.145, .056, 2.42})
	for j := range 12 {
		s.box(s.wood, timber, at(.175, h-.082, float32(j)*.413-2.25), vec{.334, .062, .042})
	}
	// Display window, ceramic dado and separate glazing.
	store := [2][5]gfx.MaterialID{
		{s.shops[2], s.shops[1], s.market[1], s.shops[3], s.market[2]},
		{s.market[1], s.shops[0], s.market[3], s.market[0], s.shops[2]},
	}[side][i]
	base := s.tile
	if (i+side)%3 == 0 {
		base = s.wall
	}
	s.box(base, white, at(-.065, .4, .64), vec{.118, .3, 1.26})
	s.box(s.wood, timber, at(.076, .685, .64), vec{.202, .054, 1.29})
	s.add(s.display, store, white, at(-.124, 1.598, .64), white, face)
	s.displayProps(at, store)
	s.add(s.panel, s.glass, white, at(-.018, 1.6, .64), vec{1.22, .88, 1}, face)
	for _, k := range []float32{-1, 1} {
		s.box(s.patina, white, at(-.032, 1.61, .64+k*1.21), vec{.154, .94, .07})
		s.box(s.wood, timber, at(-.034, 1.61, .64+k*.67), vec{.039, .894, .023})
		s.box(s.patina, white, at(.015, 1.61+k*.864, .64), vec{.096, .056, 1.24})
	}
	s.box(s.wood, timber, at(.002, 2.193, .64), vec{.057, .025, 1.23})
	// A panelled entrance with a glazed transom.
	s.box(s.patina, white, at(-.156, 1.296, -1.548), vec{.082, 1.212, .58})
	s.box(s.wall, cream, at(.058, .134, -1.55), vec{.222, .05, .59})
	for _, k := range []float32{-1, 1} {
		s.box(s.paint, accent, at(-.015, 1.339, -1.55+k*.493), vec{.118, 1.21, .063})
		for _, y := range []float32{.66, 1.63} {
			s.box(s.paint, accent, at(-.048, y, -1.55+k*.205), vec{.033, .439, .185})
			s.box(s.patina, white, at(-.008, y, -1.55+k*.205), vec{.015, .373, .136})
		}
	}
	s.box(s.sea, white, at(-.022, 2.293, -1.55), vec{.036, .149, .417})
	s.box(s.bronze, timber, at(.016, 1.063, -1.877), vec{.012, .123, .036})
	s.box(s.bronze, white, at(.023, .869, -1.55), vec{.016, .049, .133})
	s.box(s.brass, iron, at(.041, .875, -1.55), vec{.004, .018, .109})
	s.ball(s.brass, brass, at(.066, 1.106, -1.877), vec{.06, .043, .043})
}

func (s *harbor) hangingSign(at facade, index int, u, y float32) {
	s.rod(at(.024, y+.78, u), at(1.632, y+.78, u), .029, s.brass, iron)
	s.rod(at(.035, y+1.15, u), at(.82, y+.78, u), .021, s.brass, iron)
	s.ball(s.brass, brass, at(1.65, y+.78, u), vec{.048, .048, .048})
	for _, k := range []float32{-1, 1} {
		p := 1.04 + k*.35
		s.rod(at(p, y+.5, u), at(p, y+.78, u), .011, s.brass, iron)
		s.box(s.wood, timber, at(1.04, y+k*.519, u), vec{.537, .024, .062})
		s.box(s.wood, timber, at(1.04+k*.514, y, u), vec{.024, .52, .063})
		s.add(s.panel, s.signs[index], white, at(1.04, y, u+k*.046), vec{.502, .502, 1}, mgl32.HomogRotate3DY((1-k)*math.Pi/2))
	}
	s.box(s.wood, timber, at(1.04, y, u), vec{.49, .498, .041})
	s.rod(at(1.04, y+.78, u), at(1.04, y+.78, u+.48), .014, s.brass, iron)
	s.rod(at(1.04, y+.78, u+.48), at(1.04, y+.659, u+.48), .013, s.brass, iron)
	s.downlight(at(1.04, y+.521, u+.48), vec{0, -.91, -.57}, .42, 1.56)
}

func (s *harbor) awning(at facade, sign float32, c vec) {
	edge := at(awningDepth, awningHeight(0), 0)
	s.awnings = append(s.awnings, edge)
	rot := mgl32.HomogRotate3DY((1 + sign) * math.Pi / 2)
	s.add(s.canopy[0], s.canvas, c, at(0, 0, 0), white, rot)
	s.add(s.canopy[1], s.canvas, cream, at(0, 0, 0), white, rot)
	s.rod(at(1.053, 2.53, -awningHalf), at(1.053, 2.53, awningHalf), .025, s.brass, iron)
	for _, u := range []float32{-2.12, 2.12} {
		s.rod(at(.03, 2.05, u), at(1.072, 2.513, u), .017, s.brass, iron)
		s.rod(at(.03, 2.904, u), at(1.072, 2.513, u), .023, s.brass, iron)
	}
}

// A bistro set at the café window.
func (s *harbor) cafe(at facade) {
	center := at(.64, .103, .21)
	id := mgl32.Ident4()
	s.add(s.pedestal, s.brass, iron, center, white, id)
	s.add(s.tabletop, s.wood, white, center, white, id)
	s.add(s.band, s.bronze, white, center, white, id)
	s.add(s.jar, s.tile, white, center.Add(vec{0, .832, 0}), vec{.069, .074, .069}, mgl32.Ident4())
	s.shrub(center.Add(vec{0, .886, 0}), .18, 0, 1)
	for _, k := range []float32{-1, 1} {
		p := center.Add(vec{.064 * k, .759, .217 * k})
		s.add(s.saucer, s.porcelain, cream, p, white, id)
		s.add(s.cup, s.porcelain, white, p.Add(vec{0, .007, 0}), vec{.047, .073, .047}, mgl32.Ident4())
		s.ball(s.porcelain, vec{.064, .023, .005}, p.Add(vec{0, .073, 0}), vec{.041, .0015, .041})
		// A teaspoon rests on the rim of each saucer.
		bowl := p.Add(vec{-.058 * k, .017, .033})
		s.ball(s.bronze, white, bowl, vec{.011, .003, .016})
		s.rod(bowl, bowl.Add(vec{-.028 * k, .005, -.101}), .003, s.bronze, white)
		// The small loop joins the cup at the top and at the foot.
		for j := range 7 {
			edge := func(i int) vec {
				u := float64(i) * math.Pi / 7
				return p.Add(vec{k * (.036 + .024*float32(math.Sin(u)) - .006*float32(math.Cos(u))), .045 - .021*float32(math.Cos(u)), 0})
			}
			s.rod(edge(j), edge(j+1), .0046, s.porcelain, white)
		}
		chair := at(.662, .103, .21+.614*k)
		rot := mgl32.HomogRotate3DY((1-k)*math.Pi/2 + .105*k)
		s.add(s.chair, s.wood, white, chair, white, rot)
		s.add(s.cane, s.weave, cream, chair, white, rot)
	}
}
