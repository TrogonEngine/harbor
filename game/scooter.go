package game

import (
	"fmt"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
)

const (
	scooterX      = 3.39
	scooterZ      = -8.43
	scooterYaw    = -1.461
	scooterLength = 1.80
	scooterFloor  = .099 // Sink the front tyre by 4 mm to seat the rear one.
	seatAxis      = .051
)

type parkedScooter struct {
	body, helmet, valise cargoPiece
	shelter              rainCover
}

// The front wheel is at local -X. The saddle's centreline is offset
// from the bounding box because the mirrors are not symmetric.
func (s *harbor) loadScooter(r *render.Renderer) error {
	return s.prepareScooter(func(mesh *assets.Mesh, p *cargoPiece) error {
		return s.uploadCargo(r, mesh, p)
	})
}

func (s *harbor) prepareScooter(upload func(*assets.Mesh, *cargoPiece) error) error {
	var bike parkedScooter
	parked := mgl32.Translate3D(scooterX, scooterFloor, scooterZ).Mul4(mgl32.HomogRotate3DY(scooterYaw))
	for _, item := range []struct {
		name      string
		size      float32
		pos       vec
		yaw, tilt float32
		piece     *cargoPiece
	}{
		{"scooter", scooterLength, vec{}, 0, 0, &bike.body},
		{"helmet", .302, vec{.133, .855, seatAxis}, -.52, 0, &bike.helmet},
		{"valise", .38, vec{.493, .856, seatAxis + .017}, 0, -.04, &bike.valise},
	} {
		mesh, err := cargoMesh(item.name)
		if err != nil {
			return fmt.Errorf("scooter: %w", err)
		}
		p := item.piece
		*p = shipment{name: item.name, size: item.size, tint: white}.fit(mesh.Bounds)
		if p == &bike.body {
			p.x, p.z, p.yaw = scooterX, scooterZ, scooterYaw
			p.sin, p.cos = parked[8], parked[0]
			if !s.vehicleFits(p) {
				return nil
			}
		}
		pos := item.pos
		local := mgl32.Translate3D(pos[0], pos[1], pos[2]).Mul4(mgl32.HomogRotate3DZ(item.tilt)).Mul4(mgl32.HomogRotate3DY(item.yaw)).Mul4(p.transform)
		bike.shelter.cover(mesh, local, scooterFloor)
		p.transform = parked.Mul4(local)
		if err := upload(mesh, p); err != nil {
			return err
		}
	}
	s.scooter = bike
	return nil
}

func (s *harbor) vehicleFits(p *cargoPiece) bool {
	// Leave enough room for the player between a relocated palm and the vehicle.
	const gap = bedRadius + 2*walkRadius
	for i := range 2 * len(palmRows) {
		base := s.palmBase(i)
		if p.distance(p.local(base[0], base[2])).LenSqr() < gap*gap {
			return false
		}
	}
	return true
}

func (s *harbor) parkScooter() {
	b := &s.scooter
	if b.body.mesh == 0 {
		return
	}
	for _, p := range []*cargoPiece{&b.body, &b.helmet, &b.valise} {
		s.objects = append(s.objects, gfx.Instance{Mesh: p.mesh, Material: p.material, Color: p.tint.Vec4(1), Transform: p.transform})
	}
}

func (b *parkedScooter) rain(x, z float32) float32 {
	if b.body.mesh == 0 || mgl32.Abs(z-scooterZ) > 1 || mgl32.Abs(x-scooterX) > .6 {
		return 0
	}
	pt := b.body.local(x, z)
	return b.shelter.height(pt[0], pt[1])
}
