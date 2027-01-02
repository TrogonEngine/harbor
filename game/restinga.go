package game

import (
	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
)

// Keep the coconut palms in loose, uneven stands. The broad crowns
// occupy gaps on the exposed west ridge and its seaward end.
type coastalTree struct {
	x, z, height, yaw, width float32
	tint                     vec
}

var coconutSites = [...]coastalTree{
	// Palms lean over the warm sand, leaving a gap at the mouth of the lane.
	{-12.16, -15.84, 6.18, .55, 1.01, vec{.86, .92, .73}},
	{-14.52, -14.33, 7.93, 2.36, .96, vec{.81, .93, .71}},
	{-18.85, -16.39, 6.84, 4.47, 1.08, vec{.91, .85, .61}},
	{-24.44, -16.7, 8.31, 3.58, 1, vec{.91, .96, .74}},
	{-26.64, -17.97, 6.03, 1.34, 1.01, vec{.75, .87, .66}},
	{-34.61, -18.21, 7.82, 2.07, 1.1, vec{.74, .86, .67}},
	{12.08, -12.97, 7.41, 4.17, 1.01, vec{.83, .95, .77}},
	{14.98, -15.52, 5.61, .29, 1.08, vec{.82, .88, .61}},
	{19.68, -16.83, 7.97, 1.2, 1.02, vec{.81, .91, .69}},
	{21.18, -14.78, 6.61, 2.69, .91, vec{.92, .87, .69}},
	{27.84, -18.29, 6.77, .56, .97, vec{.76, .92, .73}},
	{32.38, -15.07, 7.37, 3.37, 1.07, vec{.83, .91, .74}},
	{-26.98, 3.42, 7.36, 1.11, 1.03, vec{.87, .94, .75}},
	{-28.72, 4.16, 5.49, 3.68, .95, vec{.89, .82, .63}},
	{-26.32, 10.92, 6.79, 1.94, .95, vec{.76, .88, .69}},
	{-27.16, 14.28, 8.36, 4.78, 1.07, vec{.9, .98, .77}},
	{-26.32, 18.48, 6.98, .99, .93, vec{.73, .87, .76}},
	{-28.56, 17.08, 5.28, 4.51, 1.13, vec{.83, .89, .68}},
	{-26.04, 24.64, 6.28, 2.07, 1.09, vec{.81, .86, .61}},
}
var almondSites = [...]coastalTree{
	{-12.35, -8.66, 4.87, 1.4, 1.23, vec{.68, .84, .65}},
	{-16.87, -12.18, 5.31, 2.13, 1.14, vec{.79, .9, .72}},
	{-29.6, -15.1, 6.2, 3.21, 1.16, vec{.63, .76, .59}},
	{13.82, -6.1, 5.56, .61, 1.22, vec{.62, .78, .66}},
	{16.02, -11.58, 4.19, 3.12, 1.27, vec{.77, .87, .69}},
	{24.07, -17.21, 5.97, 5.14, 1.15, vec{.7, .86, .67}},
	{-30.59, 2.37, 5.13, 1.12, 1.21, vec{.79, .91, .78}},
	{-31.64, 9.48, 5.54, 4.33, 1.11, vec{.64, .81, .65}},
	{-33.88, 14.56, 5.01, 1.78, 1.35, vec{.70, .85, .76}},
	{-27.16, 19.88, 4.72, 5.30, 1.06, vec{.76, .85, .61}},
	{-30.80, 28, 5.84, 1.24, 1.16, vec{.62, .77, .67}},
}

// Suppress tall conifers around the new crowns. The same root sites
// and random stream still drive the scrub and the opposite hillside.
func ridgeCover(x, z float32) float32 {
	if x > 39 || x < -44 || z < -25 || z > 38 || (x > 0 && z > 1) {
		return 1
	}
	cover := float32(1)
	for _, stand := range [][]coastalTree{coconutSites[:], almondSites[:]} {
		for _, p := range stand {
			dx, dz := x-p.x, z-p.z
			cover = min(cover, .15+.85*ease((dx*dx+dz*dz-3)/45))
		}
	}
	return cover
}

func (s *harbor) loadRestinga(r *render.Renderer) error {
	for _, stand := range []struct {
		name  string
		sites []coastalTree
	}{{"coqueiro", coconutSites[:]}, {"amendoeira", almondSites[:]}} {
		src, err := cargoMesh(stand.name)
		if err != nil {
			return err
		}
		data, err := src.MeshData()
		if err != nil {
			return err
		}
		data.Label = stand.name
		id, err := r.CreateMesh(&data)
		if err != nil {
			return err
		}
		tex, err := treeColor(stand.name)
		if err != nil {
			return err
		}
		color, err := r.UploadTexture(&tex)
		if err != nil {
			return err
		}
		mat, err := r.CreateMaterial(&gfx.MaterialDesc{
			Label: stand.name, Alpha: gfx.AlphaMask, FixedShadowAlpha: true, DoubleSided: stand.name == "coqueiro",
			Surface: foliageExposure(), Textures: gfx.MaterialTextures{BaseColor: color},
			Wind:   gfx.WindBend{Bend: .057},
			Params: gfx.MaterialParams{BaseColor: white.Vec4(1), AlphaCutoff: .45, Roughness: .84, Scatter: vec{.13, .18, .063}},
		})
		if err != nil {
			return err
		}
		model := treeModel{mesh: id, material: mat, base: treeFoot(src), height: src.Bounds.Max[1] - src.Bounds.Min[1]}
		s.plantRestinga(model, stand.sites)
	}
	return nil
}

func (s *harbor) plantRestinga(tree treeModel, sites []coastalTree) {
	for _, p := range sites {
		y := s.seabed(p.x, p.z)
		if y < .15 {
			continue
		}
		h := p.height / tree.height
		w := h * p.width
		tr := mgl32.Translate3D(p.x, y-.20, p.z).
			Mul4(mgl32.HomogRotate3DY(p.yaw)).
			Mul4(mgl32.Scale3D(w, h, w)).
			Mul4(mgl32.Translate3D(-tree.base[0], -tree.base[1], -tree.base[2]))
		s.tropical = append(s.tropical, gfx.Instance{Mesh: tree.mesh, Material: tree.material, Transform: tr, Color: p.tint.Vec4(1)})
	}
}
