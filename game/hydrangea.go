package game

import (
	"math"
	"math/rand/v2"

	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// The imported model supplies the silhouette and colour. Anchor
// small folded sepals directly on its five flower heads for the close-up.
// The centres and spacing are in the GLB's own metre coordinates.
func hydrangeaFlorets(source *gfx.MeshData) *gfx.MeshData {
	m := &gfx.MeshData{Label: "hydrangea florets", Format: gfx.MeshPosNormalUVTangentUV1Color}
	heads := [...]struct{ center, color vec }{
		{vec{.012, .291, .134}, vec{.32, .315, .78}},
		{vec{.118, .333, .043}, vec{.17, .29, .73}},
		{vec{-.121, .337, .035}, vec{.38, .228, .698}},
		{vec{-.026, .38, -.044}, vec{.165, .205, .744}},
		{vec{.01, .311, -.13}, vec{.182, .235, .647}},
	}
	rng := rand.New(rand.NewPCG(353, 98))
	var sites []vec
	stride := source.Format.Floats()
vertices:
	for i := 0; i < len(source.Vertices); i += stride {
		v := source.Vertices[i : i+stride]
		at := vec(v[:3])
		if at[1] < .259 {
			continue
		}
		normal := vec(v[3:6])
		if normal[1] < -.45 {
			continue
		}
		near := float32(.094 * .094)
		which := -1
		for j, h := range heads {
			d := at.Sub(h.center)
			if dist := d.LenSqr(); dist < near {
				near, which = dist, j
			}
		}
		if which < 0 || near < .043*.043 {
			continue
		}
		h := heads[which]
		axis := at.Sub(h.center).Normalize()
		if axis[1] < -.35 || axis.Dot(normal) < .51 {
			continue
		}
		for _, p := range sites {
			if p.Sub(at).LenSqr() < .022*.022 {
				continue vertices
			}
		}
		sites = append(sites, at)
		axis = axis.Add(normal).Normalize()
		t := axis.Cross(vec{0, 0, 1}).Normalize()
		across := axis.Cross(t)
		tint := blend(h.color, vec{.62, .647, .99}, .21*rng.Float32()).Mul(.42 + .344*rng.Float32())
		angle := rng.Float32() * math.Pi
		for k := range 4 {
			along := sweepAngle(t, across, angle+float32(k)*math.Pi/2+.18*rng.Float32())
			side := axis.Cross(along)
			length := .0125 + .004*rng.Float32()
			curl := .094 + .164*rng.Float32()
			coloredPatch(m, 4, 2, func(u, v float32) (vec, vec) {
				edge := 2*v - 1
				width := .082 + .18*u + 1.69*u*(1-u)
				fold := .012 + .102*edge*edge + curl*u
				depth := .963*u - .128*u*edge*edge
				point := along.Mul(depth).Add(side.Mul(width * edge)).Add(axis.Mul(fold))
				c := tint.Mul((.54 + .45*u) * (1 - .087*edge*edge))
				if u == 0 && v == .5 {
					c = vec{.55, .383, .098}
				}
				return at.Add(point.Mul(length)), c
			})
		}
	}
	return m
}
