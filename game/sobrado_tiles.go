package game

import (
	"math"
	"math/rand/v2"

	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
	"github.com/trogonengine/trogon/graphics/render/scene/surfaces"
)

// Four glazed squares share a rosette. Blue brushwork crosses the grout,
// with a separate ochre centre where the next four corners meet.
func rosetteInk(x, y float64) (blue, ochre float32) {
	x, y = math.Abs(x), math.Abs(y)
	if x < y {
		x, y = y, x
	}
	stroke := func(d, w float64) float32 { return ease(float32((w + .009 - math.Abs(d)) / .018)) }
	r := math.Hypot(x, y)
	a := math.Atan2(y, x)
	lobes := math.Cos(8 * a)
	petal := .438 + .105*lobes
	blue = .94*stroke(r-.149, .021) + .93*stroke(r-petal, .021)
	if r > .157 && r < petal-.021 {
		blue += float32(.53 + .26*lobes + .11*math.Cos(24*a))
	}
	gold := stroke(r, .092)
	// Curved leaves between the bloom and the scalloped outer ribbon.
	if x > .5 {
		u := (x - .5) * 2
		curl := math.Sin(math.Pi * u)
		blue += stroke(y-.248*curl-.071*u, .076*curl)*.84 + stroke(y, .017)*.82
	}
	d := x + y
	blue += .92*stroke(d-1, .026) + .77*stroke(d-.908, .015)
	if d > 1.03 {
		d = math.Hypot(1-x, 1-y)
		blue += stroke(d-.245, .021) + .9*stroke(d-.611, .032)
		if d > .29 && d < .564 {
			blue += float32(.46 + .34*math.Cos(12*math.Atan2(1-x, 1-y)))
		}
		gold += stroke(d, .147)
	}
	return min(1, blue), gold
}

// The colour, glaze relief and roughness repeat every four tiles, in
// their own UV frame so moving a shop in Studio also moves the pattern.
func rosetteTiles() (surfaces.Set, error) {
	const n = 512
	rng := rand.New(rand.NewPCG(723, 195))
	pixels := make([]byte, 4*n*n)
	heights := make([]float32, n*n)
	for i := range heights {
		col, row := i%n, i/n
		x, y := (float64(col)+.5)*4/n, (float64(row)+.5)*4/n
		edge := min(math.Abs(x-math.Round(x)), math.Abs(y-math.Round(y)))
		grain := rng.Float64() - .5
		wave := math.Sin(16*x+3*y) * math.Cos(14*y-x)
		u, v := math.Mod(x, 2)-1, math.Mod(y, 2)-1
		ink, gold := rosetteInk(u+.007*wave, v+.005*math.Cos(27*x+2*y)+.004*grain)
		joint := ease(float32((edge - .004 + .002*grain) / .021))
		c := blend(vec{232, 229, 213}, vec{25, 68, 133}, ink*float32(.95+.042*wave+.05*grain))
		c = blend(c, vec{197, 127, 48}, gold)
		gain := .963 + .022*math.Sin(32*math.Floor(x)+17*math.Floor(y)) + .046*grain + .009*wave
		c = blend(vec{119, 114, 102}, c.Mul(float32(gain)), joint)
		for j := range 3 {
			pixels[4*i+j] = byte(c[j])
		}
		pixels[4*i+3] = 255
		heights[i] = .11 + joint*.75 + float32(.034*wave+.017*grain)
	}
	return embossed("cobalt rosettes", n, pixels, heights, .64, .34)
}

func (s *harbor) townGlaze(r *render.Renderer) error {
	set, err := rosetteTiles()
	if err != nil {
		return err
	}
	maps, err := set.Upload(r)
	if err != nil {
		return err
	}
	s.town.glaze, err = r.CreateMaterial(&gfx.MaterialDesc{
		Label: "glazed facade rosettes", Textures: maps,
		Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Roughness: 1, Clearcoat: .085},
	})
	return err
}

func glazedPanel(across, down int) *gfx.MeshData {
	u, v := float32(across)/4, float32(down)/4
	return &gfx.MeshData{Label: "glazed facade panel", Format: gfx.MeshPosNormalUVTangent, Vertices: []float32{
		-1, -1, 0, 0, 0, 1, 0, v, 1, 0, 0, -1,
		1, -1, 0, 0, 0, 1, u, v, 1, 0, 0, -1,
		1, 1, 0, 0, 0, 1, u, 0, 1, 0, 0, -1,
		-1, 1, 0, 0, 0, 1, 0, 0, 1, 0, 0, -1,
	}, Indices: []uint32{0, 1, 2, 0, 2, 3}}
}
