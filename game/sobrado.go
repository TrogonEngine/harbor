package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// All joinery is authored in metres. Positive Z faces the street. A shop
// owns its entire return wall, including the light at its side entrance.
type townParts struct {
	art                                                                               architecturalArt
	casing, shutter, room, corner, course, gable, attic, brackets, lintel, lanternArm gfx.MeshID
	field, ribbon, dado                                                               gfx.MeshID
	glaze                                                                             gfx.MaterialID
}

func carvedStone(label string) *gfx.MeshData {
	return &gfx.MeshData{Label: label, Format: gfx.MeshPosNormalUVTangentUV1Color}
}

func ashlar(m *gfx.MeshData, p, h vec, bevel float32, c vec) {
	tintedBlock(m, p, h, bevel, c, mgl32.Vec2{p[0]*.51 + p[1], p[1] * .81})
}

// The load-bearing jambs wrap the pocket containing the curtain and sash.
// The cap and drip project beyond the finished face of the shutters.
func windowStone() *gfx.MeshData {
	m := carvedStone("carved window surround")
	for _, k := range []float32{-1, 1} {
		ashlar(m, vec{k * .536, 0, .065}, vec{.078, .774, .101}, .01, cream)
		ashlar(m, vec{k * .497, 0, .153}, vec{.019, .756, .033}, .006, white)
		ashlar(m, vec{k * .542, .725, .075}, vec{.101, .044, .131}, .009, white)
		ashlar(m, vec{k * .426, -.885, .074}, vec{.07, .094, .115}, .012, cream)
		ashlar(m, vec{k * .426, -.849, .113}, vec{.089, .037, .14}, .007, white)
	}
	ashlar(m, vec{0, .788, .069}, vec{.61, .071, .119}, .009, cream)
	ashlar(m, vec{0, .861, .099}, vec{.664, .034, .141}, .007, white)
	ashlar(m, vec{0, .919, .079}, vec{.707, .032, .197}, .009, cream)
	ashlar(m, vec{0, .81, .17}, vec{.084, .089, .084}, .011, white)
	ashlar(m, vec{0, -.771, .1}, vec{.672, .057, .197}, .011, white)
	ashlar(m, vec{0, -.828, .062}, vec{.606, .026, .144}, .007, cream)
	return m
}

func shutterRails() *gfx.MeshData {
	m := &gfx.MeshData{Label: "framed louvres", Format: gfx.MeshPosNormalUVTangent}
	roundedBlock(m, vec{0, 0, -.037}, vec{.217, .693, .032}, .008)
	for _, k := range []float32{-1, 1} {
		roundedBlock(m, vec{k * .195, 0, -.002}, vec{.025, .699, .041}, .006)
		roundedBlock(m, vec{0, k * .661, -.002}, vec{.173, .034, .041}, .006)
	}
	roundedBlock(m, vec{0, 0, .009}, vec{.175, .022, .029}, .005)
	return m
}

// Each cheek has a shadow return against the plaster. The uninterrupted
// inner edge lets these alternate long and short stones fit several widths.
func stoneCorner() *gfx.MeshData {
	m := carvedStone("toothed corner stones")
	for j := range 16 {
		h := float32(j) / 16
		w := .132 + .041*float32(j%2)
		for _, k := range []float32{-1, 1} {
			ashlar(m, vec{k * (2.015 - w), h + .03125, .033}, vec{w, .03096, .072}, .003, cream.Mul(.85+.037*float32(j%5)))
		}
	}
	return m
}

func stringCourse() *gfx.MeshData {
	m := carvedStone("drip and string course")
	ashlar(m, vec{0, -.044, .047}, vec{.992, .052, .092}, .008, cream)
	ashlar(m, vec{0, .024, .041}, vec{1, .029, .132}, .007, white)
	ashlar(m, vec{0, .067, .033}, vec{.987, .019, .082}, .006, cream)
	return m
}

func roofPediment() *gfx.MeshData {
	m := carvedStone("raking cornice")
	for _, k := range []float32{-1, 1} {
		first := len(m.Vertices)
		ashlar(m, vec{}, vec{1.10, .055, .101}, .008, cream)
		ashlar(m, vec{0, -.061, -.018}, vec{1.09, .024, .085}, .005, white)
		rot := mgl32.HomogRotate3DZ(-k * float32(math.Atan(roofPitch))).Mat3()
		for i := first; i < len(m.Vertices); i += m.Format.Floats() {
			for _, off := range []int{0, 3, 8} {
				p := m.Vertices[i+off : i+off+3]
				q := rot.Mul3x1(vec(p))
				if off == 0 {
					q = q.Add(vec{k, .416, .035})
				}
				copy(p, q[:])
			}
		}
	}
	return m
}

func atticVent() *gfx.MeshData {
	m := carvedStone("attic vent and dentils")
	for _, k := range []float32{-1, 1} {
		ashlar(m, vec{k * .325, .33, .047}, vec{.051, .188, .084}, .007, cream)
		ashlar(m, vec{0, .33 + k*.18, .043}, vec{.391, .044, .107}, .008, white)
	}
	for i := -8; i <= 8; i++ {
		ashlar(m, vec{.22 * float32(i), -.254, .072}, vec{.056, .063, .064}, .008, cream)
	}
	return m
}

// Scrolled supports and edge boards cast a broken shadow under the
// balconies. This is a single batch, including both ends of the fascia.
func galleryTimber() *gfx.MeshData {
	m := &gfx.MeshData{Label: "projecting gallery beams", Format: gfx.MeshPosNormalUVTangent}
	for i := -4; i <= 4; i++ {
		x := float32(i) * .505
		roundedBlock(m, vec{x, -.096, .457}, vec{.038, .048, .446}, .008)
		roundedBlock(m, vec{x, -.161, .182}, vec{.045, .045, .174}, .01)
	}
	roundedBlock(m, vec{0, -.055, .883}, vec{2.24, .041, .041}, .008)
	return m
}

func upperLintel() *gfx.MeshData {
	m := carvedStone("window hood and stone ears")
	ashlar(m, vec{0, .943, .063}, vec{.659, .047, .131}, .008, cream)
	ashlar(m, vec{0, .997, .063}, vec{.723, .024, .183}, .007, white)
	for _, k := range []float32{-1, 1} {
		ashlar(m, vec{k * .594, .835, .074}, vec{.047, .081, .111}, .009, cream)
		ashlar(m, vec{k * .508, -1.023, .08}, vec{.048, .072, .128}, .008, cream)
	}
	return m
}

func wallHook() *gfx.MeshData {
	m := &gfx.MeshData{Label: "lantern wall bracket", Format: gfx.MeshPosNormalUVTangent}
	roundedBlock(m, vec{0, .039, .069}, vec{.063, .16, .044}, .009)
	roundedBlock(m, vec{0, .186, .259}, vec{.018, .017, .202}, .005)
	appendTube(m, 9, .014, func(u float32) (vec, vec, vec) {
		a, b := math.Sincos(math.Pi * .5 * float64(u))
		return vec{0, -.08 + .266*float32(a), .091 + .266*(1-float32(b))}, vec{0, float32(b), float32(a)}, vec{1, 0, 0}
	})
	return m
}
