package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// Strelitzia grows in fans. Younger leaves are held upright, while older
// blades bend outwards under their own weight. Each blade starts at the
// tip of its petiole so both receive the same wind weight at the join.
func strelitzia() *gfx.MeshData {
	m := &gfx.MeshData{Label: "bird of paradise", Format: gfx.MeshPosNormalUVTangentUV1Color}
	rng := rand.New(rand.NewPCG(937, 137))
	up := vec{0, 1, 0}
	for j := range 22 {
		a := float32(j)*2.4 + .29*rng.Float32()
		out := plantDirection(a)
		side := up.Cross(out)
		age := float32(j) / 21
		base := out.Mul(.044 * age)
		length := .414 + .187*rng.Float32()
		rise := .45 + .182*rng.Float32() - .276*age
		spread := .048 + .285*age
		green := blend(vec{.083, .249, .096}, vec{.019, .102, .068}, age).Mul(.85 + .37*rng.Float32())
		curve := func(t float32) vec { return base.Add(up.Mul(t * rise)).Add(out.Mul(spread * t * (.55 + .45*t))) }
		shoot(m, curve, side, green.Mul(1.23), .012)
		bud := curve(1)
		width := .081 + .038*rng.Float32()
		pitch := 1.51 - .97*age
		roll := 1.45 * (rng.Float32() - .5)
		first := len(m.Vertices)
		coloredPatch(m, 18, 8, func(t, v float32) (vec, vec) {
			f := 2*v - 1
			r := max(.0001, 4*t*(1-t))
			w := width * (.024 + float32(math.Sqrt(float64(r)))*(.84+.3*t))
			tip := sweepAngle(out, up, pitch)
			p := bud.Add(tip.Mul(t * length)).Sub(up.Mul(.283 * age * t * t * t))
			across := sweepAngle(side, tip.Cross(side), roll*t+.07*plantSin(a+9*t))
			p = p.Add(across.Mul(w * f)).Add(tip.Cross(across).Mul(w * f * f * (.34 + .086*plantSin(25*t+a))))
			vein := max(0, 1-6*mgl32.Abs(f))
			tint := green.Mul(1.07 + .24*t + .059*plantSin(58*t-8*mgl32.Abs(f)))
			return p, tint.Add(vec{.097, .095, .028}.Mul(vein * (1 - .84*t)))
		})
		// Sweep fine ridges away from the midrib. The grain runs
		// across the blade, so rotate the tangent frame with UV1.
		for i := first; i < len(m.Vertices); i += m.Format.Floats() {
			v := m.Vertices[i:]
			v[12] = .92 - .84*v[7] + .046*roll
			v[13] = .148 + .816*v[6] - .21*mgl32.Abs(v[7]-.5) + .019*plantSin(a)
			t := vec(v[8:11]).Cross(vec(v[3:6]))
			copy(v[8:11], t[:])
		}
	}
	flowers := len(m.Vertices)
	for i, a := range []float32{.11, 2.71, 4.49, 3.54, .78} {
		out := plantDirection(a)
		side := up.Cross(out)
		h := []float32{.88, 1.036, .775, .706, 1.14}[i]
		curve := func(t float32) vec { return up.Mul(h * t).Add(out.Mul(.29 * t * t)).Add(side.Mul(.058 * t)) }
		shoot(m, curve, side, vec{.139, .259, .077}, .012)
		bud := curve(1)
		// A waxy, tapered bract with a red upper rim.
		coloredPatch(m, 12, 8, func(t, v float32) (vec, vec) {
			r := (1-t)*(.018+.077*t) + .0014
			y := plantSin(2 * math.Pi * v)
			p := bud.Add(out.Mul(.265 * t)).Add(side.Mul(plantCos(2*math.Pi*v) * r * .61)).Add(up.Mul(.063*t*t + y*r))
			return p, blend(vec{.037, .122, .064}, vec{.54, .053, .015}, ease((y+.24)*.87))
		})
		for j := range 6 {
			angle := 1.82 - .224*float32(j) + .132*plantSin(a+float32(j))
			c := blend(vec{.927, .129, .008}, vec{.999, .514, .018}, rng.Float32())
			if j == 4 {
				c = vec{.074, .055, .371}
			}
			root := bud.Add(out.Mul(.023 + .017*float32(j)))
			rise := .125 + .087*rng.Float32()
			offset := (rng.Float32() - .5) * .091
			coloredPatch(m, 8, 4, func(t, v float32) (vec, vec) {
				f := 2*v - 1
				w := .001 + .021*(1-t)*(.36+3.3*t)
				p := root.Add(sweepAngle(out, up, angle+.27*t).Mul(t * rise))
				p = p.Add(out.Mul(f * w)).Add(side.Mul(t*offset + .51*f*f*w))
				return p, c.Mul(.65 + .35*t)
			})
		}
	}
	for i := flowers; i < len(m.Vertices); i += m.Format.Floats() {
		v := m.Vertices[i:]
		v[12], v[13] = .38+.49*v[6], .31+.13*v[7]
	}
	return planted(m)
}
