package game

import (
	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
)

// From the two shop corners to the two terrace palms. The brass junction
// hangs below all four anchors. Use the street's cable batch so the wires
// remain antialiased even in the long view from the quay.
func (s *harbor) squareLights(cables []render.Cable, corners [2]vec) []render.Cable {
	hub := vec{-.27, 4.04, 11.22}
	s.ball(s.brass, brass, hub, vec{.086, .046, .086})
	strand := func(end vec, count int, sag float32) {
		n := (count + 1) * 3
		line := make([]vec, n+1)
		for i := range line {
			t := float32(i) / float32(n)
			p := blend(hub, end, t)
			p[1] -= 4 * sag * t * (1 - t)
			line[i] = p
			if i == 0 || i == n || i%3 != 0 {
				continue
			}
			neck := p.Sub(vec{0, .098 + .021*float32(i/3%2), 0})
			cables = append(cables, render.Cable{Points: []vec{p, neck}, Radius: .008})
			s.add(s.socket, s.cageMetal, white, neck, white, mgl32.Ident4())
			s.add(s.festoon, s.lamp, vec{.53, .96, .81}, neck, white, mgl32.Ident4())
		}
		cables = append(cables, render.Cable{Points: line, Radius: .009})
	}
	for i, corner := range corners {
		s.ball(s.bronze, brass, corner, vec{.102, .082, .092})
		strand(corner, 9, .296)
		tree := squarePalms[i]
		band := vec{tree[0], 5.5, tree[2]}
		s.rod(band.Sub(vec{0, .033, 0}), band.Add(vec{0, .033, 0}), .129, s.bronze, timber)
		strand(band, 11, .341)
	}
	// A single broad source for the entire canopy. No per-bulb shadow maps.
	s.plazaLantern(hub.Sub(vec{0, .268, 0}), 1.22, 5.4)
	return cables
}

// The socket and the blown glass meet at the end of each drop. Revolve
// a pear profile with a narrow neck instead of scaling a sphere.
func garlandGlass() *gfx.MeshData {
	return turned("pear bulb", 12, ring{.002, -.115}, ring{.027, -.109}, ring{.043, -.093},
		ring{.049, -.071}, ring{.046, -.052}, ring{.027, -.024}, ring{.021, -.012}, ring{.021, .002})
}

func garlandSocket() *gfx.MeshData {
	return turned("brass socket", 12, ring{.019, -.002}, ring{.028, -.002}, ring{.028, .006},
		ring{.023, .008}, ring{.022, .034}, ring{.012, .04}, ring{.011, .052}, ring{.007, .052})
}

// The post passes through a sleeve of opaline glass between two collars.
// Even the rims stay inside the existing 54 mm handrail clearance.
func postGlass() *gfx.MeshData {
	return turned("stair post opal", 16, ring{.031, -.121}, ring{.042, -.11}, ring{.046, -.082}, ring{.046, .082}, ring{.042, .11}, ring{.031, .121})
}

const sleeveHeight = .433

func (s *harbor) stairLights() {
	for _, sign := range []float32{-1, 1} {
		for i := 0; i < steps; i += 4 {
			p := vec{sign * railX, rise*float32(i+1) + sleeveHeight, stairZ + (.5+float32(i))*tread}
			s.add(s.sleeve, s.opal, white, p, white, mgl32.Ident4())
			s.lights = append(s.lights, gfx.Light{Position: p, Color: filament, Intensity: .43, Radius: .084, Range: 1.87})
		}
	}
}
