package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

var filament = vec{1, .54, .22}

// The front ledge, legs and three shallow crates stay inside the
// shop's furniture strip. Leave both sides of the tree beds open.
func (s *harbor) fruitStand(at facade) {
	rng := rand.New(rand.NewPCG(134, 49))
	s.produceShelf(at)
	s.box(s.wood, timber, at(.55, .681, .55), vec{.308, .031, .96})
	s.box(s.wood, timber, at(.55, .293, .55), vec{.257, .025, .88})
	for _, side := range []float32{-1, 1} {
		for _, x := range []float32{.31, .791} {
			s.box(s.wood, timber, at(x, .379, .55+side*.9), vec{.04, .276, .04})
		}
		s.box(s.wood, timber, at(.55, .285, .55+side*.9), vec{.269, .036, .024})
	}
	// Tilt each tray toward the pavement so both layers are visible.
	tilt := mgl32.HomogRotate3DZ(.225)
	for j, tone := range []vec{{1.32, .313, .033}, {1.81, 1.72, 1.36}, {1.94, 1.76, 1.47}} {
		u := .55 + float32(j-1)*.63
		s.add(s.basket, s.weave, timber, at(.544, .458, u), vec{.203, .14, .231}, mgl32.Ident4())
		s.add(s.cube, s.wood, timber, at(.55, .79, u), vec{.269, .015, .288}, tilt)
		for _, side := range []float32{-1, 1} {
			s.add(s.cube, s.wood, cream, at(.55, .831, u+side*.298), vec{.269, .09, .014}, tilt)
			for row := range 2 {
				s.box(s.wood, timber, at(.55+side*.257, .801-.058*side+.069*float32(row), u), vec{.015, .029, .31})
			}
			s.ball(s.bronze, white, at(.824, .813, u+.272*side), vec{.009, .009, .009})
		}
		for layer := range 2 {
			for a := range 4 - layer {
				for b := range 5 - layer {
					x := .55 + .112*(float32(a)-1.5+.5*float32(layer)) + .009*(rng.Float32()-.5)
					z := u + .111*(float32(b)-2+.5*float32(layer)) + .01*(rng.Float32()-.5)
					r := .051 + .007*rng.Float32()
					y := .805 + (.55-x)*.229 + .91*r + .076*float32(layer)
					p := at(x, y, z)
					rot := mgl32.HomogRotate3DY(rng.Float32() * 6).Mul4(mgl32.HomogRotate3DX((rng.Float32() - .5) * 1.32))
					tint := tone.Mul(.74 + .41*rng.Float32())
					tint[1] *= .81 + .49*rng.Float32()
					if layer == 1 {
						rot = mgl32.HomogRotate3DZ(.32 * float32(math.Sin(float64(5*a+2*b)))).Mul4(rot)
					}
					if j == 0 {
						s.orange(tint, p, r, rot, layer == 1 && b%2 == 0)
						continue
					}
					fruit := &s.stock.apple
					if j == 1 {
						fruit = &s.stock.pear
						r *= .91
						p[1] += .014*float32(layer) - .004
					}
					s.putStock(fruit, p, tint, rot.Mul4(mgl32.Scale3D(r, r, r)))
				}
			}
		}
	}
}

// The bulb, the mouth of the shade and the light share one origin.
func (s *harbor) downlight(center, direction vec, power, reach float32) {
	s.add(s.shade, s.bronze, white, center.Add(vec{0, .022, 0}), vec{.148, .132, .148}, mgl32.Ident4())
	// Keep sheltered fixtures identifiable even on elevated shop floors.
	s.coveredBulbs = append(s.coveredBulbs, len(s.objects))
	s.coveredLights = append(s.coveredLights, len(s.lights))
	s.ball(s.lamp, white, center, vec{.048, .066, .048})
	s.lights = append(s.lights, gfx.Light{
		Type: gfx.LightSpot, Position: center, Direction: direction.Normalize(), Inner: .67, Outer: 1.18,
		Color: filament, Intensity: power, Range: reach, Radius: .085, Shadows: true,
	})
}

const displayShelf = .816

// A real foreground layer between the glazing and the projected room.
// Offsets along the wall stay in metres as the viewer walks past.
func (s *harbor) displayProps(at facade, face mgl32.Mat4, store gfx.MaterialID, side int) {
	s.box(s.wood, white, at(-.4, displayShelf-.047, .64), vec{.271, .047, 1.242})
	s.box(s.bronze, white, at(-.122, .801, .64), vec{.009, .009, 1.215})
	if store == s.shops[0] || store == s.shops[1] {
		d, power := float32(-.364), float32(1.08)
		if store == s.shops[0] {
			d, power = -.19, 2.05
		}
		for _, u := range []float32{-.216, 1.49} {
			s.rod(at(d, 2.482, u), at(d, 2.087, u), .007, 0, iron)
			s.downlight(at(d, 1.946, u), vec{0, -1, 0}, power, 1.78)
		}
	}
	switch store {
	case s.shops[0]:
		s.bakery(at, face)
	case s.shops[1]:
		s.coffeeWindow(at, face)
		return
	case s.shops[2]:
		s.ceramicWindow(at, face, side)
		return
	case s.shops[3]:
		s.showOrchids(at, face)
		return
	case s.market[0], s.market[2]:
		s.marineWindow(at, face, store == s.market[0])
		return
	case s.market[1]:
		s.bookshop(at, face, side)
		return
	}
	s.lights = append(s.lights, gfx.Light{Position: at(-.093, 1.374, .653), Color: vec{1, .625, .326}, Intensity: .26, Range: 1.78, Radius: .27})
}

func (s *harbor) chalkboard(base vec) {
	const yaw = .568
	for _, side := range []float32{-1, 1} {
		rot := mgl32.HomogRotate3DY(yaw + (1-side)*math.Pi/2).Mul4(mgl32.HomogRotate3DX(-.21))
		loc := func(x, y, z float32) vec {
			return base.Add(vec{0, .947, 0}).Add(rot.Mul4x1(vec{x, y - .967, z}.Vec4(0)).Vec3())
		}
		s.add(s.cube, s.wood, white, loc(0, .546, 0), vec{.325, .372, .022}, rot)
		s.add(s.panel, s.menu, white, loc(0, .546, .024), vec{.302, .331, 1}, rot)
		for _, v := range []float32{-1, 1} {
			s.add(s.cube, s.wood, white, loc(v*.325, .485, 0), vec{.028, .485, .032}, rot)
			s.add(s.cube, s.wood, white, loc(0, .546+v*.351, .018), vec{.308, .024, .018}, rot)
			s.ball(s.brass, brass, loc(v*.325, .904, .034), vec{.009, .009, .009})
		}
	}
}
