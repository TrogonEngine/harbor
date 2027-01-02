package game

import (
	"fmt"
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// From left to right as seen from the street. The stalks overhang the
// pots, so centre each stand on the foot, not on the plant's widest span.
var orchidPots = [...]struct {
	name                        string
	height, yaw                 float32
	across, depth, rise, radius float32
	gain                        float32
}{
	{"pintada", .574, .12, -.735, -.354, .232, .166, 1.07},
	{"falena", .816, -.01, -.044, -.38, .297, .203, 1.27},
	{"cattleya", .604, -.13, .712, -.315, .20, .181, 1.14},
}

type orchidWindow struct {
	plants             [len(orchidPots)]cargoPiece
	stand, trim, liner gfx.MeshID
}

func (w *orchidWindow) prepare(upload func(*assets.Mesh, *cargoPiece) error) error {
	for i, spec := range orchidPots {
		m, err := cargoMesh(spec.name)
		if err != nil {
			return fmt.Errorf("orchid %s: %w", spec.name, err)
		}
		p := &w.plants[i]
		*p = shipment{name: spec.name, yaw: spec.yaw, size: spec.height, tint: white}.fit(m.Bounds)
		// Sample the first 12 mm, below the swelling of the vase.
		low, high := vec{1, 1, 1}, vec{-1, -1, -1}
		for k := range int(m.VertexCount) {
			v := p.transform.Mul4x1(vec(m.Position(k)).Vec4(1)).Vec3()
			if v[1] > .012 {
				continue
			}
			for j := range 3 {
				low[j] = min(low[j], v[j])
				high[j] = max(high[j], v[j])
			}
		}
		foot := low.Add(high).Mul(.5)
		p.transform = mgl32.Translate3D(-foot[0], 0, -foot[2]).Mul4(p.transform)
		if err := upload(m, p); err != nil {
			return err
		}
	}
	return nil
}

func orchidStand() *gfx.MeshData {
	return turned("walnut orchid stand", 40, ring{.94, 0}, ring{.99, .045}, ring{.99, .103},
		ring{.91, .151}, ring{.91, .822}, ring{.97, .855}, ring{1, .9}, ring{1, .966}, ring{.956, 1}, ring{.001, 1})
}

// The arches, uprights and turned brass rings share one draw. Coordinates
// are relative to the front of the florist, at the height of the shelf.
func orchidTrim() *gfx.MeshData {
	m := &gfx.MeshData{Label: "florist brasswork", Format: gfx.MeshPosNormalUVTangent}
	for i, spec := range orchidPots {
		mid, rise, width := float32(i-1)*.753, float32(.714), float32(.333)
		if i == 1 {
			rise, width = .918, .386
		}
		const back = -.647
		appendTube(m, 28, .006, func(t float32) (vec, vec, vec) {
			s, c := math.Sincos(float64(t) * math.Pi)
			return vec{mid + width*float32(c), rise + width*float32(s), back}, vec{-float32(s), float32(c), 0}, vec{0, 0, 1}
		})
		for _, side := range []float32{-1, 1} {
			appendTube(m, 1, .006, func(t float32) (vec, vec, vec) {
				return vec{mid + side*width, rise * t, back}, vec{0, 1, 0}, vec{0, 0, 1}
			})
		}
		appendTube(m, 40, .0055, func(t float32) (vec, vec, vec) {
			a := plantDirection(2 * math.Pi * t)
			return vec{spec.across, .786 * spec.rise, spec.depth}.Add(a.Mul(.913 * spec.radius)), vec{-a[2], 0, a[0]}, vec{0, 1, 0}
		})
	}
	return m
}

func (s *harbor) showOrchids(at facade, face mgl32.Mat4) {
	w := &s.orchids
	// A dark fabric liner keeps the busy interior behind the flowers
	// out of view. Leave the glazed transom above the liner open.
	lining := vec{.016, .071, .061}
	s.add(w.liner, s.canvas, lining, at(-.664, displayShelf+.716, .64), white, face)
	s.box(s.wood, timber, at(-.391, displayShelf+1.417, .64), vec{.276, .02, 1.239})
	for _, side := range []float32{-1, 1} {
		s.box(s.wood, timber, at(-.39, displayShelf+.716, .64+side*1.226), vec{.264, .716, .015})
	}
	s.add(w.trim, s.brass, cream, at(0, displayShelf, .64), white, face)
	for i, spec := range orchidPots {
		base := at(spec.depth, displayShelf, .64-spec.across)
		s.add(w.stand, s.brightwork, timber, base, vec{spec.radius, spec.rise, spec.radius}, face)
		s.putStock(&w.plants[i], base.Add(vec{0, spec.rise, 0}), white.Mul(spec.gain), face)
	}
	s.lights = append(s.lights, gfx.Light{Type: gfx.LightRect, Position: at(-.052, 2.119, .64), Direction: vec{-1, -1.43, 0}.Normalize(),
		Width: 2.09, Height: .29, Color: vec{1, .94, .843}, Range: 2.04, Intensity: 4.08})
}

// The display is deeper than a picture frame. Keep the linen weave at
// the same physical scale across both axes, even in the close-up.
func orchidLiner() *gfx.MeshData {
	m := &gfx.MeshData{Label: "orchid linen", Format: gfx.MeshPosNormalUVTangent}
	roundedBlock(m, vec{}, vec{1.248, .716, .01}, .004)
	for i := 0; i < len(m.Vertices); i += m.Format.Floats() {
		m.Vertices[i+6] *= 7
		m.Vertices[i+7] *= 4
	}
	return m
}
