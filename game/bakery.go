package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
)

type marketStock struct {
	baguette, loaves, pastries, pear, apple cargoPiece
	pineapple, bananas, grapes              cargoPiece
	grapeLift                               float32
}

func (stock *marketStock) load(upload func(*assets.Mesh, *cargoPiece) error) error {
	for _, item := range []struct {
		dst  *cargoPiece
		name string
		size float32
	}{
		{&stock.baguette, "pao", .56},
		{&stock.loaves, "broa", .65},
		{&stock.pastries, "folhados", .514},
		{&stock.pear, "pera", 0},
		{&stock.apple, "maca", 0},
		{&stock.pineapple, "abacaxi", .385},
		{&stock.bananas, "bananas", .286},
		{&stock.grapes, "uvas", .216},
	} {
		m, err := cargoMesh(item.name)
		if err != nil {
			return err
		}
		p := item.dst
		if item.size == 0 {
			*p = fitFruit(item.name, m.Bounds)
		} else {
			*p = shipment{name: item.name, size: item.size, tint: white}.fit(m.Bounds)
		}
		if p == &stock.grapes {
			// The bunch was exported standing on its tip. Lay it back and
			// ground it on the bottom berries before adding yaw and scale.
			p.transform = mgl32.Translate3D(0, -p.height/2, 0).Mul4(p.transform)
			stock.grapeLift = tiltTray(p, m, -1.25)
		}
		if p == &stock.baguette {
			// Place upright and pivot about the midpoint. The scored
			// face points toward the street on the bakery side.
			p.transform = mgl32.HomogRotate3DZ(math.Pi / 2).Mul4(mgl32.Translate3D(0, -p.height/2, 0)).Mul4(p.transform)
		}
		if err := upload(m, p); err != nil {
			return err
		}
	}
	return nil
}

func (s *harbor) putStock(p *cargoPiece, pos, tint vec, pose mgl32.Mat4) {
	s.add(p.mesh, p.material, tint, pos, white, pose.Mul4(p.transform))
}

func (s *harbor) baguette(pos vec, h float32, tint vec, rot mgl32.Mat4) {
	s.putStock(&s.stock.baguette, pos, tint, rot.Mul4(mgl32.Scale3D(1, h/.28, 1)))
}

func (s *harbor) bakery(at facade, face mgl32.Mat4) {
	s.putStock(&s.stock.loaves, at(-.398, .816, -.17), white.Mul(2.2), face)
	s.putStock(&s.stock.pastries, at(-.398, .816, 1.428), white.Mul(2.2), face)
	const u = .637
	s.add(s.basket, s.weave, timber, at(-.387, .926, u), vec{.222, .119, .341}, mgl32.Ident4())
	for _, y := range []float32{1.018, 1.039} {
		s.add(s.welt, s.weave, cream, at(-.387, y, u), vec{.222, .01, .341}, mgl32.Ident4())
	}
	rng := rand.New(rand.NewPCG(833, 110))
	for k := range 9 {
		row := float32(k / 5)
		o := float32(k%5) - 2 + row*.5
		h := .237 + .084*rng.Float32()
		p := at(-.443+row*.111, .864+h, u+o*.1)
		rot := mgl32.HomogRotate3DX(o * .092).Mul4(mgl32.HomogRotate3DZ(.18*row - .076)).Mul4(mgl32.HomogRotate3DY(.73 * (rng.Float32() - .5)))
		s.baguette(p, h, white.Mul(1.86+.48*rng.Float32()), rot)
	}
}
