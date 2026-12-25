package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/core/contracts/gfx"
)

// The double doors sit behind the outer reveal. Each leaf has two
// stiles, four rails and three panels with separate bevelled mouldings.
// Local +Z faces the square. Heights are above the terrace, in metres.
func chapelDoors() *gfx.MeshData {
	m := &gfx.MeshData{Label: "raised oak panels", Format: gfx.MeshPosNormalUVTangentUV1Color}
	rng := rand.New(rand.NewPCG(3428, 184))
	timber := vec{.87, .609, .394}
	board := func(center, half vec, radius, tone float32) {
		start := len(m.Vertices)
		offset := mgl32.Vec2{rng.Float32(), rng.Float32()}
		tintedBlock(m, center, half, radius, timber.Mul(tone*(.95+.05*rng.Float32())), offset)
		// On cross rails run the grain along the length of the piece.
		// Turn the tangent with the UV axes for the normal map.
		if half[0] > half[1] {
			for i := start; i < len(m.Vertices); i += m.Format.Floats() {
				v := m.Vertices[i:]
				v[6], v[7] = v[7], -v[6]
				t := vec(v[3:6]).Cross(vec(v[8:11]))
				copy(v[8:11], t[:])
			}
		}
	}
	// A rebated strip behind the meeting stiles closes the light gap.
	board(vec{0, 1.468, -.212}, vec{.035, 1.263, .015}, .003, .39)
	for _, k := range []float32{-1, 1} {
		x := k * .419
		board(vec{x, 1.468, -.18}, vec{.415, 1.263, .028}, .004, .53)
		for _, side := range []float32{-1, 1} {
			board(vec{x + side*.358, 1.468, -.125}, vec{.057, 1.26, .043}, .006, .92)
		}
		for _, span := range [][2]float32{{.211, .375}, {1.022, 1.147}, {1.51, 1.643}, {2.601, 2.73}} {
			board(vec{x, (span[1] + span[0]) / 2, -.125}, vec{.302, (span[1] - span[0]) / 2, .041}, .005, 1)
		}
		for _, span := range [][2]float32{{.375, 1.022}, {1.147, 1.51}, {1.643, 2.601}} {
			y, h := (span[0]+span[1])/2, (span[1]-span[0])/2
			board(vec{x, y, -.137}, vec{.273, h - .028, .036}, .018, .755)
			board(vec{x, y, -.104}, vec{.226, h - .075, .021}, .018, .89)
			for _, side := range []float32{-1, 1} {
				board(vec{x + .285*side, y, -.091}, vec{.017, h, .02}, .01, 1.095)
				board(vec{x, y + side*(h-.016), -.091}, vec{.268, .017, .02}, .01, 1.095)
			}
		}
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
	lay(vec{0, 2.78, -.081}, vec{.83, .065, .167}, .011, sand)
	lay(vec{0, 2.803, .09}, vec{.836, .026, .03}, .008, cream)
	lay(vec{0, 3.304, -.026}, vec{.84, .044, .13}, .009, sand)
	lay(vec{0, .091, -.118}, vec{1.185, .091, .412}, .016, vec{.55, .493, .414})
	lay(vec{0, .183, .088}, vec{1.21, .024, .471}, .012, vec{.75, .693, .563})
	return m
}

// An oval ring passes through the eye at the top of each escutcheon.
// Project it forward of the panel so the lower edge casts a thin shadow.
func doorPulls() *gfx.MeshData {
	m := &gfx.MeshData{Label: "cast bronze drop handles", Format: gfx.MeshPosNormalUVTangent}
	for _, sign := range []float32{-1, 1} {
		x := sign * .419
		ringAt := func(y, z, width, height, r float32) {
			appendTube(m, 32, r, func(u float32) (vec, vec, vec) {
				s, c := math.Sincos(float64(u) * math.Pi * 2)
				dx, dy := float32(c), float32(s)
				return vec{x + width*dx, y + height*dy, z}, vec{-width * dy, height * dx, 0}.Normalize(), vec{0, 0, 1}
			})
		}
		ringAt(1.39, -.073, .057, .057, .009)
		ringAt(1.39, -.062, .036, .036, .013)
		ringAt(1.322, -.004, .063, .082, .012)
		appendTube(m, 16, .016, func(u float32) (vec, vec, vec) {
			s, c := math.Sincos(float64(u) * math.Pi)
			return vec{x, 1.4 + .04*float32(c), -.077 + .099*float32(s)}, vec{0, -.04 * float32(s), .099 * float32(c)}.Normalize(), vec{1, 0, 0}
		})
		for _, y := range []float32{.29, 1.085, 1.572, 2.667} {
			for _, dx := range []float32{.098, .733} {
				appendTube(m, 1, .013, func(u float32) (vec, vec, vec) {
					return vec{sign * dx, y, -.093 + .024*u}, vec{0, 0, 1}, vec{1, 0, 0}
				})
			}
		}
	}
	return m
}

func (s *harbor) portal(p vec) {
	rot := mgl32.HomogRotate3DY(math.Pi)
	s.add(s.doors, s.oak, white, p, white, rot)
	s.add(s.pull, s.bronze, cream, p, white, rot)
	s.add(s.casing, s.limestone, white, p, white, rot)
	scale := vec{1.94, 1.33, 1}
	s.add(s.front.arch, s.wall, cream, p, scale, rot)
	s.add(s.front.fan, s.bronze, timber, p, scale, rot)
	s.add(s.front.diffuser, s.frost, white, p, scale, rot)
}
