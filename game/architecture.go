package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
)

var (
	iron   = vec{.055, .063, .061}
	cream  = vec{.87, .77, .56}
	brass  = vec{.63, .34, .12}
	timber = vec{.72, .66, .57}
)

type facade func(depth, y, along float32) vec

// Leave the uphill end of each display clear of the next flight.
// The shop cameras and light fittings follow these same offsets.
const (
	fruitOffset  = -.24
	flowerOffset = -.62
)

func (at facade) shift(dz float32) facade {
	return func(d, y, u float32) vec { return at(d, y, u+dz) }
}

func (s *harbor) rod(a, b vec, rad float32, mat gfx.MaterialID, c vec) {
	d := b.Sub(a)
	s.add(s.shaft, mat, c, a.Add(b).Mul(.5), vec{rad, d.Len() * .505, rad}, mgl32.QuatBetweenVectors(vec{0, 1, 0}, d.Normalize()).Mat4())
}

func (s *harbor) populate() []render.Cable {
	rng := rand.New(rand.NewPCG(78, 541))
	var anchors [4][2]float32
	var corners [2]vec
	s.add(s.road, s.stone, vec{.81, .87, .91}, vec{}, white, mgl32.Ident4())
	s.waterfront()
	streetStart := len(s.objects)
	plaster := []vec{{.75, .46, .29}, {.89, .74, .5}, {.38, .58, .64}, {.86, .54, .18}, {.65, .3, .21}}
	shutters := []vec{{.15, .25, .2}, {.028, .17, .16}, {.12, .17, .27}, {.26, .078, .041}, {.1, .23, .18}}
	for side, sign := range []float32{-1, 1} {
		s.paveWalk(side, sign)
		// Preserve the seeded sequence for the shopfront details.
		for range 40 {
			rng.Float32()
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
			var at facade = func(d, height, u float32) vec { return vec{x - sign*d, y + height, z + u} }
			c := (i + side*3) % 5
			face := mgl32.HomogRotate3DY(-sign * math.Pi / 2)
			s.house(at, face, h, plaster[c], shutters[c], i, side)
			// The masonry under each lot steps up, but its windows stay level.
			if dy := walkLevel(z, false); dy > 0 {
				s.box(s.slate, timber, at(-2.07, -dy/2-.04, 0), vec{2.119, dy/2 + .047, 2.499})
			}
			if i == 0 {
				corners[side] = at(-.09, h-.38, 2.51)
			}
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
				style := plainRails
				if i == 0 && side == 0 {
					style = clockRails
				} else if i == 0 || i == 3 {
					style = shellRails
				}
				s.balcony(at, 3.14, shutters[c], face, style)
				if i == 0 {
					s.shopGallery(at, face, side)
				}
			}
			if i == 2 || i == 4 {
				s.awning(at, sign, shutters[c])
			}
			if i == 0 || i == 2 || i == 4 || side == 1 {
				u := float32(-1.94)
				if i == 0 {
					u = -1.1
				}
				s.pot(at(.73, .103, u), .78+.29*rng.Float32(), rng.Float32()*6, (i+side+2)%4)
			}
			if i == 1 && side == 0 || i == 3 {
				u := float32(2.03)
				if i == 3 {
					u = 2.51
				}
				dy := walkLevel(z+u, false) - walkLevel(z, false)
				s.pot(at(.64, .103+dy, u), .91, rng.Float32()*6, 1)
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
				s.fruitStand(at.shift(fruitOffset))
			} else if i == 3 && side == 0 {
				s.flowers(at.shift(flowerOffset))
			}
			if stopHere {
				// Keep the cone on the merchandise and clear of the awning.
				stop := &s.stops[i-1]
				u := []float32{.21, .56 + fruitOffset, .61 + flowerOffset}[i-1]
				s.rod(at(.16, 2.609, u), at(.716, 2.609, u), .019, s.brass, iron)
				s.rod(at(.716, 2.609, u), at(.716, 2.45, u), .016, s.brass, iron)
				stop.bracket = len(s.lights)
				s.downlight(at(.716, 2.302, u), vec{0, -1, 0}, 1.86, 3.17)
				stop.window = len(s.lights)
			}
			window := gfx.Light{Type: gfx.LightRect, Shadows: true, Position: at(.39, 1.73, .64), Direction: vec{-sign, -.12, 0}, Width: 2.08, Height: 1.38, Color: vec{1, .56, .28}, TwoSided: true, Intensity: 2.76, Range: 3.06}
			if slot == 7 {
				// Clear the upper shelf. The former vertical emitter cut
				// through the fruit and left sharp unlit patches on it.
				window.Position = at(.743, 1.903, .55+fruitOffset)
				window.Direction = vec{.59, -1, 0}.Normalize()
				window.Width, window.Height = 1.91, .39
				window.Color = vec{1, .786, .535}
				window.Intensity = 2.49
			}
			s.lights = append(s.lights, window)
			g := s.groups[slot]
			s.liftBlock(g.first, g.light, walkLevel(z, false))
			s.endGroup(slot)
		}
		for row := range palmRows {
			slot := 10 + side*5 + row
			s.beginGroup(slot)
			base := s.palmBase(side*5 + row)
			base[1] += walkLevel(base[2], false)
			s.streetPalmAt(sign, base, 6.32+1.25*rng.Float32(), rng.Float32()*6)
			s.endGroup(slot)
		}
	}
	var cables []render.Cable
	for j, z := range []float32{2.65, -2.64, -7.76, -13.38} {
		wire := func(x float32) vec {
			return vec{x, walkLevel(z, false) + 3.66 + .031*x*x + .11*float32(j), z + x*(.084-.032*float32(j))}
		}
		for _, x := range anchors[j] {
			s.ball(s.brass, brass, wire(x), vec{.103, .047, .047})
		}
		// Keep every pendant attached if a stage moves a facade inwards.
		// The outer bulbs sit at knots -28 and 28.
		const spacing = float32(.186)
		left := min(-28*spacing, anchors[j][0], anchors[j][1])
		right := max(28*spacing, anchors[j][0], anchors[j][1])
		span := []vec{wire(left)}
		for i := -30; i <= 30; i++ {
			x := float32(i) * spacing
			at := wire(x)
			if x > left && x < right {
				span = append(span, at)
			}
			if i%4 == 0 {
				drop := .069 + .065*rng.Float32()
				cables = append(cables, render.Cable{Points: []vec{at, at.Sub(vec{0, drop, 0})}, Radius: .009})
				s.rod(at.Sub(vec{0, drop - .042, 0}), at.Sub(vec{0, drop, 0}), .024, s.brass, iron)
				center := at.Sub(vec{0, drop + .054, 0})
				s.ball(s.lamp, white, center, vec{.048, .064, .048})
				// Short reach for the wire, foliage and walls. The shared
				// shadow cone below handles the longer throw onto the street.
				s.lights = append(s.lights, gfx.Light{Position: center, Color: filament, Intensity: .38, Range: 1.63, Radius: .051})
			}
		}
		cables = append(cables, render.Cable{Points: append(span, wire(right)), Radius: .008})
		// Each row lights the walkway below it. One broad cone covers
		// the row with one shadow face instead of a six-face point light.
		s.lights = append(s.lights, gfx.Light{Type: gfx.LightSpot, Position: wire(0).Sub(vec{0, .22, 0}), Direction: vec{0, -1, 0}, Inner: .99, Outer: 1.35, Color: filament, Intensity: 6.3, Range: 5.8, Radius: .38, Shadows: true, Volumetric: .23})
	}
	first, light := len(s.objects), len(s.lights)
	s.parkBicycle()
	s.liftBlock(first, light, walkLevel(bikeZ, false))
	first, light = len(s.objects), len(s.lights)
	s.parkScooter()
	s.liftBlock(first, light, walkLevel(scooterZ, false))
	s.parkGelato()
	s.inland()
	first, light = len(s.objects), len(s.lights)
	n := len(cables)
	cables = s.squareLights(cables, corners)
	s.liftBlock(first, light, highStreet)
	for _, wire := range cables[n:] {
		for i := range wire.Points {
			wire.Points[i][1] += highStreet
		}
	}
	if s.stage != nil && s.stage.ReflectBuildings {
		for i := streetStart; i < len(s.objects); i++ {
			s.objects[i].ReflectInWater = true
		}
	}
	return cables
}

func (s *harbor) house(at facade, face mgl32.Mat4, h float32, wall, accent vec, i, side int) {
	s.box(s.wall, wall, at(-2.47, h/2, 0), vec{1.53, h / 2, 2.499})
	if i == 0 || i == 4 {
		// The return walls face the terrace and the water. Keep these
		// shutters in the shop's group when the building is moved.
		end, rot := float32(1), mgl32.Ident4()
		if i == 4 {
			end, rot = -1, mgl32.HomogRotate3DY(math.Pi)
		}
		s.shopEnd(elevation{at(-2, 0, end*2.5), rot}, h, accent, side+i/2)
		if i == 4 {
			// The two end houses now have inhabited garden elevations.
			e := elevation{at(-4.006, 0, 0), face.Mul4(mgl32.HomogRotate3DY(math.Pi))}
			s.cornice(e, 2.49, h, false)
			s.add(s.town.course, s.dressed, white, e.at(0, h-2.54, .018), vec{2.51, 1, 1}, e.face)
			for j, k := range []float32{-1.09, 1.09} {
				upper := elevation{e.at(k, h-1.46, 0), e.face}
				s.casement(upper, accent, j == side, false)
				if j == side {
					s.flowerGuard(elevation{e.at(k, h-2.43, 0), e.face}, true)
				}
				s.casement(elevation{e.at(k, 1.6, 0), e.face}, accent, false, false)
			}
		}
	}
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
	}
	s.tiledRoof(at(-2, h, 0), 2, 2.5, wall, true)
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
	s.add(s.front.lip, s.wood, timber, at(0, 0, .64), white, face)
	back := store
	if side == 0 && i == 0 {
		back = s.wood
	}
	s.add(s.display, back, white, at(-.124, 1.598, .64), white, face)
	s.displayProps(at, face, store, side)
	s.add(s.panel, s.glass, white, at(-.018, 1.6, .64), vec{1.22, .88, 1}, face)
	frame := s.front.frame
	if side == 0 && i == 0 || store == s.shops[3] || store == s.market[0] || store == s.market[1] || store == s.market[2] {
		// Keep the full display clear of the vertical muntins.
		frame = s.front.plate
	}
	s.add(frame, s.patina, white, at(0, 0, .64), white, face)
	if i == 1 || i == 3 {
		s.add(s.front.corners, s.bronze, cream, at(0, 0, .64), white, face)
	}
	if i == 0 || i == 1 || i == 3 && side == 0 {
		for _, u := range []float32{-2.281, -.82, 2.066} {
			s.joinery(elevation{at(-.028, .099, u), face}, s.town.art.pilaster, 0, 0)
		}
		if i == 0 || side == 0 {
			s.add(s.gallery.dado, s.town.glaze, white, at(.061, .427, .64), vec{1.168, .191, 1}, face)
		}
	}
	s.entrance(at, face, accent, i == 1 || i == 3 || i == 2 && side == 1)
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
	s.cafeBase = center
	id := mgl32.Ident4()
	s.add(s.pedestal, s.brass, iron, center, white, id)
	s.add(s.tabletop, s.wood, white, center, white, id)
	s.add(s.band, s.bronze, white, center, white, id)
	s.cafeProp(s.posy, center.Add(vec{0, tableTop, 0}), posyYaw)
	s.cafeProp(s.marujo, center.Add(dogOffset), dogYaw)
	for _, k := range []float32{-1, 1} {
		s.breakfast(center, k)
		chair := at(.662, .103, .21+.614*k)
		rot := mgl32.HomogRotate3DY((1-k)*math.Pi/2 + .105*k)
		s.add(s.chair, s.wood, white, chair, white, rot)
		s.add(s.cane, s.weave, cream, chair, white, rot)
	}
}
