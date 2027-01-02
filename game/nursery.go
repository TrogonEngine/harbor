package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// The frond shader uses UV.y to weight wind displacement. Derive it
// from position so a leaf and its petiole flex together at their joint.
func planted(m *gfx.MeshData) *gfx.MeshData {
	for i := 0; i < len(m.Vertices); i += m.Format.Floats() {
		p := vec(m.Vertices[i : i+3])
		m.Vertices[i+7] = .096 * max(0, p.Len()-.08)
	}
	return m
}

func plantSin(a float32) float32 { return float32(math.Sin(float64(a))) }
func plantCos(a float32) float32 { return float32(math.Cos(float64(a))) }

func plantDirection(angle float32) vec {
	sn, cs := math.Sincos(float64(angle))
	return vec{float32(cs), 0, float32(sn)}
}

// A tapering shoot. Attach new leaves at multiples of 1/8 along the curve.
func shoot(m *gfx.MeshData, curve func(float32) vec, side, tint vec, radius float32) {
	coloredPatch(m, 6, 8, func(u, t float32) (vec, vec) {
		axis := curve(t + .002).Sub(curve(t - .002)).Normalize()
		normal := axis.Cross(side).Normalize()
		r := sweepAngle(normal.Cross(axis), normal, 2*math.Pi*u)
		return curve(t).Add(r.Mul(radius * (1 - .59*t))), tint.Mul(.43 + .67*t)
	})
}

// A Monstera blade grows around a common midrib. Each lobe covers one
// interval of the rib. Open the cuts only beyond the inner third so the
// two halves remain joined, even when the distant mesh loses subdivisions.
func splitBlade(m *gfx.MeshData, base, out, green vec, size, pitch, phase float32, lobes int) {
	up := vec{0, 1, 0}
	along := sweepAngle(out, up, pitch)
	side := sweepAngle(up.Cross(out), along.Cross(up.Cross(out)), .39*plantSin(phase*2.6))
	normal := along.Cross(side)
	for _, sign := range [...]float32{-1, 1} {
		for j := range lobes {
			a := phase + 3.7*float32(j) + sign
			gap := .107 + .063*plantSin(a)
			first := len(m.Vertices)
			coloredPatch(m, 6, 4, func(u, v float32) (vec, vec) {
				if sign > 0 {
					u = 1 - u
				}
				cut := max(0, 1.5*u-.5)
				t := (float32(j) + v + cut*cut*(1+sign*.2)*gap*(1-2*v)) / float32(lobes)
				w := .009 + .474*float32(math.Sqrt(float64(max(.00001, 4*t*(1-t)))))*(1.18-.44*t)
				w *= 1 + cut*(.062*plantSin(a)-.12*(2*v-1)*(2*v-1))
				x := u * w * sign
				// A heart-shaped base, forward swept fingers and a rolled tip.
				y := t + u*u*(1-t)*(.43-.91*(1-t)*(1-t))
				z := .112*u - .224*u*u - .325*y*y + .018*u*plantSin(5*math.Pi*t+phase)
				z += .019*cut*plantSin(a+math.Pi*v) + .017*u*plantCos(2*math.Pi*v)
				p := along.Mul(y).Add(side.Mul(x)).Add(normal.Mul(z))
				vein := max(0, 1-10*u) + .21*max(0, 1-4*mgl32.Abs(v-.5))*(1-u)
				c := green.Mul(.82 + .25*t + .083*plantSin(31*t+5*u+phase) + .063*plantCos(a))
				c = c.Add(vec{.063, .077, .013}.Mul(vein * (1 - .66*t)))
				return base.Add(p.Mul(size)), c
			})
			for i := first; i < len(m.Vertices); i += m.Format.Floats() {
				v := m.Vertices[i:]
				u := v[6]
				if sign > 0 {
					u = 1 - u
				}
				v[12] = .5 + sign*u*(.439+.034*plantSin(phase))
				v[13] = .047 + .021*plantCos(phase) + .90*(float32(j)+v[7])/float32(lobes)
			}
		}
	}
}

func monstera() *gfx.MeshData {
	m := &gfx.MeshData{Label: "split-leaf monstera", Format: gfx.MeshPosNormalUVTangentUV1Color}
	rng := rand.New(rand.NewPCG(749, 386))
	for j := range 16 {
		young := float32(j) / 15
		out := plantDirection(2.39996*float32(j) + .29*rng.Float32())
		side := vec{0, 1, 0}.Cross(out)
		reach := .287 - .215*young + .076*rng.Float32()
		height := .45 + .49*young + .098*rng.Float32()
		stem := func(t float32) vec {
			return out.Mul(.043 + reach*t*(.62+.38*t)).Add(vec{0, height * t * (1.35 - .35*t), 0})
		}
		shoot(m, stem, side, vec{.093, .217, .042}, .013)
		size := .402 + .114*rng.Float32() - .066*young
		green := blend(vec{.051, .179, .066}, vec{.177, .401, .071}, young*young)
		splitBlade(m, stem(1), out, green, size, -.866+.79*young+.42*(rng.Float32()-.49), float32(j), 5+j%2)
	}
	return planted(m)
}

// Arching, striped leaves grow out of a tight basal rosette. The central
// leaves are younger, narrower and more upright than the outer ones.
func ribbonPlant() *gfx.MeshData {
	m := &gfx.MeshData{Label: "ribbon plant", Format: gfx.MeshPosNormalUVTangentUV1Color}
	rng := rand.New(rand.NewPCG(29, 421))
	up := vec{0, 1, 0}
	for j := range 73 {
		young := float32(j) / 72
		out := plantDirection(2.39996*float32(j) + .19*rng.Float32())
		side := up.Cross(out)
		reach := (.54 + .18*rng.Float32()) * (1 - .88*young*young)
		rise := -.13 + 1.08*young + .17*rng.Float32()
		arch := .62 - .405*young
		width := .026 + .031*rng.Float32()
		twist := rng.Float32() - .5
		green := blend(vec{.033, .125, .023}, vec{.169, .36, .041}, young).Mul(.75 + .38*rng.Float32())
		first := len(m.Vertices)
		// A few older leaves have dried back from the tip.
		wear := max(0, plantSin(float32(j)*4.29)) * (1 - young)
		coloredPatch(m, 14, 6, func(t, v float32) (vec, vec) {
			f := 2*v - 1
			w := width * (.032 + (1-t)*(.31+3.27*t))
			d := out.Mul(reach * (.52 + 1.36*t)).Add(up.Mul(rise + 4*arch*(1-2*t))).Normalize()
			across := sweepAngle(side, d.Cross(side), t*twist*2.47)
			p := out.Mul(reach * (.52 + .68*t) * t).Add(up.Mul(t * (rise + 4*arch*(1-t)))).Add(side.Mul(twist * .35 * t * t))
			p = p.Add(across.Mul(f * w)).Add(d.Cross(across).Mul(.36 * f * f * w))
			stripe := max(0, 1-2.6*mgl32.Abs(f)) + .25*f*f
			c := blend(green, vec{.51, .648, .224}, (.41+.18*twist)*stripe)
			c = blend(c, vec{.463, .22, .051}, wear*max(0, 7*t-6))
			return p, c.Mul(.41 + .84*t)
		})
		for i := first; i < len(m.Vertices); i += m.Format.Floats() {
			v := m.Vertices[i:]
			v[12], v[13] = .68*v[6]+.16+.26*twist, .027+.946*v[7]
		}
	}
	return planted(m)
}

// Alternate the leaves around each node. The broad base of the pothos
// wraps back towards its stem, while the shrub leaves have narrow bases.
func ovate(m *gfx.MeshData, base, axis, side, green vec, size, heart float32) {
	normal := axis.Cross(side)
	coloredPatch(m, 4+2*int(heart), 4, func(t, v float32) (vec, vec) {
		f := 2*v - 1
		w := .009 + (.32+.092*heart)*4*t*(1-t)*(1.33-.66*t)
		x := t - heart*.174*f*f*4*t*(1-t)*(1-t)*2
		y := t*(.29-.42*t) + w*(.16*f*f+.069*f)
		p := axis.Mul(x).Add(side.Mul(w * f)).Add(normal.Mul(y))
		c := green.Mul((.68 + .41*t) * (1 - .24*f*f))
		c = c.Add(vec{.049, .061, .011}.Mul((1 - t) * max(0, 1-3*mgl32.Abs(f))))
		return base.Add(p.Mul(size)), c
	})
}

func pothos() *gfx.MeshData { return pothosVines(.16) }

func hangingPothos() *gfx.MeshData { return pothosVines(.655) }

func pothosVines(drop float32) *gfx.MeshData {
	m := &gfx.MeshData{Label: "trailing pothos", Format: gfx.MeshPosNormalUVTangentUV1Color}
	rng := rand.New(rand.NewPCG(37, 97))
	up := vec{0, 1, 0}
	for j := range 15 {
		out := plantDirection(float32(j)*2.39996 + rng.Float32()*.33)
		side := up.Cross(out)
		reach, rise, arch := .39+.14*rng.Float32(), -drop*(.39+.61*rng.Float32()), .239+.215*drop
		if j >= 8 {
			reach, rise, arch = .11+.25*rng.Float32(), .28+.353*rng.Float32(), .12
		}
		vine := func(t float32) vec {
			return out.Mul(t * (1.81 - .81*t) * reach).Add(up.Mul(t * (rise + 4*arch*(1-t)))).Add(side.Mul(.059 * plantSin(8*t)))
		}
		shoot(m, vine, side, vec{.125, .24, .044}, .009)
		for i := 1; i <= 8; i++ {
			t := float32(i) / 8
			d := sweepAngle(out, side, float32(i%2)*1.94-.97+rng.Float32()*.48)
			pitch := .21 - .52*t
			if j < 8 {
				pitch -= .95 * t
			}
			green := blend(vec{.016, .098, .037}, vec{.197, .356, .048}, t*rng.Float32())
			ovate(m, vine(t), sweepAngle(d, up, pitch), up.Cross(d), green, .147+.056*rng.Float32(), 1)
		}
	}
	return planted(m)
}

// Three papery bracts around a pale tubular flower.
func bracts(m *gfx.MeshData, bud, axis, pink vec, angle, size float32) {
	x := axis.Cross(vec{0, 0, 1}).Normalize()
	y := axis.Cross(x)
	for j := range 3 {
		d := sweepAngle(x, y, angle+float32(j)*2*math.Pi/3)
		side := axis.Cross(d)
		coloredPatch(m, 4, 4, func(t, v float32) (vec, vec) {
			f := 2*v - 1
			w := .026 + 2.32*t*(1-t)
			h := t*(1.24-.67*t) + w*(.31*f*f+.18*f) + .053*t*plantSin(angle+6*f)
			p := d.Mul(t).Add(side.Mul(w * f)).Add(axis.Mul(h))
			c := pink.Mul(.46 + .47*t + .1*f*f).Add(vec{.10, .032, .062}.Mul(t * t))
			return bud.Add(p.Mul(size)), c
		})
	}
	coloredPatch(m, 6, 2, func(u, v float32) (vec, vec) {
		r := sweepAngle(x, y, 2*math.Pi*u)
		p := axis.Mul(.735 * v).Add(r.Mul(.062 + .067*v*v))
		return bud.Add(p.Mul(size)), blend(vec{.32, .166, .019}, vec{1, .94, .59}, v*v)
	})
}

func bougainvillea() *gfx.MeshData {
	m := &gfx.MeshData{Label: "bougainvillea", Format: gfx.MeshPosNormalUVTangentUV1Color}
	rng := rand.New(rand.NewPCG(11, 347))
	up := vec{0, 1, 0}
	for j := range 19 {
		outer := float32(math.Sqrt(float64(j) / 18))
		out := plantDirection(2.39996*float32(j) + .39*rng.Float32())
		side := up.Cross(out)
		reach := (.36 + .15*rng.Float32()) * outer
		rise := .956 - .44*outer*outer + .126*rng.Float32()
		curve := func(t float32) vec {
			return out.Mul(.031 + t*t*reach).Add(up.Mul(rise * t)).Add(side.Mul(.038 * t * plantSin(9*t+float32(j))))
		}
		shoot(m, curve, side, vec{.128, .094, .031}, .014)
		for i := 2; i <= 7; i++ {
			t := float32(i) / 8
			for l := range 2 {
				d := sweepAngle(out, side, float32(l)*math.Pi+float32(i)*2.4)
				green := blend(vec{.025, .106, .023}, vec{.134, .294, .048}, rng.Float32()*t)
				ovate(m, curve(t), sweepAngle(d, up, .63*rng.Float32()-.18), up.Cross(d), green, .115+.087*rng.Float32(), 0)
			}
		}
		pink := blend(vec{.83, .016, .049}, vec{.98, .061, .263}, rng.Float32())
		for l := range 5 {
			d := sweepAngle(out, side, float32(l)*2.4)
			base := curve(1 - float32(l/3)*.125)
			axis := d.Mul(.87).Add(up.Mul(.37 + rng.Float32())).Add(out.Mul(.46)).Normalize()
			bud := base.Add(axis.Mul(.071))
			side := up.Cross(axis).Normalize()
			coloredPatch(m, 4, 1, func(u, v float32) (vec, vec) {
				r := sweepAngle(side, axis.Cross(side), 2*math.Pi*u)
				return blend(base, bud, v).Add(r.Mul(.003)), vec{.157, .205, .024}
			})
			bracts(m, bud, axis, pink, float32(j+l), .051+.037*rng.Float32())
		}
	}
	return planted(m)
}
