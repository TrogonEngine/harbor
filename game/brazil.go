package game

import (
	"fmt"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
)

type tropicalSpecies uint8

const (
	mangoTree tropicalSpecies = iota
	goldenIpe
	pinkIpe
)

type hillsideTree struct {
	species           tropicalSpecies
	x, z, height, yaw float32
}

// Openings between the existing stands above the promenade. Vary the
// height and heading without moving the firs, birches or grass underneath.
var tropicalSites = [...]hillsideTree{
	{mangoTree, -20.44, 13.22, 5.22, 1.48},
	{goldenIpe, -22.96, 9.43, 5.43, 1.96},
	{pinkIpe, -19.43, 17.65, 4.81, .75},
	{mangoTree, -26.25, 6.01, 4.01, 2.24},
	{mangoTree, -21.83, 21.62, 4.02, 1.17},
	{goldenIpe, -28.24, 21.63, 4.12, 2.65},
	{pinkIpe, -31.64, 6.94, 4.56, 1.21},
	{mangoTree, -25.76, 27.13, 4.82, .35},
	{mangoTree, 21.17, 10.72, 4.82, -1.63},
	{pinkIpe, 24.63, 5.85, 4.51, -1.07},
	{goldenIpe, 22.71, 13.59, 4.54, -2.61},
	{mangoTree, 26.68, 15.75, 4.21, -1.24},
	{mangoTree, 18.65, 17.43, 3.92, -.95},
	{goldenIpe, 30.52, 11.52, 4.56, .56},
	{pinkIpe, 21.4, 21.96, 4.2, -1.64},
	{mangoTree, 24.04, 25.04, 4.06, -.86},
	{mangoTree, -13.35, -3.2, 5.61, .45},
	{goldenIpe, -16.27, -8.90, 5.41, -.72},
	{pinkIpe, -24.04, -11.66, 5.1, 1.94},
	{mangoTree, 12.91, -10.64, 4.26, 2.46},
	{pinkIpe, 14.18, -2.36, 5.72, .98},
	{goldenIpe, 23.43, -10.99, 5.32, 1.8},
}

type treeModel struct {
	mesh     gfx.MeshID
	material gfx.MaterialID
	base     vec
	height   float32
}

// Find the centre of the root flare. The asymmetric ipê crown extends
// further to one side, so the centre of its overall bounds would drift.
func treeFoot(m *assets.Mesh) vec {
	lo, hi := vec(m.Bounds.Max), vec(m.Bounds.Min)
	baseHeight := min(float32(.12), .1*(m.Bounds.Max[1]-m.Bounds.Min[1]))
	for i := range int(m.VertexCount) {
		p := vec(m.Position(i))
		if p[1] > m.Bounds.Min[1]+baseHeight {
			continue
		}
		for _, axis := range [...]int{0, 2} {
			lo[axis], hi[axis] = min(lo[axis], p[axis]), max(hi[axis], p[axis])
		}
	}
	return vec{(lo[0] + hi[0]) * .5, m.Bounds.Min[1], (lo[2] + hi[2]) * .5}
}

func treeColor(name string) (gfx.TextureData, error) {
	return quayTexture(name + "-color")
}

func quayTexture(name string) (gfx.TextureData, error) {
	b, err := artwork.ReadFile("art/quay/" + name + ".tex")
	if err != nil {
		return gfx.TextureData{}, err
	}
	_, tex, err := assets.DecodeTexture(b, assets.DefaultLimits())
	if err != nil {
		return gfx.TextureData{}, err
	}
	data := tex.TextureData()
	data.Label = name
	return data, nil
}

func (s *harbor) loadTropicalTrees(r *render.Renderer) error {
	var models [3]treeModel
	var ipe gfx.MeshData
	for i, name := range [...]string{"mangueira", "ipe", "ipe-rosa"} {
		model := &models[i]
		if i == int(pinkIpe) {
			*model = models[goldenIpe]
		} else {
			m, err := cargoMesh(name)
			if err != nil {
				return err
			}
			model.base = treeFoot(m)
			model.height = m.Bounds.Max[1] - m.Bounds.Min[1]
			data, err := m.MeshData()
			if err != nil {
				return err
			}
			data.Label = name
			if i == int(goldenIpe) {
				ipe = data
			}
			if model.mesh, err = r.CreateMesh(&data); err != nil {
				return err
			}
		}
		tex, err := treeColor(name)
		if err != nil {
			return err
		}
		id, err := r.UploadTexture(&tex)
		if err != nil {
			return err
		}
		// Keep the trunk motionless at the soil line. The colour UVs come
		// from a packed atlas, so they cannot serve as wind weights.
		surface := foliageExposure()
		if i == int(mangoTree) {
			surface = mangoSurface()
		}
		model.material, err = r.CreateMaterial(&gfx.MaterialDesc{
			Label: name, Alpha: gfx.AlphaMask, FixedShadowAlpha: true, Surface: surface, Textures: gfx.MaterialTextures{BaseColor: id},
			Wind:   gfx.WindBend{Bend: .066},
			Params: gfx.MaterialParams{BaseColor: white.Vec4(1), AlphaCutoff: .46, Roughness: .83, Scatter: vec{.12, .16, .06}},
		})
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	s.tropical = s.plantTropicalTrees(models)
	return s.loadCrownDetails(r, ipe)
}

func (s *harbor) plantTropicalTrees(models [3]treeModel) []gfx.Instance {
	trees := make([]gfx.Instance, 0, len(tropicalSites))
	for _, site := range tropicalSites {
		y := s.seabed(site.x, site.z)
		if y < .35 {
			continue
		}
		m := models[site.species]
		scale := site.height / m.height
		transform := mgl32.Translate3D(site.x, y-.205, site.z).
			Mul4(mgl32.HomogRotate3DY(site.yaw)).
			Mul4(mgl32.Scale3D(scale, scale, scale)).
			Mul4(mgl32.Translate3D(-m.base[0], -m.base[1], -m.base[2]))
		tint := white
		if site.species != mangoTree {
			tint = vec{.79, .7, .71}
			if site.species == goldenIpe {
				tint = vec{.86, .64, .55}
			}
		}
		trees = append(trees, gfx.Instance{Mesh: m.mesh, Material: m.material, Transform: transform, Color: tint.Vec4(1)})
	}
	return trees
}
