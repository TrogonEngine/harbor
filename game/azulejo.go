package game

import (
	"math"
	"math/rand/v2"

	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render/scene/surfaces"
)

const (
	tilesAcross = 30
	tileWidth   = stairHalf * 2 / tilesAcross
	tileHeight  = rise - stoneThickness
	borderSize  = 512
)

// The narrow cobalt lines cross the joints. Floral bands mark the foot,
// middle and head of the flight. Keep a quiet field on the intervening rows.
func borderPattern(step, tile int) int {
	if step%4 == 0 {
		return tile % 2
	}
	if tile%3 == 1 {
		return 2
	}
	return 3
}

// Give the entire visible height of every riser its own UV rectangle.
// The atlas has four designs down and two brush variations across. Inset by
// half a texel so the stone above never picks up the bottom of another band.
func stairRisers() *gfx.MeshData {
	m := &gfx.MeshData{Label: "individual glazed risers", Format: gfx.MeshPosNormalUVTangentUV1Color}
	rng := rand.New(rand.NewPCG(784, 905))

	for step := range steps {
		z := float32(step) * tread
		top := float32(step+1)*rise + treadTop - stoneThickness
		height := tileHeight
		if step == 0 {
			// The street is five millimetres below the tread datum.
			height += treadTop
		}
		for tile := range tilesAcross {
			x := float32(tile)*tileWidth - stairHalf
			u, v := float32(rng.IntN(2))*.5, float32(borderPattern(step, tile))*.25
			c := .925 + .075*rng.Float32()
			appendBorderTile(m, x, top, z, tileWidth, height, u, v, c)
		}
	}
	return m
}

// Paint in units of half a tile's height. A thin wash sits inside darker
// outlines. The amber centres echo the carved door across the landing.
func cobalt(x, y float64, pattern int) (blue, ochre float64) {
	abs := math.Abs
	ink := func(distance, w float64) float64 { return min(1, max(0, (w+.009-abs(distance))/.018)) }
	u, v := abs(x), abs(y)
	blue = .94*ink(v-.826, .043) + .61*ink(v-.71, .013)
	if pattern == 3 {
		return
	}
	if pattern == 2 {
		blue += .86 * ink(u+v-.19, .028)
		ochre = ink(u+v, .09)
		return
	}
	r := math.Hypot(x, y)
	if pattern == 0 {
		// Eight lobes with an inner ring and fine radial brush marks.
		a := math.Atan2(y, x)
		petal := .49 + .118*math.Cos(8*a)
		blue += .91*ink(r-petal, .025) + .8*ink(r-.15, .023)
		if r < petal-.055 && r > .19 {
			blue += .55 + .17*math.Cos(8*a) + .10*math.Cos(24*a)
		}
		ochre = ink(r, .106)
	} else {
		blue += .9*ink(u+.84*v-.39, .037) + .66*ink(u+.84*v-.26, .017)
		ochre = ink(r, .102)
	}
	// Tapered laurel leaves split from the connecting stem.
	if u > .49 {
		blue += .91 * ink(v, .026)
		for i := range 3 {
			t := (u - .49 - float64(i)*.413) / .633
			if t <= 0 || t >= 1 {
				continue
			}
			arch := math.Sin(t * math.Pi)
			leaf := v - (.51-.056*float64(i))*t - .14*arch
			blue += ink(leaf, arch*.129)*(.56+.21*arch) + .2*ink(leaf, .01)
		}
	}
	return min(1, blue), ochre
}

// The pigment is under the glaze. Only the grout, minute waviness and
// pitting affect relief. This avoids embossing the painted outlines.
func ceramicBorder() (surfaces.Set, error) {
	const n = borderSize
	rng := rand.New(rand.NewPCG(1201, 942))
	pixels := make([]byte, n*n*4)
	height := make([]float32, n*n)
	for i := range height {
		col, row := i%n, i/n
		x := (float64(col%(n/2))+.5)*8/n - 2
		y := (float64(row%(n/4))+.5)*8/n - 1
		phase := float64(col/(n/2)) * 3.6
		grain := rng.Float64() - .5
		edge := min(2-math.Abs(x), 1-math.Abs(y))
		joint := ease(float32((edge + .006*grain - .012) / .031))
		wave := math.Sin(x*8+y*3+phase) * math.Cos(y*7-x*2)
		blue, gold := cobalt(x+.008*wave, y+.006*math.Sin(7*x+phase)+.006*grain, row/(n/4))
		pigment := blend(vec{230, 226, 209}, vec{22, 64, 131}, float32(blue*(.94+grain*.105+.044*wave)))
		pigment = blend(pigment, vec{192, 124, 46}, float32(gold))
		colour := blend(vec{132, 123, 106}, pigment, joint).Mul(float32(.95 + .038*grain + .014*wave - .084*math.Pow(math.Abs(y), 5)))
		for j := range 3 {
			pixels[4*i+j] = byte(colour[j])
		}
		pixels[4*i+3] = 255
		height[i] = .06 + .76*joint + float32(wave*.043+grain*.012)
	}
	return embossed("cobalt glaze", n, pixels, height, .42, .24)
}

// Use the same glaze and edge bevel on both sides of the square. The
// horizontal course sits under the eaves, just above the oculus.
func chapelFrieze() *gfx.MeshData {
	m := &gfx.MeshData{Label: "chapel cobalt frieze", Format: gfx.MeshPosNormalUVTangentUV1Color}
	band := func(x, top, z, span float32, n int) {
		w := span / float32(n)
		for i := range n {
			appendBorderTile(m, x+w*float32(i), top, z, w, w*.5, float32((i/2)%2)*.5, float32(i%2)*.25, .95+.015*float32(i%4))
		}
	}
	band(-2.432, 5.042, -.058, 4.864, 15)
	band(-4.553, 5.347, -.677, 1.554, 5)
	return m
}

func appendBorderTile(m *gfx.MeshData, x, top, z, width, height, u, v, c float32) {
	const pad = .5 / borderSize
	k := uint32(len(m.Vertices) / m.Format.Floats())
	for j, b := range [...]float32{0, .032, .968, 1} {
		for i, a := range [...]float32{0, .016, .984, 1} {
			dx, dy := float32(0), float32(0)
			if i == 0 || i == 3 {
				dx = (a - .5) * .66
			}
			if j == 0 || j == 3 {
				dy = (.5 - b) * .66
			}
			n := vec{dx, dy, -1}.Normalize()
			t := vec{1, 0, dx}.Normalize()
			var recess float32
			if dx != 0 || dy != 0 {
				recess = .0016
			}
			m.Vertices = append(m.Vertices, x+a*width, top-b*height, z+recess,
				n[0], n[1], n[2], u+pad+a*(.5-2*pad), v+pad+b*(.25-2*pad),
				t[0], t[1], t[2], 1, 0, 0, c, c, c, 1)
			if i > 0 && j > 0 {
				q := k + uint32(j*4+i)
				m.Indices = append(m.Indices, q-5, q-4, q, q-5, q, q-1)
			}
		}
	}
	lod := farLevel(m)
	lod.Indices = append(lod.Indices, k, k+3, k+15, k, k+15, k+12)
	lod.Error = .0016
}
