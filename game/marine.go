package game

import (
	"fmt"
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// Store the shared quay pieces in shelf coordinates, independent of the
// crate stacks and their visibility at the landing.
type marineDisplay struct {
	helmet, buoy, block, snapper cargoPiece
	scale, crabs                 cargoPiece
	trayRise, crabRise           float32
}

func (d *marineDisplay) prepare(upload func(*assets.Mesh, *cargoPiece) error) error {
	for _, item := range [...]struct {
		piece  *cargoPiece
		name   string
		length float32
	}{
		{&d.helmet, "escafandro", .564},
		{&d.buoy, "flutuador", .518},
		{&d.block, "moitao", .532},
		{&d.snapper, "pargo", .707},
	} {
		mesh, err := cargoMesh(item.name)
		if err != nil {
			return fmt.Errorf("marine display %s: %w", item.name, err)
		}
		*item.piece = shipment{name: item.name, size: item.length, tint: white}.fit(mesh.Bounds)
		if item.piece == &d.snapper {
			d.trayRise = tiltTray(&d.snapper, mesh, snapperPitch)
		}
		if err = upload(mesh, item.piece); err != nil {
			return fmt.Errorf("marine display %s: %w", item.name, err)
		}
	}
	return nil
}

const (
	snapperPitch = .346
	crabPitch    = .22
)

// The wooden lips are rounded. Ground the rotated mesh on its lowest
// actual vertex rather than a corner of its axis-aligned bounds.
func tiltTray(p *cargoPiece, mesh *assets.Mesh, pitch float32) float32 {
	p.transform = mgl32.HomogRotate3DX(pitch).Mul4(p.transform)
	bottom := float32(math.MaxFloat32)
	for i := 0; i < int(mesh.VertexCount); i++ {
		bottom = min(bottom, p.transform.Mul4x1(vec(mesh.Position(i)).Vec4(1))[1])
	}
	return -bottom
}

func (d *marineDisplay) share(p cargoPiece, mesh *assets.Mesh) {
	// Fit as plain stock so the quay's base height and yaw do not carry over.
	dest, size := &d.crabs, float32(.636)
	if p.name == "scale" {
		dest, size = &d.scale, .448
	}
	*dest = shipment{size: size, tint: white}.fit(mesh.Bounds)
	dest.name, dest.mesh, dest.material = p.name, p.mesh, p.material
	if dest == &d.crabs {
		d.crabRise = tiltTray(dest, mesh, crabPitch)
	}
}

// Both shop windows have the same 54.2 cm deep walnut counter.
// Positive u goes to the right as seen from the street.
func (s *harbor) marineWindow(at facade, face mgl32.Mat4, fish bool) {
	sign := float32(-1)
	if fish {
		sign = 1
	}
	pos := func(u, rise, depth float32) vec {
		return at(depth, displayShelf+rise, .64+sign*u)
	}
	place := func(p *cargoPiece, u, rise, yaw, gain float32) {
		s.putStock(p, pos(u, rise, -.4), white.Mul(gain), face.Mul4(mgl32.HomogRotate3DY(yaw)))
	}
	// Brass edging below a slightly overhanging top.
	plinth := func(u, w, h, d float32) {
		s.box(s.wood, timber, pos(u, (h-.034)*.5, -.4), vec{d - .014, (h - .034) * .5, w - .014})
		s.box(s.brass, cream, pos(u, h-.028, -.4), vec{d - .008, .006, w - .008})
		s.box(s.brightwork, white, pos(u, h-.011, -.4), vec{d, .011, w})
	}
	d := &s.marine
	light := gfx.Light{Type: gfx.LightRect, Position: at(-.047, 1.78, .64), Direction: vec{sign, -1.47, 0}.Normalize(), Width: 2.03, Height: .37, Range: 1.97, Intensity: 4.45, Color: vec{1, .873, .698}}
	if fish {
		light.Color = vec{.863, .954, 1}
		// A painted splashback separates the trays from the stock in
		// the projected room, especially when looking down at the ice.
		paint := vec{.375, .71, .692}
		s.box(s.patina, paint, pos(0, .347, -.673), vec{.009, .347, 1.247})
		for _, side := range []float32{-1, 1} {
			s.box(s.patina, paint, pos(1.234*side, .347, -.392), vec{.272, .347, .013})
			s.box(s.brightwork, timber, pos(1.219*side, .707, -.36), vec{.24, .017, .027})
		}
		s.box(s.brightwork, timber, pos(0, .707, -.64), vec{.042, .017, 1.227})
		s.box(s.brass, cream, pos(0, .687, -.624), vec{.011, .004, 1.212})
		plinth(-.02, .255, .143, .239)
		place(&d.scale, -.02, .143, -.036, 1.33)
		// The front edge touches the counter. Support the rear with a
		// crosspiece whose upper front corner meets the tilted bottom.
		tray := func(p *cargoPiece, u, depth, rise, pitch, gain float32) {
			const back = .145
			h := rise + back*float32(math.Tan(float64(pitch)))
			s.box(s.wood, timber, pos(u, h*.5, depth-back-.014), vec{.014, h * .5, p.half[0] * .85})
			s.putStock(p, pos(u, rise, depth), white.Mul(gain), face)
		}
		tray(&d.crabs, -.774, -.417, d.crabRise, crabPitch, 1.44)
		tray(&d.snapper, .725, -.4, d.trayRise, snapperPitch, 1.24)
	} else {
		plinth(0, .296, .106, .252)
		place(&d.helmet, 0, .106, .127, 1.44)
		place(&d.buoy, -.75, 0, .054, 1.59)
		plinth(.758, .18, .083, .16)
		place(&d.block, .758, .083, .831, 1.73)
	}
	s.lights = append(s.lights, light)
}
