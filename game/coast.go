package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/core/contracts/gfx"
)

const (
	postSpacing = 2.86
	postZ       = -18.35
	postTop     = .795
)

func (s *harbor) quay() {
	s.box(s.wall, vec{.342, .311, .248}, vec{0, -.607, -19.03}, vec{6.02, .595, .171})
	for i := range 16 {
		tint := .56 + .045*float32(i*7%5)
		s.box(s.slate, cream.Mul(tint), vec{.75*float32(i) - 5.625, .018, -18.991}, vec{.369, .043, .223})
	}
	for _, side := range []float32{-1, 1} {
		s.seawall(side)
		// Each rope spans the outer posts, leaving the landing clear.
		s.add(s.line, s.weave, cream, vec{1.5 * postSpacing * side, .556, postZ}, white, mgl32.Ident4())
		for j := 1; j <= 2; j++ {
			x := side * postSpacing * float32(j)
			s.rod(vec{x, -.65, postZ}, vec{x, .77, postZ}, .134, s.wood, timber)
			s.add(s.coil, s.weave, cream, vec{x, .46, postZ}, white, mgl32.Ident4())
			s.add(s.cap, s.bronze, timber, vec{x, postTop - .082, postZ}, white, mgl32.Ident4())
			s.rod(vec{x, .007, postZ}, vec{x, .11, postZ}, .154, s.brass, iron)
			s.rod(vec{x, .03, postZ}, vec{x, .043, postZ}, .165, s.bronze, timber)
		}
		// A bolted two-horn cleat just inside the stone edge.
		x := 2.16 * side
		s.box(s.brass, iron, vec{x, .027, -18.58}, vec{.212, .028, .107})
		for _, sign := range []float32{-1, 1} {
			s.rod(vec{x + sign*.082, .04, -18.58}, vec{x + sign*.109, .163, -18.58}, .045, s.brass, iron)
			s.rod(vec{x, .153, -18.58}, vec{x + sign*.303, .183, -18.58}, .042, s.bronze, timber)
			for _, dz := range []float32{-.068, .068} {
				s.ball(s.bronze, timber, vec{x + sign*.17, .053, -18.58 + dz}, vec{.018, .013, .018})
			}
		}
	}
}

// The boat camera can see behind the end houses. Continue the stone
// foundation below them and turn its coping around the harbour entrance.
func (s *harbor) seawall(side float32) {
	at := func(x, y, z float32) vec { return vec{x * side, y, z} }
	s.box(s.slate, vec{.53, .5, .44}, at(8.47, -.75, -3.51), vec{3.14, .742, 14.80})
	s.box(s.slate, timber, at(8.79, .011, -16.79), vec{2.81, .043, 1.61})
	for i := range 8 {
		x := 6.354 + .748*float32(i)
		s.box(s.wall, cream.Mul(.53+.042*float32(i*5%4)), at(x, -.15, -18.398), vec{.37, .19, .206})
		s.box(s.slate, cream.Mul(.72), at(x, .068, -18.379), vec{.371, .047, .274})
	}
	// The outside of the breakwater is uncut granite. Keep the inside
	// of the landing clear of both rocks and the ladder.
	rng := rand.New(rand.NewPCG(41, uint64(7+side)))
	for j := range 26 {
		z := -18.44 + float32(j)*1.07
		k := .73 + .84*rng.Float32()
		c := vec{.31, .322, .30}.Mul(.75 + .38*rng.Float32())
		s.add(s.outcrop, s.slate, c, at(11.94+.46*rng.Float32(), -.41, z), vec{1.07 * k, .63 * k, k}, mgl32.HomogRotate3DY(rng.Float32()*6))
	}
	for _, x := range []float32{7.72, 8.14} {
		s.rod(at(x, -.92, -18.87), at(x, .34, -18.87), .024, s.zinc, timber)
		s.rod(at(x, .34, -18.87), at(x, .34, -18.44), .024, s.zinc, timber)
		s.rod(at(x, .34, -18.44), at(x, .096, -18.44), .024, s.zinc, timber)
	}
	for i := range 5 {
		y := .006 - .22*float32(i)
		s.rod(at(7.72, y, -18.87), at(8.14, y, -18.87), .021, s.zinc, timber)
	}
	// Mount warm lamps over the edge so the light reaches the water
	// without a second source buried beneath the quay.
	for _, x := range []float32{6.27, 10.81} {
		p := at(x, 1.23, -18.68)
		s.rod(at(x, .03, -18.42), at(x, 1.58, -18.42), .047, s.brass, iron)
		s.rod(at(x, 1.53, -18.41), at(x, 1.53, -18.68), .03, s.bronze, timber)
		s.rod(at(x, 1.53, -18.68), at(x, 1.39, -18.68), .025, s.bronze, timber)
		s.add(s.hood, s.bronze, timber, p, white.Mul(1.26), mgl32.Ident4())
		s.add(s.guard, s.cageMetal, white, p, white.Mul(1.26), mgl32.Ident4())
		s.add(s.diffuser, s.opal, white, p, white.Mul(1.26), mgl32.Ident4())
		s.lights = append(s.lights, gfx.Light{Position: p, Color: filament, Intensity: 1.92, Range: 4.95, Radius: .16})
	}
}

func (s *harbor) waterfront() {
	first := len(s.objects)
	s.quay()
	s.placeCargo()
	for _, part := range s.coast {
		s.add(part, s.cliff, white, vec{0, 0, coastZ}, white, mgl32.Ident4())
	}
	for _, trees := range s.groves {
		s.add(trees, s.plants[2], white, vec{0, 0, coastZ}, white, mgl32.Ident4())
	}
	s.objects = append(s.objects, s.tropical...)
	s.shore()
	s.moorSkiff()
	for j, x := range []float32{1.68, -7.08} {
		z := float32(-31 - 16*j)
		if j == 0 && s.stage != nil {
			x, z = s.stage.Mooring[0], s.stage.Mooring[2]
		}
		begin := len(s.objects)
		paint := []vec{{.047, .179, .206}, {.34, .091, .038}}[j]
		s.fittedBoat(x, z, paint)
		top := vec{x, 5.84, z}
		s.rod(vec{x, 4.082, z - .861}, vec{x, 4.082, z + .861}, .017, s.brightwork, white)
		for _, k := range []float32{-1, 1} {
			s.rod(vec{x, .17, z + k*.758}, vec{x, 4.082, z + k*.861}, .011, 0, iron)
			s.rod(vec{x, 4.082, z + k*.861}, top, .009, 0, iron)
		}
		s.rod(vec{x, 0, z}, top, .045, s.brightwork, timber)
		// Lead the sheet up from the stern to the underside of the boom,
		// leaving the space swept by the loose sail clear.
		s.rod(vec{x - 2.23, .24, z}, vec{x - 2.33, .66, z}, .015, s.weave, cream)
		if j != 0 {
			s.rod(vec{x + 2.15, .315, z}, top, .018, 0, iron)
		}
		s.rod(vec{x, .66, z}, vec{x - 2.66, .66, z}, .037, s.brightwork, timber)
		// Lash the mainsail's outer corner to the boom and run its
		// halyard to the same masthead as the forestay.
		s.rod(vec{x - 2.62, .66, z}, vec{x - 2.62, .72 + .077*mainCut.height, z}, .013, s.weave, cream)
		for k := range 8 {
			y := .72 + mainCut.height*float32(k)/7
			s.rod(vec{x - .115, y, z}, vec{x, y, z}, .013, s.brass, brass)
		}
		s.rod(vec{x - .1, 5.63, z}, top, .014, s.weave, cream)
		if j == 0 {
			s.add(s.jib, s.canvas, cream, vec{x + .099, .63, z}, white, mgl32.Ident4())
			s.rod(vec{x + .099, 5.57, z}, top, .013, s.weave, cream)
			s.rod(vec{x + .099, .63, z}, vec{x - .81, .21, z + .66}, .012, s.weave, cream)
			tack := vec{x + .099 + jibCut.width, .63 + .077*jibCut.height, z}
			s.rod(tack, vec{x + .099, 5.57, z}, .012, s.weave, cream)
			s.rod(tack, vec{x + 2.15, .315, z}, .013, s.weave, cream)
		}
		s.add(s.sail, s.canvas, vec{.68, .285, .134}, vec{x - .1, .72, z}, white, mgl32.HomogRotate3DY(math.Pi))
		s.rod(top, top.Add(vec{0, .44, 0}), .014, s.wood, timber)
		s.add(s.pennant, s.canvas, white, top.Add(vec{0, .295, 0}), white, mgl32.Ident4())
		s.ball(s.lamp, white, top.Add(vec{0, .062, 0}), vec{.048, .069, .048})
		s.boats[j] = mooring{begin, len(s.objects), x, z}
	}
	for i := first; i < len(s.objects); i++ {
		s.objects[i].ReflectInWater = true
	}
}

// Wind a single continuous line around the tapered mooring post. The
// local vertical and radial normals form the rope's round cross section.
func lineCoil() *gfx.MeshData {
	return mooringRope(5*32, .0198, func(u float32) (vec, vec, vec) {
		sn, cs := math.Sincos(float64(u) * 10 * math.Pi)
		radial := vec{float32(cs), 0, float32(sn)}
		tangent := vec{-float32(sn), .045, float32(cs)}.Normalize()
		p := radial.Mul(.144 - u*.006).Add(vec{0, .202 * u, 0})
		return p, tangent, radial
	})
}

// A catenary with both ends at the height of the post windings.
func hangingLine() *gfx.MeshData {
	const a = 3.38
	return mooringRope(36, .024, func(u float32) (vec, vec, vec) {
		x := (float64(u) - .5) * postSpacing
		h := a * (math.Cosh(x/a) - math.Cosh(.5*postSpacing/a))
		return vec{float32(x), float32(h), 0}, vec{1, float32(math.Sinh(x / a)), 0}.Normalize(), vec{0, 0, 1}
	})
}

func mooringRope(steps int, radius float32, path func(float32) (vec, vec, vec)) *gfx.MeshData {
	m := &gfx.MeshData{Label: "mooring rope", Format: gfx.MeshPosNormalUVTangent}
	appendTube(m, steps, radius, path)
	return m
}

// Sweep a circular section through a path's orthonormal frames. Each
// call appends a separate surface to the same indexed mesh.
func appendTube(m *gfx.MeshData, steps int, radius float32, path func(float32) (vec, vec, vec)) {
	start := uint32(len(m.Vertices) / m.Format.Floats())
	const sides = 8
	for i := 0; i <= steps; i++ {
		u := float32(i) / float32(steps)
		p, tangent, radial := path(u)
		up := tangent.Cross(radial)
		for j := 0; j <= sides; j++ {
			v := float32(j) / sides
			s, c := math.Sincos(float64(v) * 2 * math.Pi)
			n := radial.Mul(float32(c)).Add(up.Mul(float32(s)))
			q := p.Add(n.Mul(radius))
			m.Vertices = append(m.Vertices, q[0], q[1], q[2], n[0], n[1], n[2], u*35, v, tangent[0], tangent[1], tangent[2], -1)
			if i > 0 && j > 0 {
				k := start + uint32(i*(sides+1)+j)
				m.Indices = append(m.Indices, k-sides-2, k-sides-1, k, k-sides-2, k, k-1)
			}
		}
	}
}

const seaLevel = -.41

// An irregular slab, broad at the waterline with a fractured, sloping top.
func coastalRock() *gfx.MeshData {
	profile := []ring{{.92, -1.2}, {1, -.22}, {.94, .42}, {.78, .69}, {.38, .78}, {.002, .79}}
	return revolved("wave-cut rock", 13, len(profile), func(i int, a float64) ring {
		r := profile[i]
		r.radius *= float32(1 + .16*math.Cos(3*a+.6) + .094*math.Sin(5*a))
		r.height += r.radius * float32(.32*math.Cos(a)+.14*math.Sin(4*a+.38*float64(i)))
		return r
	})
}

// Low rocks, small groves and a harbour light at the channel entrance
// give the distant shore a waterline and a sense of scale.
func (s *harbor) shore() {
	rng := rand.New(rand.NewPCG(81, 72))
	for _, side := range []float32{-1, 1} {
		for x := float32(9); x < 40; x += .36 + rng.Float32()*.86 {
			z := float32(-40)
			for z > -66 && s.seabed(x*side, z) < -.18 {
				z -= .12
			}
			if z <= -66 {
				continue
			}
			point := vec{side * x, seaLevel, z}
			bank := coastNoise(x*.38, side*5)
			for j := range rng.IntN(4) {
				r := (.29 + .22*bank) * (.32 + 1.42*rng.Float32())
				v := point.Add(vec{.39 * rng.Float32(), -.13 + r*.25, float32(j) * .49})
				s.add(s.outcrop, s.slate, vec{.423, .411, .393}.Mul(.54+rng.Float32()*.55), v, vec{r * 1.42, r * .84, r}, mgl32.HomogRotate3DY(rng.Float32()*6))
			}
			if (x > 15 && x < 18 && side > 0) || rng.Float32() > .17 {
				continue
			}
			for range 2 + rng.IntN(3) {
				px, pz := point[0]+rng.Float32()*1.8-.9, z-rng.Float32()*.82-.31
				h := s.seabed(px, pz)
				if h < -.28 || h > 1.35 {
					continue
				}
				base := vec{px, h - .14, pz}
				scale := .26 + .37*rng.Float32()
				top := base.Add(vec{0, 3.85 * scale, 0})
				s.rod(base, top, .094*scale, s.bark, white)
				s.add(s.crown, s.leaf, vec{.161, .271, .073}, top, vec{1.62, 1.83, 1.62}.Mul(scale), mgl32.HomogRotate3DY(rng.Float32()*6))
			}
		}
	}
	at := lighthouse
	for i := range 15 {
		sn, cs := math.Sincos(float64(i)*.35 - .7)
		scale := .43 + .49*rng.Float32()
		p := at(seaLevel + .045).Add(vec{float32(cs) * 1.84, 0, float32(sn) * 1.18})
		s.add(s.outcrop, s.slate, timber.Mul(.51), p, vec{1.32, .87, 1}.Mul(scale), mgl32.HomogRotate3DY(rng.Float32()*6))
	}
	red := vec{.77, .11, .039}
	s.rod(at(-.82), at(.46), 1.17, s.wall, vec{.48, .46, .42})
	s.rod(at(.41), at(.53), 1.16, s.slate, timber)
	s.rod(at(.43), at(3.63), .73, s.paint, cream)
	s.box(s.wood, timber, at(.984).Add(vec{0, 0, .682}), vec{.188, .457, .052})
	s.box(s.brass, iron, at(1.49).Add(vec{0, 0, .75}), vec{.26, .04, .155})
	s.box(s.sea, white, at(1.944).Add(vec{0, 0, .693}), vec{.116, .16, .026})
	s.rod(at(3.41), at(3.57), .792, s.paint, cream)
	s.rod(at(2.28), at(2.96), .71, s.paint, red)
	s.rod(at(3.54), at(3.71), .96, s.brass, iron)
	s.rod(at(3.67), at(4.42), .46, s.brass, iron)
	s.rod(at(3.93), at(4.37), .47, s.lamp, white)
	s.lights = append(s.lights, gfx.Light{Position: at(4.15), Color: filament, Intensity: 2.7, Range: 2.08, Radius: .44})
	s.add(s.casework, s.paint, red, at(4.39), vec{.65, .63, .65}, mgl32.Ident4())
	for i := range 10 {
		point := func(j int, y, r float32) vec {
			sn, cs := math.Sincos(float64(j) * math.Pi / 5)
			return at(y).Add(vec{float32(sn) * r, 0, float32(cs) * r})
		}
		s.rod(point(i, 3.68, .84), point(i, 4.09, .84), .019, s.brass, iron)
		s.rod(point(i, 4.09, .84), point(i+1, 4.09, .84), .028, s.brass, iron)
		s.rod(point(i, 3.9, .46), point(i, 4.46, .46), .037, s.brass, iron)
	}
}
