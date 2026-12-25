package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/core/contracts/gfx"
)

var filament = vec{1, .54, .22}

func marketApple() *gfx.MeshData {
	profile := []ring{{.012, -.706}, {.35, -.865}, {.58, -.803}, {.84, -.448}, {1, .08}, {.98, .42}, {.8, .74}, {.53, .864}, {.28, .809}, {.016, .636}}
	return revolved("apple", 20, len(profile), func(i int, a float64) ring {
		q := profile[i]
		lobe := float32(math.Cos(5 * a))
		q.radius *= 1 + .036*lobe
		q.height += .057 * q.radius * q.height * lobe
		return q
	})
}

// The front ledge, legs and three shallow crates stay inside the
// shop's furniture strip. Leave both sides of the tree beds open.
func (s *harbor) fruitStand(at facade) {
	rng := rand.New(rand.NewPCG(134, 49))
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
	for j, tone := range []vec{{.91, .215, .025}, {.33, .471, .052}, {.69, .036, .022}} {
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
					tint[1] *= .76 + .62*rng.Float32()
					s.add(s.produce[j], s.paint, tint, p, white.Mul(r), rot)
					if layer == 1 && (j == 2 || b%2 == 0) {
						up := rot.Col(1).Vec3()
						s.rod(p.Add(up.Mul(.57*r)), p.Add(up.Mul(1.18*r)), .0025, s.wood, timber)
						if b%2 == 0 {
							leaf := p.Add(up.Mul(r)).Add(rot.Col(0).Vec3().Mul(.021))
							s.add(s.sphere, s.leaf, vec{.068, .137, .037}, leaf, vec{.027, .004, .011}, rot)
						}
					}
				}
			}
		}
	}
}

// The bulb, the mouth of the shade and the light share one origin.
func (s *harbor) downlight(center, direction vec, power, reach float32) {
	s.add(s.shade, s.bronze, white, center.Add(vec{0, .022, 0}), vec{.148, .132, .148}, mgl32.Ident4())
	s.ball(s.lamp, white, center, vec{.048, .066, .048})
	s.lights = append(s.lights, gfx.Light{
		Type: gfx.LightSpot, Position: center, Direction: direction.Normalize(), Inner: .67, Outer: 1.18,
		Color: filament, Intensity: power, Range: reach, Radius: .085, Shadows: true,
	})
}

// A real foreground layer between the glazing and the projected room.
// Offsets along the wall stay in metres as the viewer walks past.
func (s *harbor) displayProps(at facade, store gfx.MaterialID) {
	id := mgl32.Ident4()
	if store == s.shops[2] {
		return
	}
	s.box(s.wood, white, at(-.4, .769, .64), vec{.271, .047, 1.242})
	s.box(s.bronze, white, at(-.122, .801, .64), vec{.009, .009, 1.215})
	if store == s.shops[0] || store == s.shops[1] {
		for _, u := range []float32{-.216, 1.49} {
			s.rod(at(-.364, 2.482, u), at(-.364, 2.087, u), .007, 0, iron)
			s.downlight(at(-.364, 1.946, u), vec{0, -1, 0}, 1.08, 1.78)
		}
	}
	switch store {
	case s.shops[0]:
		s.bakery(at)
	case s.shops[1]:
		for n := range 7 {
			o := -.422 + .342*float32(n)
			h := .275 + .037*float32(n%3)
			c := []vec{{.071, .154, .052}, {.154, .046, .019}, {.046, .056, .035}}[n%3]
			s.add(s.bottle, s.porcelain, c, at(-.503, .818, o), vec{.048, h, .048}, id)
			s.add(s.sleeve, s.paint, cream, at(-.503, .873, o), white, id)
			s.rod(at(-.503, .803+h, o), at(-.503, .829+h, o), .021, s.bronze, white)
			for i := range 1 + n%3 {
				s.add(s.cup, s.porcelain, cream, at(-.258, .818+.047*float32(i), o+.113), vec{.051, .084, .051}, id)
			}
		}
	case s.shops[3]:
		for j := range 5 {
			p := at(-.341, .936, float32(j)*.456-.264)
			s.add(s.jar, s.tile, white, p, vec{.133, .121, .133}, id)
			s.shrub(p.Add(vec{0, .086, 0}), .383+.092*float32(j%2), j%3, float32(j)*2.4)
		}
	case s.market[1]:
		for j := range 8 {
			for k := range 2 + j%4 {
				tone := []vec{{.12, .24, .224}, {.52, .1, .068}, {.49, .304, .123}}[(j+k)%3]
				p := at(-.341, .846+.056*float32(k), -.358+.292*float32(j))
				rot := mgl32.HomogRotate3DY(.083 * float32((j+k)%3-1))
				s.add(s.cube, s.paint, tone, p, vec{.172, .028, .132}, rot)
				s.add(s.cube, s.paint, cream, p, vec{.174, .017, .127}, rot)
			}
		}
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
