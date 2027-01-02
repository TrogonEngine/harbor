package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
	"github.com/trogonengine/trogon/graphics/render/scene/surfaces"
)

func pigment(f float32) byte { return byte(255 * min(1, max(0, f))) }

// One whole blade in UV1, leaving UV0.y free for wind. The same pigment
// and veins drive the normal and roughness maps. Use the mask only for
// the small interior windows, the split edges are part of the mesh.
func leafSkin(n int) (surfaces.Set, error) {
	rgba := make([]byte, 4*n*n)
	holes := [...]struct{ x, y, w, h float32 }{
		{-.105, .196, .033, .021}, {.147, .257, .046, .025}, {-.161, .348, .048, .031},
		{.10, .435, .036, .016}, {-.112, .526, .034, .014}, {.16, .608, .055, .018},
	}
	for j := range n {
		for i := range n {
			x, t := (float32(i)+.5)/float32(n)-.5, (float32(j)+.5)/float32(n)
			d := mgl32.Abs(x)
			mottle := coastNoise(x*21, t*18)
			grain := coastNoise(x*113, t*132)
			fleck := coastNoise(x*302, t*323)
			spine := max(0, 1-d/(.011-.007*t))
			fan := 6 * (t - .19*d - .21*d*d + .012*mottle + .17*x)
			veins := max(0, 1-11*mgl32.Abs(plantSin(math.Pi*fan))) * (1 - 1.81*d)
			lines := plantCos(12*math.Pi*fan + 3*grain)
			light := .796 + .093*mottle + .038*grain + .032*fleck + .034*lines + .127*veins + .051*plantSin(2*math.Pi*fan)
			light += .132 * coastNoise(x*6, t*5)
			bronze := max(0, d*2.4-.96+.197*mottle+.12*grain)
			b := rgba[(j*n+i)*4:]
			b[0], b[1], b[2], b[3] = pigment(light+.224*spine+.91*bronze), pigment(light+.204*spine-.37*bronze), pigment(light-.12*spine-.85*bronze), 255
			for _, h := range holes {
				u := (x - h.x + .004*grain) / h.w
				v := (t - h.y - .175*h.x*u + .003*grain) / h.h
				if u*u+v*v < 1 {
					b[3] = 0
				}
			}
		}
	}
	return relief("monstera leaf", n, rgba, 1.46, .364)
}

func waxyLeaf(r *render.Renderer) (gfx.MaterialID, error) {
	set, err := leafSkin(512)
	if err != nil {
		return 0, err
	}
	const cutoff = .5
	if err := render.PreserveAlphaCoverage(&set.Color, cutoff); err != nil {
		return 0, err
	}
	maps, err := set.Upload(r)
	if err != nil {
		return 0, err
	}
	maps.UV1 = gfx.TexBaseColor | gfx.TexNormal | gfx.TexMetallicRoughness
	return r.CreateMaterial(&gfx.MaterialDesc{
		Label: "waxy leaves", Textures: maps, Surface: foliageExposure(), Alpha: gfx.AlphaMask, FixedShadowAlpha: true,
		DoubleSided: true, Wind: gfx.WindBend{Flutter: .255},
		Params: gfx.MaterialParams{BaseColor: white.Vec4(1), AlphaCutoff: cutoff, Roughness: 1,
			Clearcoat: .085, Scatter: vec{.34, .57, .13}},
	})
}

// Long strands follow the blade in UV1. Each leaf samples a different
// section, so small abrasions do not line up across the rosette.
func ribbonSkin(n int) (surfaces.Set, error) {
	rgba := make([]byte, 4*n*n)
	for j := range n {
		for i := range n {
			u, v := (float32(i)+.5)/float32(n), (float32(j)+.5)/float32(n)
			f := v + .005*coastNoise(4*u, 7*v)
			grain := coastNoise(18*u, 182*f)
			fiber := coastNoise(3*u, 61*f)
			light := .856 + .084*grain + .127*fiber + .128*coastNoise(24*u, 5*v)
			rib := max(0, 1-54*mgl32.Abs(f-.5))
			worn := max(0, coastNoise(71*u, 12*v)+.37*grain-.61)
			b := rgba[(j*n+i)*4:]
			b[0] = pigment(light + .17*rib + .56*worn)
			b[1] = pigment(light + .145*rib - .49*worn)
			b[2] = pigment(light - .26*worn)
			b[3] = 255
		}
	}
	return relief("striped leaf", n, rgba, 1.16, .516)
}

func ribbonMaterial(r *render.Renderer) (gfx.MaterialID, error) {
	set, err := ribbonSkin(256)
	if err != nil {
		return 0, err
	}
	maps, err := set.Upload(r)
	if err != nil {
		return 0, err
	}
	maps.UV1 = gfx.TexBaseColor | gfx.TexMetallicRoughness | gfx.TexNormal
	return r.CreateMaterial(&gfx.MaterialDesc{
		Label: "ribbon leaves", Textures: maps, Surface: foliageExposure(), DoubleSided: true,
		Wind:   gfx.WindBend{Flutter: .255},
		Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Roughness: 1, Scatter: vec{.32, .586, .17}},
	})
}
