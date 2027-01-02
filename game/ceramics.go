package game

import (
	"fmt"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

type ceramics struct {
	jug, platter, rooster cargoPiece
	casework, brass       gfx.MeshID
	backing               gfx.MaterialID
	lamp                  int // one-based light index, independent of the street lamps
}

func (c *ceramics) prepare(upload func(*assets.Mesh, *cargoPiece) error) error {
	for _, piece := range []struct {
		dst  *cargoPiece
		name string
		size float32
	}{{&c.jug, "bilha", .518}, {&c.platter, "travessa", .711}, {&c.rooster, "galo", .626}} {
		m, err := cargoMesh(piece.name)
		if err != nil {
			return fmt.Errorf("ceramics %s: %w", piece.name, err)
		}
		*piece.dst = shipment{name: piece.name, size: piece.size, tint: white}.fit(m.Bounds)
		if err = upload(m, piece.dst); err != nil {
			return fmt.Errorf("ceramics %s: %w", piece.name, err)
		}
	}
	return nil
}

const (
	jugStand     = .241
	dishStand    = .234
	roosterStand = .157
)

var ceramicBases = [...]struct{ x, h, r float32 }{{-.8, jugStand, .268}, {.746, roosterStand, .247}}

// Two static meshes hold the joinery, mouldings, drawer pulls and easel.
// Local X runs to the customer's right and Z faces the pavement.
func cabinet(metal bool) *gfx.MeshData {
	m := detailMesh{&gfx.MeshData{Label: "potter's cabinet", Format: gfx.MeshPosNormalUVTangentUV1Color}}
	gold := vec{1, .796, .508}
	if metal {
		for _, k := range []float32{-1, 1} {
			// Cushion the bottom of the platter between the two turned stops.
			u := k * .105
			m.rod(gold, .009, vec{u, .18, .108}, vec{u, dishStand, .036}, vec{u, dishStand + .042, .036})
			m.rod(gold, .01, vec{u, dishStand, .036}, vec{u, dishStand, -.036}, vec{u, .551, -.036})
			m.rod(gold, .008, vec{u, .421, -.036}, vec{u, .18, -.151})
			m.dome(gold, vec{u, dishStand + .044, .036}, vec{.013, .013, .013})
			m.rod(gold, .007, vec{.058 * k, .084, .152}, vec{.058 * k, .084, .187}, vec{0, .084, .187})
			m.block(gold, vec{k * 1.101, .593, -.224}, vec{.005, .593, .006}, .002)
		}
		for _, p := range ceramicBases {
			for _, y := range []float32{.036, p.h - .036} {
				m.block(gold, vec{p.x, y, .186}, vec{p.r - .022, .0025, .003}, .0015)
			}
			m.hoop(gold, vec{p.x, p.h * .5, .188}, .029, .003, 24, 6)
			m.dome(gold, vec{p.x, p.h * .5, .186}, vec{.016, .016, .008})
		}
		m.block(gold, vec{0, .159, .137}, vec{.34, .004, .004}, .002)
		return m.MeshData
	}
	for _, p := range ceramicBases {
		m.block(timber, vec{p.x, p.h * .5, 0}, vec{p.r - .019, p.h*.5 - .016, .184}, .015)
		m.block(white, vec{p.x, p.h - .012, 0}, vec{p.r, .012, .211}, .008)
		m.block(cream, vec{p.x, .012, 0}, vec{p.r, .012, .197}, .006)
		m.block(brass, vec{p.x, p.h - .034, 0}, vec{p.r - .008, .005, .192}, .003)
	}
	m.block(timber, vec{0, .084, -.04}, vec{.344, .082, .171}, .011)
	m.block(white, vec{0, .084, .134}, vec{.322, .059, .011}, .006)
	m.block(white, vec{0, .168, -.043}, vec{.353, .012, .189}, .006)
	for _, k := range []float32{-1, 1} {
		m.block(white, vec{k * 1.141, .788, -.245}, vec{.032, .788, .024}, .009)
		m.block(timber, vec{0, 1.184 + .146*k, -.25}, vec{1.135, .009, .018}, .004)
	}
	return m.MeshData
}

func (s *harbor) ceramicWindow(at facade, face mgl32.Mat4, side int) {
	c := &s.ceramics
	origin := at(-.39, displayShelf, .64)
	place := func(piece cargoPiece, x, y, z, scale, yaw float32, tint vec) {
		local := mgl32.Translate3D(x, y, z).Mul4(mgl32.HomogRotate3DY(yaw)).Mul4(mgl32.Scale3D(scale, scale, scale))
		s.add(piece.mesh, piece.material, tint, origin, white, face.Mul4(local).Mul4(piece.transform))
	}
	depth := float32(-.045)
	if side == 0 {
		c.lamp = len(s.lights) + 1
		s.add(s.panel, c.backing, white, at(-.665, 1.63, .64), vec{1.24, .87, 1}, face)
		s.add(c.casework, s.wood, white, origin, white, face)
		s.add(c.brass, s.bronze, white.Mul(1.3), origin, white, face)
		place(c.jug, -.763, jugStand, 0, 1, .107, white)
		place(c.platter, 0, dishStand, 0, 1, 0, white)
		place(c.rooster, .781, roosterStand, 0, 1, -.173, white.Mul(1.18))
	} else {
		// A lived-in window at the other end of the street. Retain the
		// lace curtains, the three panes and the view into the sitting room.
		depth = -.18
		place(c.jug, -.35, 0, 0, .81, .196, white)
		place(s.books.atlases, .026, 0, -.045, .822, -.113, white)
		place(s.posy, .353, 0, .042, 1.33, -.35, white)
	}
	sign := float32(2*side - 1)
	s.lights = append(s.lights, gfx.Light{Type: gfx.LightRect, Position: at(depth, 1.875, .64), Direction: vec{sign, -1.5, 0}.Normalize(), Width: 1.95, Height: .243, Color: vec{1, .93, .827}, Intensity: 3.97, Range: 1.97})
}
