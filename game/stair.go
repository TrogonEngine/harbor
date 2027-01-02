package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

const (
	stairHalf      = float32(3.12)
	nosing         = float32(.036)
	treadTop       = float32(.005)
	stoneThickness = float32(.057)
	railX          = float32(3.04)
)

// Cut each course from different parts of the worn surface. Keep the
// front edges on the rain contact plane and the joints out of line.
func stairStone() *gfx.MeshData {
	m := &gfx.MeshData{Label: "limestone flight and landing", Format: gfx.MeshPosNormalUVTangentUV1Color}
	rng := rand.New(rand.NewPCG(758, 3434))
	lay := func(half, depth, z, y float32, odd bool) {
		for x := -half; x < half; {
			w := .79 + .23*rng.Float32()
			if x == -half && odd {
				w *= .49
			}
			end := x + w
			if end > half-.38 {
				end = half
			}
			// Sand and salt collect at the edges, the middle is polished
			// lighter by foot traffic. Match the top of the stone to y.
			centre := (x + end) * .5
			wear := 1 - ease(mgl32.Abs(centre)/stairHalf)
			col := vec{.83, .82, .778}.Mul(.87 + .10*rng.Float32() + .1*wear)
			uv := mgl32.Vec2{rng.Float32(), rng.Float32()}
			tintedBlock(m, vec{centre, y - stoneThickness/2, z + depth/2}, vec{(end-x)*.5 - .0018, stoneThickness / 2, depth/2 - .001}, .005+.002*rng.Float32(), col, uv)
			x = end
		}
	}
	for i := range steps {
		z, y := float32(i)*tread, float32(i+1)*rise+treadTop
		lay(stairHalf, tread+nosing, z-nosing, y, i%2 == 1)
		// A recessed mortar bed supports the nosing. Blue enamel should
		// never show through the narrow joints between the top stones.
		tintedBlock(m, vec{0, y - rise/2 - .007, z + tread/2}, vec{stairHalf - .001, rise/2 - .003, tread/2 - .004}, .002, white.Mul(.29), mgl32.Vec2{})
	}
	for j := range 6 {
		lay(4.48, .54, landingZ-stairZ+.54*float32(j), terraceY+treadTop, j%2 == 0)
	}
	return m
}

// Hand-forged side rails follow the pitch of the steps. The return bends
// lead the handrail back to the end uprights without an exposed tube end.
func stairRail() *gfx.MeshData {
	m := &gfx.MeshData{Label: "wrought iron handrail", Format: gfx.MeshPosNormalUVTangent}
	axis := vec{1, 0, 0}
	line := func(a, b vec, r float32) {
		t := b.Sub(a).Normalize()
		appendTube(m, 1, r, func(u float32) (vec, vec, vec) { return blend(a, b, u), t, axis })
	}
	const spacing = tread / 2
	at := func(j int, lift float32) vec {
		return vec{0, rise + float32(j)*rise/2 + lift, .5*tread + float32(j)*spacing}
	}
	const end = (steps - 1) * 2
	for j := 0; j <= end; j++ {
		if j%4 == 0 {
			line(at(j, -.058), at(j, .915), .025)
			for _, y := range []float32{.096, .712, .86} {
				line(at(j, y-.022), at(j, y+.022), .039)
			}
			line(at(j, -.056), at(j, .064), .054)
			if j%8 == 0 {
				// Four vertical ribs protect the opal glass between the collars.
				for _, x := range []float32{-.034, .034} {
					for _, z := range []float32{-.034, .034} {
						p := at(j, sleeveHeight).Add(vec{x, 0, z})
						line(p.Sub(vec{0, .113, 0}), p.Add(vec{0, .113, 0}), .0035)
					}
				}
				for _, d := range []float32{-.119, .119} {
					line(at(j, sleeveHeight+d-.014), at(j, sleeveHeight+d+.014), .052)
				}
			}
		} else {
			line(at(j, .13), at(j, .75), .012)
			line(at(j, .406), at(j, .46), .023)
		}
	}
	for _, level := range []float32{.136, .748, .916} {
		r := float32(.016)
		if level > .8 {
			r = .033
		}
		line(at(0, level), at(end, level), r)
	}
	dir := vec{0, rise, tread}.Normalize()
	for _, sign := range []float32{-1, 1} {
		j := 0
		if sign > 0 {
			j = end
		}
		appendTube(m, 16, .033, func(u float32) (vec, vec, vec) {
			s, c := math.Sincos(math.Pi * float64(u))
			p := at(j, .916).Add(dir.Mul(sign * .14 * float32(s))).Add(vec{0, .14 * (float32(c) - 1), 0})
			t := dir.Mul(sign * float32(c)).Sub(vec{0, float32(s), 0}).Normalize()
			return p, t, axis
		})
	}
	return m
}

func (s *harbor) stairway() {
	start := vec{0, 0, stairZ}
	id := mgl32.Ident4()
	s.add(s.flight, s.dressed, white, start, white, id)
	s.add(s.risers, s.border, white, start, white, id)
	for _, x := range []float32{-railX, railX} {
		s.add(s.handrail, s.bronze, iron, start.Add(vec{x, 0, 0}), white, id)
	}
}
