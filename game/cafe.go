package game

import (
	"fmt"
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

const (
	tableTop = .759
	dogYaw   = math.Pi - .39
	posyYaw  = math.Pi/2 - .37
)

var dogOffset = vec{.13, 0, 1.207}

// The window, chairs, dog and table all belong to the same shop group.
// Fit in metres at the origin before placing each piece relative to the facade.
func (s *harbor) loadCafe(upload func(*assets.Mesh, *cargoPiece) error) error {
	for _, prop := range []struct {
		name string
		size float32
		dst  *cargoPiece
	}{
		{"marujo", .78, &s.marujo},
		{"bica", .162, &s.bica},
		{"nata", .103, &s.nata},
		{"cafeteira", .668, &s.espresso},
		{"moinho", .347, &s.grinder},
		{"bule", .325, &s.coffeePot},
		{"jarra", .266, &s.posy},
	} {
		mesh, err := cargoMesh(prop.name)
		if err != nil {
			return fmt.Errorf("cafe %s: %w", prop.name, err)
		}
		*prop.dst = shipment{name: prop.name, size: prop.size, tint: white}.fit(mesh.Bounds)
		if prop.dst == &s.posy {
			s.posyCover.cover(mesh, mgl32.HomogRotate3DY(posyYaw).Mul4(s.posy.transform), 0)
		}
		if err := upload(mesh, prop.dst); err != nil {
			return fmt.Errorf("cafe %s: %w", prop.name, err)
		}
	}
	return nil
}

func (s *harbor) cafeProp(p cargoPiece, base vec, yaw float32) {
	s.add(p.mesh, p.material, p.tint, base, white, mgl32.HomogRotate3DY(yaw).Mul4(p.transform))
}

// The imported coffee includes its spoon and saucer. The pastry uses
// the existing porcelain saucer, with its well 8 mm above the walnut.
func (s *harbor) breakfast(center vec, side float32) {
	top := center.Add(vec{0, tableTop, 0})
	s.cafeProp(s.bica, top.Add(vec{.099 * side, 0, .20 * side}), .42+(1-side)*math.Pi/2)
	plate := top.Add(vec{-.10 * side, 0, .194 * side})
	s.add(s.saucer, s.porcelain, white, plate, white, mgl32.Ident4())
	s.cafeProp(s.nata, plate.Add(vec{0, .008, 0}), side*1.23)
}

// Keep the foot and the shallow well of the café saucer, with two
// painted bands in the same draw as the glaze.
func dessertPlate() *gfx.MeshData {
	const segments = 56
	plate := turned("dessert plate", segments,
		ring{.001, .003}, ring{.036, .003}, ring{.038, 0}, ring{.042, 0},
		ring{.045, .004}, ring{.071, .008}, ring{.081, .014}, ring{.082, .017},
		ring{.081, .018}, ring{.079, .018}, ring{.078, .0175}, ring{.075, .016},
		ring{.074, .0155}, ring{.073, .015}, ring{.072, .0145}, ring{.055, .008}, ring{.001, .008})
	stride := plate.Format.Floats()
	data := plate.Vertices
	plate.Format = gfx.MeshPosNormalUVTangentUV1Color
	plate.Vertices = make([]float32, 0, len(data)/stride*plate.Format.Floats())
	for i := 0; i < len(data); i += stride {
		color := vec{.052, .292, .313}
		switch i / stride / (segments + 1) {
		case 8, 9, 12, 13:
			color = vec{.9, .82, .63}
		}
		plate.Vertices = append(plate.Vertices, data[i:i+stride]...)
		plate.Vertices = append(plate.Vertices, 0, 0, color[0], color[1], color[2], 1)
	}
	// At a distance retain the lip and foot, with 14 sides instead of 56.
	far := farLevel(plate)
	far.Error = .003
	rings := [...]uint32{0, 2, 4, 5, 7, 9, 10, 14, 15, 16}
	for i, row := range rings[1:] {
		for j := uint32(0); j < segments; j += 4 {
			a, b := rings[i]*(segments+1)+j, row*(segments+1)+j
			far.Indices = append(far.Indices, a, b, a+4, a+4, b, b+4)
		}
	}
	return plate
}

// Clip rain to the high points of the table settings and to the
// dog's head, back and outstretched paws. The clear aisle stays wet.
func (s *harbor) cafeRain(x, z float32) float32 {
	if s.marujo.mesh == 0 {
		return 0
	}
	base := s.cafeBase
	dx, dz := x-base[0], z-base[2]
	if dx < -.374 || dx > .6 || dz < -.374 || dz > 1.55 {
		return 0
	}
	if r2 := dx*dx + dz*dz; r2 <= .372*.372 {
		top := base[1] + tableTop
		if r2 < .12*.12 {
			return top + s.posyCover.height(dx, dz)
		}
		if dz < 0 {
			dx, dz = -dx, -dz
		}
		if (dx-.099)*(dx-.099)+(dz-.20)*(dz-.20) < .081*.081 {
			return top + s.bica.height
		}
		if (dx+.10)*(dx+.10)+(dz-.194)*(dz-.194) < .082*.082 {
			return top + .008 + s.nata.height
		}
		return top
	}
	if dz < .85 {
		return 0
	}
	dx -= dogOffset[0]
	dz -= dogOffset[2]
	if (dx-.15)*(dx-.15)+(dz-.06)*(dz-.06) < .138*.138 {
		return base[1] + s.marujo.height
	}
	if dx*dx+3*dz*dz < .35*.35 {
		return base[1] + .28
	}
	if (dx-.32)*(dx-.32)+(dz-.15)*(dz-.15) < .119*.119 {
		return base[1] + .09
	}
	return 0
}

// Keep the three taller pieces in the middle pane and the matching
// cups and tarts in the side panes. All use the same walnut counter.
func (s *harbor) coffeeWindow(at facade, face mgl32.Mat4) {
	const top = .816
	place := func(p *cargoPiece, u, depth, yaw, gain float32) {
		s.putStock(p, at(depth, top, u), white.Mul(gain), face.Mul4(mgl32.HomogRotate3DY(yaw)))
	}
	place(&s.espresso, .64, -.406, -.062, 1.79)
	place(&s.grinder, 1.085, -.381, .24, 1.68)
	place(&s.coffeePot, .178, -.408, -.21, 1.54)
	for _, side := range []float32{-1, 1} {
		u := .64 + .914*side
		place(&s.bica, u+.086*side, -.43, .9*side, 1.45)
		plate := at(-.29, top, u-.079*side)
		s.add(s.saucer, s.porcelain, white, plate, white, mgl32.Ident4())
		s.cafeProp(s.nata, plate.Add(vec{0, .008, 0}), side*.67)
	}
	// A long soft reflection picks out the copper and brass behind the glass.
	s.lights = append(s.lights, gfx.Light{Type: gfx.LightRect, Position: at(-.054, 1.72, .64), Direction: vec{-1, -1.4, 0}.Normalize(), Width: 1.76, Height: .31, Color: vec{1, .887, .722}, Intensity: 4.4, Range: 1.87})
}

// Slide past the glass in six seconds, then ease back. The table
// origin follows custom shop placements without moving the player.
func (s *harbor) coffeeCamera() (eye, forward vec) {
	t := float64(s.seconds) * math.Pi / 6
	a := float32(math.Cos(t))
	eye = s.cafeBase.Add(vec{.144 + .204*a*a, 1.15 + .225*(1-a*a), .43 + .512*a})
	target := s.cafeBase.Add(vec{-1.044, .996, .43 + .113*a})
	return eye, target.Sub(eye)
}
