package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/core/contracts/gfx"
)

const (
	stairHalf = float32(3.12)
	nosing    = float32(.036)
	treadTop  = float32(.005)
	railX     = float32(3.04)
)

// Cut each course from different parts of the quarry scan. Keep the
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
			col := vec{.683, .633, .555}.Mul(.79 + .16*rng.Float32() + .12*wear)
			uv := mgl32.Vec2{rng.Float32(), rng.Float32()}
			tintedBlock(m, vec{centre, y - .03, z + depth/2}, vec{(end-x)*.5 - .003, .03, depth/2 - .001}, .008+.004*rng.Float32(), col, uv)
			x = end
		}
	}
	for i := range steps {
		lay(stairHalf, tread+nosing, float32(i)*tread-nosing, float32(i+1)*rise+treadTop, i%2 == 1)
	}
	for j := range 6 {
		lay(4.48, .54, landingZ-stairZ+.54*float32(j), terraceY+treadTop, j%2 == 0)
	}
	return m
}

func stairRisers() *gfx.MeshData {
	m := &gfx.MeshData{Label: "glazed stair risers", Format: gfx.MeshPosNormalUVTangent}
	for i := range steps {
		// Recess the tiled face under the limestone. The back of each
		// course supports the nose of the next one.
		y := float32(i+1)*rise - .007
		roundedBlock(m, vec{0, y/2 - .01, (float32(i) + .5) * tread}, vec{stairHalf, y/2 + .01, tread * .5}, .004)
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
	s.add(s.flight, s.limestone, white, start, white, id)
	s.add(s.risers, s.tile, vec{.616, .653, .708}, start, white, id)
	for _, x := range []float32{-railX, railX} {
		s.add(s.handrail, s.bronze, iron, start.Add(vec{x, 0, 0}), white, id)
	}
}
