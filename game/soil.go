package game

import (
	"math"
	"math/rand/v2"

	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// A bank of soil buries the foot of the trunk. All of the surface detail
// shares the same height field, including the ends of the exposed roots.
func soilHeight(p vec) float32 {
	r := p.Len()
	return .086 + .041*ease((.326-r)/.159) + .006*coastNoise(p[0]*16, p[2]*16)
}

func palmBed() *gfx.MeshData {
	m := &gfx.MeshData{Label: "palm soil, roots and gravel", Format: gfx.MeshPosNormalUVTangentUV1Color}
	rng := rand.New(rand.NewPCG(911, 25))
	up := vec{0, 1, 0}
	radial := func(t float32) vec {
		s, c := math.Sincos(float64(t) * 2 * math.Pi)
		return vec{float32(c), 0, float32(s)}
	}
	coloredPatch(m, 64, 12, func(u, v float32) (vec, vec) {
		p := radial(u).Mul(.137 + .315*v)
		shade := .78 + .27*coastNoise(p[0]*29, p[2]*29)
		shade *= .52 + .48*ease(v*3)*ease((1-v)*5)
		return p.Add(up.Mul(soilHeight(p))), vec{.207, .114, .064}.Mul(shade)
	})
	for i := range 27 {
		out := radial((float32(i) + rng.Float32()*.65) / 27)
		side := up.Cross(out)
		length := .096 + .095*rng.Float32()
		width := .009 + .013*rng.Float32()
		wander := (rng.Float32() - .5) * .051
		bark := vec{.252, .142, .069}.Mul(.62 + .5*rng.Float32())
		coloredPatch(m, 8, 4, func(u, v float32) (vec, vec) {
			w := 2*v - 1
			r := width * (1 - .78*u)
			p := out.Mul(.158 + u*length).Add(side.Mul(w*r + wander*u*u))
			p[1] = soilHeight(p) + 1.31*r*(1-w*w) - .004
			return p, bark.Mul(.92 - .28*w*w - .16*u)
		})
	}
	// Low asymmetric stones sit partly buried. Keep them below the bezel
	// so the bed can be rotated independently of the light's position.
	for i := range 144 {
		center := radial(rng.Float32()).Mul(.231 + .192*rng.Float32())
		axis := radial(rng.Float32())
		width := .006 + .011*rng.Float32()
		length := width * (1 + .59*rng.Float32())
		h := width * (.49 + .42*rng.Float32())
		tint := []vec{{.19, .148, .109}, {.45, .369, .238}, {.23, .231, .225}, {.104, .089, .067}}[i%4].Mul(.65 + .53*rng.Float32())
		side := up.Cross(axis)
		coloredPatch(m, 4, 4, func(u, v float32) (vec, vec) {
			x, z := 2*u-1, 2*v-1
			p := center.Add(axis.Mul(length * x * (1 - .2*z*z))).Add(side.Mul(width * z * (1 - .28*x*x)))
			dome := (1 - x*x) * (1 - z*z)
			p[1] = soilHeight(p) + h*dome - .002
			return p, tint.Mul(.52 + .48*dome)
		})
	}
	return m
}

// A few curled leaves catch against either end of the raised kerb.
// Keep them on the flagstones even when the scatter rotates at each bed.
func fallenLeaves() *gfx.MeshData {
	m := &gfx.MeshData{Label: "fallen leaves", Format: gfx.MeshPosNormalUVTangentUV1Color}
	rng := rand.New(rand.NewPCG(118, 55))
	for i := range 21 {
		sn, cs := math.Sincos(rng.Float64() * 2 * math.Pi)
		t := vec{float32(cs), 0, float32(sn)}
		side := vec{t[2], 0, -t[0]}
		z := .563 + .422*rng.Float32()*rng.Float32()
		center := vec{.542 * (rng.Float32() - .5), .0018, z * float32(1-2*(i%2))}
		length := .049 + .069*rng.Float32()
		width := length * (.115 + .104*rng.Float32())
		curl := length * (.063 + .103*rng.Float32())
		tint := [...]vec{{.44, .215, .052}, {.23, .094, .027}, {.255, .246, .066}, {.49, .286, .062}}[i%4]
		coloredPatch(m, 6, 4, func(u, v float32) (vec, vec) {
			w := 2*v - 1
			s := .032 + 4*u*(1-u)
			p := center.Add(t.Mul(length * (u - .5))).Add(side.Mul(width * (w*s + .18*u*u)))
			p[1] += curl * ((1-s)*(.26+.72*u) + .42*w*w*s)
			return p, tint.Mul((.64 + .37*u) * (1 - .27*w*w))
		})
	}
	return m
}
