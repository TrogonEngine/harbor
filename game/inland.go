package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

const (
	stairZ         = float32(17.8)
	tread          = float32(.36)
	rise           = float32(.16)
	steps          = 9
	terraceY       = rise * steps
	landingZ       = stairZ + tread*steps
	stairClearance = railX - .054 - (clearance - bedRadius)
	planterZ       = stairZ - .704
	approachZ      = planterZ - .7
	terraceEnd     = float32(22.73)
)

var squarePalms = [...]vec{{-5.11, 6.22, 20.51}, {5.26, 7.4, 19.52}, {6.45, 5.57, 21.8}, {-11.86, 7.84, 22.6}, {10.8, 6.3, 25.9}}

func (s *harbor) inland() {
	s.box(s.slate, timber, vec{0, highStreet/2 - .94, 25.68}, vec{24, .928 + highStreet/2, 15.98})
	first, light := len(s.objects), len(s.lights)
	s.squareBase = len(s.objects)
	s.stairway()
	s.stairLights()
	s.add(s.capstone, s.dressed, white, vec{0, 0, stairZ}, white, mgl32.Ident4())
	s.box(s.slate, timber, vec{0, terraceY/2 - .01, landingZ + 7}, vec{14, terraceY/2 + .01, 7})
	s.landingDeck = len(s.objects)
	s.chapel(vec{.66, terraceY, 24.3})
	for _, k := range []float32{-1, 1} {
		s.box(s.wall, cream, vec{k * 8.54, .715, stairZ + 1.62}, vec{5.42, .735, 1.62})
		s.add(s.pierBody, s.wall, cream, vec{k * 3.377, 0, stairZ + .18}, white, mgl32.Ident4())
		base := vec{k * 3.377, 2.16, stairZ + .18}
		s.rod(base, base.Add(vec{0, .65, 0}), .041, s.bronze, iron)
		s.rod(base, base.Add(vec{0, .12, 0}), .094, s.bronze, timber)
		s.plazaLantern(base.Add(vec{0, .79, 0}), 1.48, 5.34)
		s.pot(vec{k * 3.62, 0, planterZ}, 1.47, k*1.3, 0)
		for j := range 5 {
			plant := j % 2
			if k < 0 && j < 2 {
				plant = 3
			}
			s.shrub(vec{k * (3.95 + .636*float32(j)), 1.418, 18.4}, 1.19+.16*float32(j%3), plant, k*float32(j))
		}
	}
	if s.garden.earth.mesh != 0 {
		s.pot(vec{2.267, terraceY, 23.511}, 1.17, facingSquare+.28, 5)
		s.pot(vec{-.933, terraceY, 23.634}, 1.14, facingSquare-.48, 3)
		s.pot(vec{-4.30, 0, 16.93}, .91, facingSquare+.02, 1)
		s.pot(vec{4.31, 0, 16.92}, .81, facingSquare+.42, 3)
	} else {
		s.pot(vec{2.267, terraceY, 23.511}, 1.17, .23, 5)
		s.pot(vec{-.933, terraceY, 23.634}, 1.14, -1.086, 3)
	}
	if tree := &s.lemon; tree.mesh != 0 {
		s.objects = append(s.objects, gfx.Instance{Mesh: tree.mesh, Material: tree.material, Color: tree.tint.Vec4(1), Transform: tree.transform})
	}
	s.pot(vec{5.828, 0, 14.823}, 1.28, 1.7, 3)
	s.pot(vec{5.396, 0, 14.26}, .827, .645, 0)
	// These palms are rooted on the upper terrace, away from the lit beds.
	for i, p := range squarePalms {
		base := vec{p[0], terraceY - .06, p[2]}
		r := mgl32.HomogRotate3DY(float32(i) * 2.4)
		s.add(s.trunk, s.bark, timber, base, vec{.85, p[1] / 7, .85}, r)
		s.add(s.crown, s.leaf, vec{.192, .302, .085}, base.Add(vec{0, p[1], 0}), vec{2.45, 2.58, 2.45}, r)
	}
	s.liftBlock(first, light, highStreet)
	// The nearest pair frame the stairway. Set the rest further up
	// the slope so they break the skyline at different depths.
	for i, h := range []vec{{-8.38, 5.72, 13.54}, {8.67, 3.49, 14.38}, {-7.95, 3.9, 24}, {8.58, 5.11, 26.33},
		{14.42, 3.61, 22}, {-14.3, 5.64, 18.91}, {-19.92, 3.43, 23.7}, {18.94, 5.8, 15.3},
		{-14.91, 3.4, 33.7}, {-9.13, 5.41, 35.9}, {-3.5, 3.45, 37.3}, {2.31, 5.55, 38.44}, {7.76, 3.86, 35.55}, {13.47, 5.33, 34.4},
		{-20.4, 3.46, 38.4}, {-13.4, 3.74, 44.4}, {7.12, 4.34, 44.1}, {16.16, 3.51, 42.6}} {
		if i == 4 {
			s.distantStart = len(s.objects)
		}
		s.hillsideHouse(h[0], h[2], h[1], i)
	}
	s.distantEnd = len(s.objects)
}

func (s *harbor) plazaLantern(p vec, scale, intensity float32) {
	s.add(s.hood, s.bronze, timber, p, white.Mul(scale), mgl32.Ident4())
	s.add(s.guard, s.cageMetal, white, p, white.Mul(scale), mgl32.Ident4())
	s.add(s.diffuser, s.opal, white, p, white.Mul(scale), mgl32.Ident4())
	s.lights = append(s.lights, gfx.Light{Position: p, Color: filament, Intensity: intensity, Range: 5.93, Radius: .2})
}

func (s *harbor) hillsideHouse(x, z, height float32, i int) {
	wall := [...]vec{{.859, .512, .171}, {.43, .677, .689}, {.79, .389, .253}, {.89, .821, .65}, {.83, .63, .389}}
	paint := [...]vec{{.047, .205, .162}, {.119, .228, .246}, {.17, .237, .192}, {.32, .106, .062}}
	wash, accent := wall[i%len(wall)], paint[i%len(paint)]
	w := float32(2.08 + .105*float32(i%4))
	y := highStreet
	if z > landingZ {
		y = highStreet + terraceY
	}
	for _, dx := range []float32{-w, 0, w} {
		y = max(y, s.seabed(x+dx, z)+.08)
	}
	at := func(dx, dy, dz float32) vec { return vec{x + dx, y + dy, z + dz} }
	if y > 0 {
		s.box(s.slate, timber, at(0, -y/2-.82, 2.4), vec{w + .056, y/2 + .82, 2.49})
	}
	s.box(s.wall, wash, at(0, height/2, 2.4), vec{w, height / 2, 2.4})
	s.box(s.slate, timber, at(0, .196, 0), vec{w + .016, .196, .075})
	s.box(s.wall, cream, at(0, height-.114, 0), vec{w + .052, .076, .156})
	s.tiledRoof(at(0, height, 2.4), w, 2.4, wash, i < 4)
	if i < 6 {
		s.cottageReturn(at, i, w, height, accent)
	}
	if i < 4 {
		e := elevation{at(0, 0, 0), mgl32.HomogRotate3DY(math.Pi)}
		s.cornice(e, w, height, true)
		if height > 5 {
			s.add(s.town.course, s.dressed, white, e.at(0, height-2.428, .02), vec{w, 1, 1}, e.face)
		}
		if i == 2 {
			s.add(s.town.ribbon, s.town.glaze, white, e.at(0, height-.493, .012), vec{w - .164, .19, 1}, e.face)
			s.add(s.town.course, s.dressed, white, e.at(0, height-.703, .015), vec{w, 1, 1}, e.face)
		}
	}
	if i < 2 {
		// The near cottages present their long sides to the square.
		k := float32(1 - 2*i)
		side := mgl32.HomogRotate3DY(k * math.Pi / 2)
		s.box(s.slate, timber, at(k*w, .207, 2.4), vec{.053, .207, 2.4})
		s.box(s.wall, cream, at(k*w, height-.175, 2.4), vec{.109, .084, 2.45})
		s.rod(at(k*(w+.107), .09, .16), at(k*(w+.107), height-.104, .16), .059, s.bronze, iron)
		for _, d := range []float32{1.23, 3.44} {
			s.casement(elevation{at(k*w, 1.54, d), side}, accent, d > 2, true)
			if height > 5 {
				s.casement(elevation{at(k*w, height-1.49, d), side}, accent, d < 2, false)
			}
		}
		if i == 0 {
			s.balcony(func(depth, y, u float32) vec { return at(w+depth, y, u+2.4) }, 2.86, accent, side, plainRails)
		}
	}
	if i%3 == 0 {
		s.box(s.wall, cream, at(w*.52, height+.576, 3.42), vec{.22, .713, .261})
		s.box(s.clay, white, at(w*.52, height+1.294, 3.42), vec{.284, .062, .306})
	}
	face := mgl32.HomogRotate3DY(math.Pi)
	for j := range 4 {
		up := j >= 2
		if up && height < 5 {
			break
		}
		dx := w * .517 * float32(2*(j%2)-1)
		dy := float32(1.473)
		if up {
			dy = height - 1.33
		}
		// Houses above the retaining wall are entered from the uphill side.
		if j == i%2 && y <= terraceY {
			if i < 4 {
				s.sideEntrance(elevation{at(dx, 0, 0), face})
				continue
			}
			s.box(s.wall, cream, at(dx, 1.214, -.044), vec{.651, 1.214, .082})
			s.box(s.patina, accent, at(dx, 1.126, -.129), vec{.526, 1.126, .04})
			s.box(s.slate, cream, at(dx, .073, -.236), vec{.719, .073, .248})
			continue
		}
		if i < 4 {
			open := (i+j)%2 == 0 || i == 2
			s.casement(elevation{at(dx, dy, 0), face}, accent, open, true)
			if open && (up || i == 2) {
				s.flowerGuard(elevation{at(dx, dy-.79, 0), face}, true)
			}
			continue
		}
		s.box(s.wall, cream, at(dx, dy, -.049), vec{.527, .814, .083})
		s.box(s.wall, cream, at(dx, dy-.789, -.074), vec{.61, .066, .19})
		if (i+j)%3 == 1 {
			s.box(s.frost, vec{.65 + .14*float32(i%3), 1, 1}, at(dx, dy, -.138), vec{.397, .686, .03})
			s.box(s.paint, accent, at(dx, dy, -.17), vec{.025, .687, .024})
			s.box(s.paint, accent, at(dx, dy, -.17), vec{.396, .035, .022})
		} else {
			s.box(s.paint, accent, at(dx, dy, -.14), vec{.403, .684, .02})
			if i < 6 {
				for _, k := range []float32{-1, 1} {
					s.add(s.shutter, s.patina, accent, at(dx+k*.203, dy, -.163), vec{.86, .74, .6}, face)
				}
			}
		}
	}
}
