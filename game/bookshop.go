package game

import (
	"fmt"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// Both bookshops share the same meshes and PBR maps.
type bookDisplay struct {
	ship, globe, atlases cargoPiece
}

func (b *bookDisplay) prepare(upload func(*assets.Mesh, *cargoPiece) error) error {
	for _, item := range [...]struct {
		dest   *cargoPiece
		name   string
		length float32
	}{
		{&b.ship, "caravela", 1.02},
		{&b.globe, "globo", .713},
		{&b.atlases, "atlas", .413},
	} {
		m, err := cargoMesh(item.name)
		if err != nil {
			return fmt.Errorf("bookshop %s: %w", item.name, err)
		}
		*item.dest = shipment{name: item.name, size: item.length, tint: white}.fit(m.Bounds)
		if err := upload(m, item.dest); err != nil {
			return fmt.Errorf("bookshop %s: %w", item.name, err)
		}
	}
	return nil
}

func (s *harbor) bookshop(at facade, face mgl32.Mat4, side int) {
	// Positive offsets go to the right as seen from the pavement,
	// so the two facades use opposite signs along the street.
	sign := float32(2*side - 1)
	place := func(p cargoPiece, u, rise, yaw, scale float32) {
		frame := face.Mul4(mgl32.HomogRotate3DY(yaw)).Mul4(mgl32.Scale3D(scale, scale, scale))
		s.add(p.mesh, p.material, p.tint, at(-.388, displayShelf+rise, .64+sign*u), white, frame.Mul4(p.transform))
	}
	// Small walnut map drawers with an overhanging top and brass pulls.
	drawer := func(offset, width, height float32) {
		u := .64 + sign*offset
		s.box(s.wood, timber, at(-.388, displayShelf+height*.5, u), vec{.184, height * .5, width - .012})
		s.box(s.wood, white, at(-.388, displayShelf+height-.011, u), vec{.204, .011, width})
		s.box(s.bronze, brass, at(-.193, displayShelf+height-.025, u), vec{.006, .004, width})
		for _, dir := range []float32{-1, 1} {
			z := u + dir*width*.485
			s.box(s.wood, white, at(-.194, displayShelf+height*.45, z), vec{.011, height * .316, width * .457})
			s.ball(s.brass, brass, at(-.169, displayShelf+height*.45, z), vec{.019, .014, .018})
		}
	}
	b := &s.books
	if side == 1 {
		drawer(-.893, .229, .196)
		place(b.atlases, -.893, .196, .075, 1)
		place(b.ship, 0, 0, -.052, 1)
		place(b.globe, .877, 0, -.281, .839)
	} else {
		drawer(0, .348, .133)
		place(b.globe, 0, .133, .174, 1)
		place(b.atlases, -.821, 0, .151, 1)
		drawer(.786, .258, .178)
		place(b.atlases, .786, .178, -.229, .916)
	}
	s.lights = append(s.lights, gfx.Light{Type: gfx.LightRect, Position: at(-.045, 1.809, .64), Direction: vec{sign, -1.6, 0}.Normalize(), Width: 1.97, Height: .28, Color: vec{1, .858, .678}, Intensity: 4.15, Range: 1.92})
}
