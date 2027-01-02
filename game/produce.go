package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

const shelfTop = 1.076

// All the joinery shares one draw. Local X runs along the front of the
// stall, +Z faces the pavement. Leave the old shelf clear below the lip.
func produceRack() *gfx.MeshData {
	m := detailMesh{&gfx.MeshData{Label: "fruit stand joinery", Format: gfx.MeshPosNormalUVTangentUV1Color}}
	oak := vec{1, .84, .65}
	for _, x := range []float32{-.923, -.315, .315, .923} {
		m.block(oak, vec{x, .89, .272}, vec{.018, .18, .03}, .003)
		m.block(cream, vec{x, 1.091, .232}, vec{.013, .03, .143}, .003)
	}
	for i := range 3 {
		m.block(oak, vec{0, shelfTop - .019, .135 + .098*float32(i)}, vec{.94, .016, .048}, .003)
		x := float32(i-1) * .63
		m.block(oak, vec{x, .759, .845}, vec{.187, .064, .016}, .006)
	}
	m.block(oak, vec{0, shelfTop - .035, .388}, vec{.941, .031, .01}, .003)
	m.block(oak, vec{0, shelfTop + .013, .076}, vec{.941, .04, .012}, .003)
	return m.MeshData
}

// Three 496 x 146 enamel panels in one square atlas. Keep the gutters
// outside the UVs to avoid mixing their lettering on lower mips.
func produceCards() *gfx.MeshData {
	m := &gfx.MeshData{Label: "fruit cards", Format: gfx.MeshPosNormalUVTangent}
	for i := range 3 {
		x := float32(i-1) * .63
		for _, corner := range [][2]float32{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			u, v := corner[0], corner[1]
			m.Vertices = append(m.Vertices, x+u*.176, .759+v*.052, .862, 0, 0, 1, (256+248*u)/512, (float32(86+i*170)-73*v)/512, 1, 0, 0, -1)
		}
		k := uint32(i * 4)
		m.Indices = append(m.Indices, k, k+1, k+2, k, k+2, k+3)
	}
	return m
}

func (s *harbor) produceShelf(at facade) {
	front := mgl32.HomogRotate3DY(-math.Pi / 2)
	origin := at(0, 0, .55)
	s.add(s.rack, s.wood, white.Mul(1.45), origin, white, front)
	s.add(s.runner, s.canvas, white, origin, white, front)
	s.add(s.cards, s.cardInk, white, origin, white, front)
	stock := &s.stock
	place := func(p *cargoPiece, along, depth, yaw, size float32, c vec) {
		lift := float32(0)
		if p == &stock.grapes {
			lift = stock.grapeLift * size
		}
		rot := front.Mul4(mgl32.HomogRotate3DY(yaw)).Mul4(mgl32.Scale3D(size, size, size))
		s.putStock(p, at(depth, shelfTop+lift, .55+along), c, rot)
	}
	place(&stock.pineapple, -.191, .253, .23, .843, white.Mul(1.31))
	place(&stock.pineapple, .001, .201, -.11, 1.074, white.Mul(1.42))
	place(&stock.pineapple, .196, .265, 1.04, .904, white.Mul(1.27))
	place(&stock.bananas, .492, .245, .27, .94, vec{1.24, 1.05, .89})
	place(&stock.bananas, .771, .215, 2.97, .855, vec{1.19, 1.24, 1.0})
	place(&stock.grapes, -.803, .247, -.448, 1.105, vec{1.81, 1.56, 2.18})
	place(&stock.grapes, -.612, .219, 2.55, 1.088, vec{2.62, 1.22, 1.36})
	place(&stock.grapes, -.425, .238, -.326, .99, vec{1.42, 1.42, 1.91})
}

// Keep the linen flat at the fruit contacts. The hem curves over the
// front rail in a quarter circle and hangs in shallow folds below it.
func produceRunner() *gfx.MeshData {
	m := &gfx.MeshData{Label: "striped fruit shelf linen", Format: gfx.MeshPosNormalUVTangentUV1Color}
	for i := range 3 {
		x := float32(i-1) * .63
		coloredPatch(m, 30, 12, func(u, v float32) (vec, vec) {
			d, y := float32(0), float32(shelfTop)
			if v < .25 {
				fold := float32(math.Sin(float64(u*23+float32(i))) + .35*math.Sin(float64(u*41)))
				d = .42 + .005*(1-v*4)*fold
				y = shelfTop - .019 - (.25-v)*(.227+fold*.024)
			} else if v < .5 {
				a := float64(v-.25) * math.Pi * 2
				d = .401 + .019*float32(math.Cos(a))
				y = shelfTop - .019 + .019*float32(math.Sin(a))
			} else {
				d = .401 - (v-.5)*.625
			}
			c := vec{.84, .72, .51}
			if u < .105 || u > .895 || v < .059 {
				c = vec{.028, .231, .236}
			}
			if (u > .029 && u < .04) || (u > .96 && u < .971) {
				c = cream
			}
			return vec{x + .573*(u-.5), y, d}, c
		})
	}
	return m
}
