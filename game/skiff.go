package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/contracts/weather"
	"github.com/trogonengine/trogon/graphics/render/scene/surfaces"
	"github.com/trogonengine/trogon/simulation/physics/marine"
)

// A clinker-built rowing boat, with the stem at +X. The local origin is
// on the waterline, below the centre thwart. All measurements are metres.
const (
	skiffHalf  = 1.83
	skiffScale = .928
	skiffFlare = .835
	skiffYaw   = -.217
	skiffX     = -2.62
	skiffZ     = -26.44
)

const (
	skiffPaint = iota
	skiffTimber
	skiffMetal
	skiffRope
	skiffCloth
	skiffParts
)

func skiffBreadth(u float32) (width, slope float32) {
	return .043 + .517*(1-u*u)*(1+.26*u) + .159*(1-u), .517*(.26-2*u-.78*u*u) - .159
}

func skiffPoint(u, h, side float32) vec {
	width, _ := skiffBreadth(u)
	return vec{
		skiffHalf * u * (skiffScale + (1-skiffScale)*h),
		h * (.41 + u*u*(.116+.032*u)),
		side * width * (skiffFlare + (1-skiffFlare)*h - .48*min(0, h)*min(0, h)),
	}
}

func skiffPlanks(m detailMesh) {
	// Pigment fades across each lap. The projecting lower edge casts
	// a narrow shadow on the next plank, even at glancing angles.
	teal := vec{.034, .281, .255}
	ivory := vec{.94, .807, .566}
	for _, strake := range []struct {
		bottom, top float32
		tint        vec
	}{
		{-.75, .09, vec{.294, .051, .027}}, {.09, .16, vec{.081, .039, .021}},
		{.16, .35, teal.Mul(.8)}, {.35, .54, teal}, {.54, .73, teal.Mul(.91)},
		{.73, .91, ivory}, {.91, 1, teal.Mul(.66)},
	} {
		for _, side := range []float32{-1, 1} {
			coloredPatch(m.MeshData, 40, 4, func(x, y float32) (vec, vec) {
				u := side * (2*x - 1)
				h := strake.bottom + y*(strake.top-strake.bottom)
				p := skiffPoint(u, h, side)
				lip := ease(y*4) * (1 - y) * (1 - u*u)
				p[2] += .016 * side * lip
				wear := .85 + .14*coastNoise(5*u, 17*h) + .07*coastNoise(25*u, 3*h)
				return p, strake.tint.Mul(wear * (.76 + .24*ease(6*y)))
			})
			coloredPatch(m.MeshData, 8, 4, func(x, y float32) (vec, vec) {
				h := strake.bottom + y*(strake.top-strake.bottom)
				return skiffPoint(side, h, side*(1-2*x)), strake.tint.Mul(.8 + .19*ease(y*5))
			})
		}
	}
	coloredPatch(m.MeshData, 32, 4, func(u, v float32) (vec, vec) {
		return skiffPoint(2*u-1, -.75, 2*v-1), vec{.23, .056, .022}
	})
	for _, s := range []float32{-1, 1} {
		// Inboard skin, inner face of the transom and edge of the gunwale.
		coloredPatch(m.MeshData, 40, 8, func(x, y float32) (vec, vec) {
			u := s * (1 - 2*x)
			p := skiffPoint(u, .12+.88*y, s)
			p[0] -= .021 * u
			p[2] -= .027 * s
			return p, ivory.Mul(.66 + .23*y)
		})
		coloredPatch(m.MeshData, 8, 4, func(x, y float32) (vec, vec) {
			h := .12 + .88*y
			p := skiffPoint(s, h, s*(2*x-1))
			p[0] -= s * .021
			return p, ivory.Mul(.61 + .2*y)
		})
	}
}

// Varnished rubbing strakes, the bent frames, slatted sole and thwarts.
func skiffJoinery(m detailMesh) {
	honey := vec{.933, .752, .524}
	for _, s := range []float32{-1, 1} {
		rail := make([]vec, 41)
		for i := range rail {
			rail[i] = skiffPoint(float32(i)/20-1, 1, s).Add(vec{0, 0, -s * .009})
		}
		m.sweep(honey, .036, 10, false, rail...)
		a, b := skiffPoint(s, 1, 1), skiffPoint(s, 1, -1)
		m.rod(honey, .034, a, b)
		for i := -6; i <= 6; i++ {
			u := float32(i) * .136
			var rib []vec
			for j := range 5 {
				p := skiffPoint(u, .21+.1975*float32(j), s)
				p[0] -= .02 * u
				p[2] -= .029 * s
				rib = append(rib, p)
			}
			m.rod(honey.Mul(.845), .018, rib...)
		}
	}
	// A raised sole above the bilge keeps the moving sea below the boards.
	for j := range 10 {
		coloredPatch(m.MeshData, 32, 4, func(x, v float32) (vec, vec) {
			u := 1.938*x - .969
			p := skiffPoint(u, .253, (float32(j)+1-v)*.2-1)
			p[1] = .112 + .012*u*u + .004*float32(math.Sin(float64(v)*math.Pi))
			return p, honey.Mul((.57 + .2*coastNoise(float32(j), 3)) * (.6 + .4*ease(7*v)))
		})
	}
	for _, x := range []float32{-1.09, -.05, .972} {
		w, _ := skiffBreadth(x / skiffHalf)
		m.block(honey, vec{x, .325, 0}, vec{.128, .024, w * .927}, .01)
		for _, s := range []float32{-1, 1} {
			m.block(honey.Mul(.76), vec{x, .275, s * (w*.86 - .025)}, vec{.124, .026, .045}, .008)
		}
	}
	// Short decks at the stem and stern, supporting the mooring eyes.
	for _, s := range []float32{-1, 1} {
		coloredPatch(m.MeshData, 10, 8, func(x, y float32) (vec, vec) {
			p := skiffPoint(s*(.801+.199*x), 1, s*(1-2*y))
			p[1] -= .012
			return p, honey.Mul(.84 + .12*ease(y*3))
		})
	}
}

func skiffOars(timber, metal, paint detailMesh) {
	// Two ash oars lie across the seats. A brass collar and leather
	// sleeve protect each shaft where it bears on a rowlock.
	for _, side := range []float32{-1, 1} {
		wood := vec{1, .894, .68}
		at := func(x float32) vec { return vec{x, .38, -.11 + .091*side + .026*x} }
		timber.rod(wood, .024, at(-.86), at(1.23))
		timber.rod(wood, .032, at(1.045), at(1.24))
		timber.dome(wood, at(1.24), vec{.022, .032, .032})
		paint.rod(vec{.214, .06, .022}, .029, at(.272), at(.524))
		metal.rod(white, .033, at(.268), at(.291))
		metal.rod(white, .033, at(.514), at(.537))
		coloredPatch(timber.MeshData, 18, 12, func(u, v float32) (vec, vec) {
			s, c := math.Sincos(float64(v) * 2 * math.Pi)
			thickness := .014 + .012*ease(u*1.4)
			breadth := .017 + .062*(1-ease(u)) + .011*ease(u*6)
			p := at(-1.395 + .63*u)
			p[1] += thickness * float32(c)
			p[2] -= breadth * float32(s)
			return p, wood.Mul(.79 + .19*ease(u*3))
		})
		timber.dome(wood.Mul(.8), at(-1.393), vec{.025, .014, .079})
		b := skiffPoint(.158, 1, side)
		metal.rod(white, .014, b.Add(vec{0, -.032, 0}), b.Add(vec{0, .056, 0}))
		metal.rod(white, .011, b.Add(vec{-.043, .102, 0}), b.Add(vec{-.036, .068, 0}), b.Add(vec{0, .047, 0}), b.Add(vec{.036, .068, 0}), b.Add(vec{.043, .102, 0}))
	}
}

func skiffGear(rope, cloth, metal detailMesh) {
	// A canvas-covered lifebuoy. Four white lashings interrupt the
	// vermilion cover, with a lighter grab line looping between them.
	c := vec{-.495, .322, .772}
	coloredPatch(cloth.MeshData, 64, 12, func(u, v float32) (vec, vec) {
		a := 2 * math.Pi * float64(u)
		s, cs := math.Sincos(2 * math.Pi * float64(v))
		p := arcPoint(c, .165+.047*float32(cs), a)
		p[2] += .047 * float32(s)
		tint := vec{.925, .061, .009}
		if math.Abs(math.Cos(2*a)) < .31 {
			tint = vec{1, .92, .724}
		}
		return p, tint
	})
	loop := make([]vec, 48)
	for i := range loop {
		a := 2 * math.Pi * float64(i) / 48
		loop[i] = arcPoint(c, .226+.014*float32(math.Cos(4*a)), a)
	}
	rope.sweep(cream, .006, 6, true, loop...)
	for _, k := range []float32{-1, 1} {
		x := c[0] + .113*k
		rope.rod(cream, .009, vec{x, .383, .624}, vec{x, .458, .692}, vec{x, .458, .749}, vec{x, .441, .816}, vec{x, .395, .799})
	}
	// Stow the spare painter on the forward thwart.
	coil := make([]vec, 117)
	for i := range coil {
		t := float64(i) / 116
		a := math.Pi * 11 * t
		p := vec{.982, .36, .244}
		p[0] += (.036 + .07*float32(t)) * float32(math.Sin(a))
		p[2] += (.05 + .127*float32(t)) * float32(math.Cos(a))
		coil[i] = p
	}
	rope.sweep(cream, .009, 8, false, coil...)
	for _, eye := range skiffEyes {
		metal.rod(white, .019, eye.Sub(vec{0, .068, 0}), eye.Sub(vec{0, .024, 0}))
		metal.hoop(white, eye, .035, .009, 16, 8)
	}
	metal.rod(white, .015, vec{-1.59, .42, -.23}, vec{-1.59, 1.005, -.23}, vec{-1.58, 1.05, -.23}, vec{-1.54, 1.075, -.23}, vec{-1.36, 1.075, -.23}, vec{-1.32, 1.054, -.23}, vec{-1.31, 1.013, -.23})
}

var skiffEyes = [2]vec{{1.592, .573, .112}, {-1.646, .514, .324}}
var skiffLamp = vec{-1.31, .877, -.23}

func skiffMeshes() [skiffParts]detailMesh {
	var m [skiffParts]detailMesh
	for i, name := range [...]string{"hull", "ash and oak", "bronze", "cordage", "lifebuoy"} {
		m[i] = detailMesh{&gfx.MeshData{Label: "rowing skiff " + name, Format: gfx.MeshPosNormalUVTangentUV1Color}}
	}
	skiffPlanks(m[skiffPaint])
	skiffJoinery(m[skiffTimber])
	skiffOars(m[skiffTimber], m[skiffMetal], m[skiffPaint])
	skiffGear(m[skiffRope], m[skiffCloth], m[skiffMetal])
	return m
}

const (
	painterSteps   = 24
	painterSpacing = .14
)

type skiffState struct {
	bird, bag         cargoPiece
	parts             [skiffParts]gfx.MeshID
	painter           gfx.MeshID
	first, end, light int
	length            [2]float32
}

func skiffPainter() *gfx.MeshData {
	m := &gfx.MeshData{Label: "skiff painter", Format: gfx.MeshPosNormalUVTangent}
	var path [painterSteps + 1]vec
	for i := range path {
		path[i][2] = float32(i) * painterSpacing
	}
	const sides = 8
	if err := (surfaces.Tube{Path: path[:], Sides: sides, Radius: .014}).AppendTo(m); err != nil {
		panic(err)
	}
	for i := range path {
		for range sides + 1 {
			m.Skin = append(m.Skin, gfx.Influence{Joints: [4]uint16{uint16(i)}, Weights: [4]float32{1}})
		}
	}
	return m
}

func painterAnchor(i int) vec {
	return vec{-postSpacing * float32(i+1), .531, postZ - .138}
}

func (s *harbor) skiffFits() bool {
	// Reserve the existing sailboat's full swinging room when the
	// author has brought its mooring closer to the landing.
	return s.stage == nil || s.stage.Mooring[2] <= skiffZ-3.55 || mgl32.Abs(s.stage.Mooring[0]-skiffX) >= 6.4
}

func (s *harbor) moorSkiff() {
	if !s.skiffFits() {
		return
	}
	b := &s.skiff
	b.first = len(s.objects)
	center := vec{skiffX, seaLevel, skiffZ}
	id := mgl32.Ident4()
	for i, mat := range [skiffParts]gfx.MaterialID{s.enamel, s.brightwork, s.bronze, s.weave, s.canvas} {
		s.add(b.parts[i], mat, white, center, white, id)
	}
	// Keep the lamp last. All fittings share the hull pose and its motion history.
	for _, load := range []*cargoPiece{&b.bird, &b.bag} {
		if load.mesh != 0 {
			s.add(load.mesh, load.material, load.tint, center, white, load.transform)
		}
	}
	pos := center.Add(skiffLamp)
	s.add(s.hood, s.bronze, timber, pos, white.Mul(.72), id)
	s.add(s.guard, s.cageMetal, white, pos, white.Mul(.72), id)
	s.add(s.diffuser, s.opal, white, pos, white.Mul(.72), id)
	b.end = len(s.objects)
	b.light = len(s.lights)
	s.lights = append(s.lights, gfx.Light{Position: pos, Color: filament, Intensity: .875, Range: 2.92, Radius: .118})
	for i, eye := range skiffEyes {
		a := painterAnchor(i)
		s.add(b.painter, s.weave, cream, a, white, id)
		// Cut each rope once. Slack changes as the boat moves.
		b.length[i] = center.Add(mgl32.Rotate3DY(skiffYaw).Mul3x1(eye)).Sub(a).Len() + .073
	}
	for i := b.first; i < len(s.objects); i++ {
		s.objects[i].MotionID = uint64(i + 1)
	}
}

type skiffPose struct {
	center               vec
	yaw, sn, cs, seconds float32
}

// The fore and aft painters restrict surge and yaw. Swing largely
// perpendicular to their lead, keeping the hull clear of the seawall.
func skiffAt(w weather.Wind) skiffPose {
	t := float64(w.Seconds)
	sway := float32(math.Sin(t*.79) + .14*math.Sin(t*1.68))
	yaw := skiffYaw + .009*sway
	sn, cs := math.Sincos(float64(yaw))
	return skiffPose{vec{skiffX + .087*sway, seaLevel, skiffZ + .047*sway}, yaw, float32(sn), float32(cs), w.Seconds}
}

func (b skiffPose) waterline(x, z float32) float32 {
	dx, dz := x-b.center[0], z-b.center[2]
	if mgl32.Abs(dx) > 6 || mgl32.Abs(dz) > 6 {
		return float32(math.Inf(1))
	}
	if mgl32.Abs(dx) > 5 || mgl32.Abs(dz) > 5 {
		return 3
	}
	const length = skiffHalf * skiffScale
	long := dx*b.cs - dz*b.sn
	cross := mgl32.Abs(dx*b.sn + dz*b.cs)
	width, slope := skiffBreadth(max(-1, min(1, long/length)))
	side := cross - width*skiffFlare
	beyond := mgl32.Abs(long) - length
	if beyond > 0 && side > 0 {
		return mgl32.Vec2{beyond, side}.Len()
	}
	return max(beyond, side/mgl32.Vec2{1, slope * skiffFlare / length}.Len())
}

// One continuous mesh per line. The skin moves each ring to its arc
// length sample and aligns the ring normal with the local tangent.
func bindPainter(p *gfx.FramePacket, o *gfx.Instance, eye vec, length float32) {
	var points [painterSteps + 1]vec
	anchor := o.Transform.Col(3).Vec3()
	marine.Catenary(points[:], vec{}, eye.Sub(anchor), length)
	var joints []mgl32.Mat4
	o.Palette, joints = p.AddPalette(len(points))
	for i, q := range points {
		t := points[min(i+1, painterSteps)].Sub(points[max(i-1, 0)]).Normalize()
		rot := mgl32.QuatBetweenVectors(vec{0, 0, 1}, t).Mat4()
		rot.SetCol(3, q.Sub(rot.Col(2).Vec3().Mul(float32(i)*painterSpacing)).Vec4(1))
		joints[i] = rot
	}
}

func (b *skiffState) float(p *gfx.FramePacket, base, lights int, at skiffPose, height func(float32, float32) (float32, bool)) {
	if b.end == 0 {
		return
	}
	frame, _ := (marine.Waterplane{HalfLength: 1.19, HalfBeam: .456}).Pose(at.center, at.yaw, 0, height)
	pose := frame.Mul4(mgl32.Translate3D(-skiffX, -seaLevel, -skiffZ))
	for i := base + b.first; i < base+b.end; i++ {
		p.Instances[i].Transform = pose.Mul4(p.Instances[i].Transform)
	}
	if b.bird.mesh != 0 {
		flyBird(p, &p.Instances[base+b.first+skiffParts], at.seconds)
	}
	p.Lights[lights+b.light].Position = p.Instances[base+b.end-1].Transform.Col(3).Vec3()
	for i, eye := range skiffEyes {
		bindPainter(p, &p.Instances[base+b.end+i], frame.Mul4x1(eye.Vec4(1)).Vec3(), b.length[i])
	}
}
