package game

import (
	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/graphics/render"
)

// The Meshy exports have their carved face towards local +Z. Register
// the back against the plaster and the bottom at the sill, threshold or
// bottom of the corbels. The return walls on opposite shops use one mesh.
type architecturalArt struct {
	balcony, shuttered, door cargoPiece
	pilaster, railing, clock cargoPiece
}

func fittedJoinery(name string, bounds assets.AABB) cargoPiece {
	lo, hi := vec(bounds.Min), vec(bounds.Max)
	center, span := lo.Add(hi).Mul(.5), hi.Sub(lo)
	var outer vec
	p := cargoPiece{shipment: shipment{name: name, tint: white}}
	switch name {
	case "pilastra":
		outer = vec{.356, 2.473, .24}
		p.tint = white.Mul(1.21)
	case "gradil":
		outer = vec{2.176, .797, .065}
		p.tint = white.Mul(1.16)
	case "relogio":
		outer = vec{2 * clockRadius, 2 * clockRadius, clockDepth}
	case "balcao":
		outer = vec{1.561, 1.255, .738}
	case "gelosia":
		outer = vec{1.116, 2.03, .233}
	case "jacaranda":
		p.tint = white.Mul(1.085)
		outer = vec{1.314, 2.455, .338}
	}
	p.transform = mgl32.Scale3D(outer[0]/span[0], outer[1]/span[1], outer[2]/span[2]).
		Mul4(mgl32.Translate3D(-center[0], -lo[1], -lo[2]))
	return p
}

func (s *harbor) loadArchitecture(r *render.Renderer) error {
	a := &s.town.art
	for _, item := range []struct {
		name string
		dst  *cargoPiece
	}{
		{"pilastra", &a.pilaster}, {"gradil", &a.railing}, {"relogio", &a.clock},
		{"balcao", &a.balcony}, {"gelosia", &a.shuttered}, {"jacaranda", &a.door},
	} {
		m, err := cargoMesh(item.name)
		if err != nil {
			return err
		}
		*item.dst = fittedJoinery(item.name, m.Bounds)
		if err := s.uploadCargo(r, m, item.dst); err != nil {
			return err
		}
	}
	return nil
}

func (s *harbor) joinery(e elevation, p cargoPiece, y, z float32) {
	s.add(p.mesh, p.material, p.tint, e.at(0, y, z), white, e.face.Mul4(p.transform))
}
