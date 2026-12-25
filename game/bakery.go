package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/core/contracts/gfx"
)

// A scored loaf with its crust facing -X. Run the rings diagonally
// across the dough so the cuts have a continuous lip even in silhouette.
func scoredBread(long bool) *gfx.MeshData {
	m := &gfx.MeshData{Label: "scored roll", Format: gfx.MeshPosNormalUVTangentUV1Color}
	// Keep the vertex positions in metres. The diagonal slashes are
	// only millimetres deep, even along a half-metre baguette.
	half := vec{.059, .084, .066}
	rows, cuts := 24, 4
	if long {
		half = vec{.05, .28, .052}
		m.Label, rows, cuts = "baguette", 48, 8
	}
	coloredPatch(m, 20, rows, func(u, v float32) (vec, vec) {
		a := 2 * math.Pi * (float64(u) - .5)
		sn, cs := math.Sincos(a)
		side, front := float32(sn), float32(cs)
		lat := 3.112 * (float64(v) - .5)
		y := float32(math.Sin(lat))
		r := float32(math.Cos(lat))
		step := float64(v) * float64(cuts)
		// Each cut opens in the middle and fades out toward the sides.
		center := math.Round(step)
		mask := ease((front - .2) * 1.45)
		if center < 1 || center >= float64(cuts) {
			mask = 0
		}
		d := float32((step - center) * 6)
		open := (1 - ease(mgl32.Abs(d)*.84)) * mask
		lip := (1 - ease(mgl32.Abs(d-1))) * mask
		if long {
			r = float32(math.Pow(float64(r), .47))
			y += .147 * side * (1 - y*y)
		} else {
			y += .22 * side * (1 - y*y)
		}
		r *= 1 + .026*float32(math.Sin(3*a+2*lat)) + .042*lip - .154*open
		p := vec{-half[0] * r * front, half[1] * y, half[2] * r * side}
		brown := vec{.71, .48, .33}.Mul((1 - .39*lip) * (.85 + .12*front))
		crumb := vec{1, .98, .93}
		return p, brown.Mul(1 - open).Add(crumb.Mul(open))
	})
	return m
}

func (s *harbor) bakery(at facade) {
	rng := rand.New(rand.NewPCG(833, 110))
	for j, u := range []float32{-.17, .637, 1.428} {
		s.add(s.basket, s.weave, timber, at(-.387, .926, u), vec{.222, .119, .341}, mgl32.Ident4())
		for _, y := range []float32{1.018, 1.039} {
			s.add(s.welt, s.weave, cream, at(-.387, y, u), vec{.222, .01, .341}, mgl32.Ident4())
		}
		switch j {
		case 0:
			// Large country rounds, tilted against the back of the basket.
			for k := range 3 {
				p := at(-.359-.102*float32(k%2), 1.058+.051*float32(k%2), u+.161*float32(k-1))
				rot := mgl32.HomogRotate3DZ(-.48 + .13*float32(k)).Mul4(mgl32.HomogRotate3DX(1.44 + .13*float32(k)))
				s.add(s.loaf, s.crust, white.Mul(.79+.21*rng.Float32()), p, vec{1.42, 1.33, 1.92}, rot)
			}
		case 1:
			for k := range 9 {
				row := float32(k / 5)
				o := float32(k%5) - 2 + row*.5
				h := .237 + .084*rng.Float32()
				p := at(-.443+row*.111, .864+h, u+o*.1)
				rot := mgl32.HomogRotate3DX(o * .092).Mul4(mgl32.HomogRotate3DZ(.18*row - .076)).Mul4(mgl32.HomogRotate3DY(.73 * (rng.Float32() - .5)))
				s.add(s.baguette, s.crust, white.Mul(.81+.27*rng.Float32()), p, vec{1, h / .28, 1}, rot)
			}
		case 2:
			for layer := range 2 {
				for row := range 2 {
					for i := range 4 - layer {
						p := at(-.454+.131*float32(row), 1.009+.101*float32(layer), u+.122*(float32(i)-1.5+.5*float32(layer)))
						rot := mgl32.HomogRotate3DZ(-.69 - .57*rng.Float32()).Mul4(mgl32.HomogRotate3DX(.37 + .63*rng.Float32()))
						s.add(s.loaf, s.crust, white.Mul(.89+.25*rng.Float32()), p, white, rot)
					}
				}
			}
		}
	}
}
