package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// Panel dimensions follow the applied carving on the original double door.
// Sweep one stepped section around each leaf. The two offsets at every
// corner meet along a mitre, including where the crest meets the stile.
// Local +Z faces the square. All measurements are in metres.
func doorMouldings() *gfx.MeshData {
	m := &gfx.MeshData{Label: "moulded double doors", Format: gfx.MeshPosNormalUVTangentUV1Color}
	paint := vec{.045, .227, .44}
	type step struct{ inset, z, value float32 }
	profile := []step{
		{-.025, -.009, .34}, {-.025, .018, .54}, {-.020, .024, .97},
		{-.013, .025, 1.30}, {-.009, .034, 1.17}, {-.003, .035, 1.25},
		{.002, .031, .88}, {.011, .017, .57}, {.011, -.009, .36},
	}
	for _, k := range []float32{-1, 1} {
		x := k * .41
		for _, panel := range []struct{ bottom, top, rise float32 }{{.34, 1, 0}, {1.09, 1.358, 0}, {1.46, 2.565, .108}} {
			edge := func(side int, u, inset, z float32) vec {
				w := .29 - inset
				low, high := panel.bottom+inset, panel.top-inset
				switch side {
				case 0:
					return vec{x + w*(2*u-1), low, z}
				case 1:
					return vec{x + w, low + u*(high-low), z}
				case 2:
					c := float32(math.Sin(math.Pi * float64(u)))
					return vec{x + w*(1-2*u), high + panel.rise*c*c, z}
				default:
					return vec{x - w, high - u*(high-low), z}
				}
			}
			for side := range 4 {
				steps := 1
				if side == 2 && panel.rise > 0 {
					steps = 24
				}
				for i, a := range profile[1:] {
					b := profile[i]
					coloredPatch(m, steps, 1, func(u, v float32) (vec, vec) {
						d := b.inset + v*(a.inset-b.inset)
						return edge(side, u, d, b.z+v*(a.z-b.z)), paint.Mul(b.value + v*(a.value-b.value))
					})
				}
			}
		}
		tintedBlock(m, vec{k * .027, 1.461, .012}, vec{.024, 1.253, .028}, .006, paint, mgl32.Vec2{k, 0})
		tintedBlock(m, vec{k * .796, 1.461, .009}, vec{.026, 1.253, .031}, .007, paint, mgl32.Vec2{0, k})
	}
	tintedBlock(m, vec{0, 1.461, .005}, vec{.012, 1.253, .017}, .002, paint.Mul(.12), mgl32.Vec2{})
	// Patch LODs omit the solid stiles and the relief must stay registered.
	m.LODs = nil
	return m
}

// Narrow bronze fillets catch the light along both meeting stiles. Carry
// the same patinated finish up to the leading around the stained glass.
func portalMetal() *gfx.MeshData {
	m := &gfx.MeshData{Label: "bronze fillets and tracery", Format: gfx.MeshPosNormalUVTangent}
	axis := vec{0, 0, 1}
	for _, k := range []float32{-1, 1} {
		for _, x := range []float32{.027, .796} {
			roundedBlock(m, vec{k * x, 1.458, .04}, vec{.004, 1.226, .004}, .002)
			for _, y := range []float32{.277, 1.045, 1.409, 2.62} {
				roundedBlock(m, vec{k * x, y, .045}, vec{.015, .015, .009}, .007)
			}
		}
	}
	for _, r := range []float32{.152, .315, .397} {
		appendTube(m, 64, .009, func(u float32) (vec, vec, vec) {
			s, c := math.Sincos(2 * math.Pi * float64(u))
			return vec{r * float32(c), 4.29 + r*float32(s), -.139}, vec{-float32(s), float32(c), 0}, axis
		})
	}
	for i := range 16 {
		s, c := math.Sincos(math.Pi * (float64(i) + .5) / 8)
		t := vec{float32(c), float32(s), 0}
		appendTube(m, 1, .005, func(u float32) (vec, vec, vec) {
			return vec{0, 4.29, -.142}.Add(t.Mul(.152 + .246*u)), t, axis
		})
	}
	return m
}

// Raised bases take the splash from the steps. The two returns and the
// lintel overlap the edges of the door to keep the recess closed.
func portalStone() *gfx.MeshData {
	m := &gfx.MeshData{Label: "dressed doorway stone", Format: gfx.MeshPosNormalUVTangentUV1Color}
	lay := func(p, h vec, r float32, c vec) {
		tintedBlock(m, p, h, r, c, mgl32.Vec2{p[0] * .71, p[1] * .81})
	}
	sand := vec{.88, .649, .351}
	for _, k := range []float32{-1, 1} {
		lay(vec{k * .959, 1.85, -.074}, vec{.133, 1.48, .164}, .012, sand)
		lay(vec{k * .96, 1.849, .086}, vec{.083, 1.39, .037}, .012, sand.Mul(.84))
		lay(vec{k * .844, 1.846, .097}, vec{.024, 1.402, .035}, .009, cream)
		lay(vec{k * .96, .209, -.061}, vec{.189, .208, .211}, .012, sand)
		lay(vec{k * .96, .441, -.039}, vec{.198, .042, .219}, .012, cream)
		lay(vec{k * .96, 3.184, -.04}, vec{.166, .076, .181}, .014, sand)
		lay(vec{k * .96, 3.285, -.038}, vec{.206, .045, .21}, .014, cream)
	}
	// The pilaster reeds return into the plinth and the neck of the capital.
	for _, k := range []float32{-1, 1} {
		x := k * .96
		for i := -1; i <= 1; i++ {
			lay(vec{x + float32(i)*.051, 1.793, .123}, vec{.019, 1.309, .028}, .016, sand.Mul(1.09))
		}
		for _, y := range []float32{.498, 3.088} {
			lay(vec{x, y, .08}, vec{.126, .023, .084}, .009, cream)
		}
		lay(vec{x, 3.153, .112}, vec{.133, .022, .055}, .009, sand.Mul(.85))
		lay(vec{x, 3.23, .11}, vec{.185, .021, .065}, .007, cream)
		lay(vec{k * 1.213, 3.257, -.036}, vec{.084, .088, .147}, .015, sand)
		lay(vec{k * 1.213, 3.146, -.083}, vec{.068, .067, .122}, .016, cream)
	}
	// Project the cornice over the doorway. The teeth share a recessed
	// back so that their shadow line stays readable across the square.
	lay(vec{0, 3.346, .038}, vec{1.346, .034, .157}, .009, cream)
	lay(vec{0, 3.419, -.044}, vec{1.372, .048, .14}, .008, sand.Mul(.5))
	for i := -11; i <= 11; i++ {
		lay(vec{.119 * float32(i), 3.422, .124}, vec{.035, .046, .054}, .006, sand)
	}
	lay(vec{0, 3.49, .033}, vec{1.423, .033, .182}, .009, sand)
	lay(vec{0, 3.55, .015}, vec{1.466, .041, .234}, .011, cream)
	lay(vec{0, 3.603, .004}, vec{1.492, .021, .265}, .007, sand)
	lay(vec{0, 2.78, -.081}, vec{.83, .065, .167}, .011, sand)
	lay(vec{0, 2.803, .09}, vec{.836, .026, .03}, .008, cream)
	lay(vec{0, 3.304, -.026}, vec{.84, .044, .13}, .009, sand)
	lay(vec{0, .091, -.118}, vec{1.185, .091, .412}, .016, vec{.55, .493, .414})
	lay(vec{0, .183, .088}, vec{1.21, .024, .471}, .012, vec{.75, .693, .563})
	return m
}

func (s *harbor) portal(p vec) {
	rot := mgl32.HomogRotate3DY(math.Pi)
	d := &s.sanctuary.door
	s.add(d.mesh, d.material, d.tint, p, white, rot.Mul4(d.transform))
	s.add(s.mouldings, s.patina, white, p, white, rot)
	s.add(s.studs, s.bronze, cream, p, white, rot)
	s.add(s.casing, s.dressed, white, p, white, rot)
	scale := vec{1.94, 1.33, 1}
	s.add(s.front.arch, s.wall, cream, p, scale, rot)
	s.add(s.front.fan, s.bronze, timber, p, scale, rot)
	s.add(s.front.diffuser, s.frost, white, p, scale, rot)
}
