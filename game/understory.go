package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
)

// Aim the lower leaves out over the foot of the slope. Leave gaps in
// the taller layer for the trunk, the rosettes and the existing grasses.
type understorySite struct {
	x, z, height, heading float32
}

var guaimbeSites = [...]understorySite{
	{-21.48, 10.29, .94, -.7}, {-20.44, 11.28, 1.11, .9},
	{-19.93, 12.12, 1.16, 1.34}, {-19.52, 12.75, .70, 2.55},
	{-19.45, 14.07, 1.04, 1.64}, {-20.11, 14.62, .82, -.63},
	{-19.64, 15.31, 1.17, 2.81}, {-19.07, 15.91, .84, .48},
	{-19.03, 16.72, 1.07, 1.98}, {-18.69, 17.6, .78, -1.0},
	{-21.42, 12.39, .95, 3.1}, {-20.98, 15.78, .93, .33},
	{-20.63, 11.99, .87, 2.27}, {-21.95, 10.94, 1.21, .55}, {-19.92, 15.88, 1.08, 1.25},
}
var bromeliaSites = [...]understorySite{
	{-20.86, 10.67, .49, .36}, {-20.18, 11.55, .55, 2.5},
	{-19.67, 11.72, .41, -.24}, {-19.32, 12.12, .73, .85}, {-18.92, 12.65, .48, 2.64},
	{-18.69, 13.38, .62, 1.88}, {-18.35, 14.15, .47, -.67}, {-19.12, 14.26, .57, .45},
	{-19.61, 14.82, .56, 3.1},
	{-18.66, 15.06, .57, 1.15}, {-18.46, 15.54, .42, -.26},
	{-18.84, 16.44, .52, 2.94}, {-18.37, 16.51, .39, 1.38}, {-18.62, 17.16, .58, -2.64},
	{-19.92, 17.67, .61, .27}, {-20.12, 17.18, .44, 1.7},
}

// Keep the procedural brush as a low carpet where broad leaves take
// its place. The same random numbers still reach every later tree.
func understoryCover(x, z float32) float32 {
	if x < -22 || x > -17.5 || z < 9 || z > 18.5 {
		return 1
	}
	h := float32(1)
	for _, p := range guaimbeSites {
		dx, dz := p.x-x, p.z-z
		h = min(h, .22+.78*ease((dx*dx+dz*dz-.16)/1.14))
	}
	for _, p := range bromeliaSites {
		dx, dz := p.x-x, p.z-z
		h = min(h, .15+.85*ease((dx*dx+dz*dz-.03)/.68))
	}
	return h
}

func (s *harbor) loadUnderstory(r *render.Renderer) error {
	for _, plant := range []struct {
		name    string
		sites   []understorySite
		scatter vec
	}{
		{"guaimbe", guaimbeSites[:], vec{.14, .21, .063}},
		{"bromelia", bromeliaSites[:], vec{.19, .13, .042}},
		{"leque", beachFans, vec{.15, .2, .073}},
		{"clusia", beachClusia, vec{.13, .17, .048}},
		{"salsa", beachVines, vec{.18, .22, .078}},
	} {
		model, err := hillsideModel(r, plant.name, plant.scatter)
		if err != nil {
			return err
		}
		s.plantUnderstory(model, plant.sites)
		switch plant.name {
		case "guaimbe":
			s.plantUnderstory(model, beachGuaimbe)
		case "bromelia":
			s.plantUnderstory(model, beachBromeliads)
		}
	}
	if s.garden.maranta.mesh != 0 && s.garden.heliconia.mesh != 0 {
		s.plantUnderstory(s.garden.maranta, beachMaranta)
		s.plantUnderstory(s.garden.heliconia, beachHeliconia)
	}
	granite, err := hillsideModel(r, "granito", vec{})
	if err != nil {
		return err
	}
	s.placeGranite(granite)
	return nil
}

func hillsideModel(r *render.Renderer, name string, scatter vec) (treeModel, error) {
	m, err := cargoMesh(name)
	if err != nil {
		return treeModel{}, err
	}
	data, err := m.MeshData()
	if err != nil {
		return treeModel{}, err
	}
	data.Label = name
	mesh, err := r.CreateMesh(&data)
	if err != nil {
		return treeModel{}, err
	}
	maps, err := cargoMaps(name)
	if err != nil {
		return treeModel{}, err
	}
	tex, err := maps.Upload(r)
	if err != nil {
		return treeModel{}, err
	}
	desc := gfx.MaterialDesc{
		Label: name, Textures: tex,
		Params: gfx.MaterialParams{BaseColor: white.Vec4(1), NormalScale: .94, Roughness: 1, Metallic: 1, Scatter: scatter},
	}
	if scatter != (vec{}) {
		desc.DoubleSided = true
		desc.Surface = foliageExposure()
		desc.Wind = gfx.WindBend{Bend: .047}
	}
	if err := gardenFinish(r, &desc); err != nil {
		return treeModel{}, err
	}
	mat, err := r.CreateMaterial(&desc)
	if err != nil {
		return treeModel{}, err
	}
	return treeModel{mesh: mesh, material: mat, base: treeFoot(m), height: m.Bounds.Max[1] - m.Bounds.Min[1]}, nil
}

func (s *harbor) plantUnderstory(model treeModel, sites []understorySite) {
	for _, p := range sites {
		y := s.seabed(p.x, p.z)
		if y < .09 {
			continue
		}
		// Incline the plant by part of the local grade, keeping the cup
		// upright even on a steep bank. Rotate about the cut stem.
		dx := s.seabed(p.x-.18, p.z) - s.seabed(p.x+.18, p.z)
		dz := s.seabed(p.x, p.z-.18) - s.seabed(p.x, p.z+.18)
		lean := mgl32.QuatBetweenVectors(vec{0, 1, 0}, vec{dx, .795, dz}.Normalize()).Mat4()
		scale := p.height / model.height
		tr := mgl32.Translate3D(p.x, y-.175*p.height, p.z).Mul4(lean).
			Mul4(mgl32.HomogRotate3DY(p.heading)).
			Mul4(mgl32.Scale3D(scale, scale, scale)).
			Mul4(mgl32.Translate3D(-model.base[0], -model.base[1], -model.base[2]))
		tone := float32(math.Sin(float64(p.z*4.27 + p.x*1.79)))
		tint := vec{.91 + .17*tone, .96 + .058*tone, .88 - .11*tone}
		if p.z < 0 {
			// Open shade below the palms takes on the reflected sand light.
			tint = tint.Mul(1.21)
		}
		s.tropical = append(s.tropical, gfx.Instance{Mesh: model.mesh, Material: model.material, Transform: tr, Color: tint.Vec4(1)})
	}
}

// Individual blades soften the seams between the larger plant clumps
// and the cobbles. Use the neutral strip of the existing forest atlas.
// Three triangles bend each blade. No extra draw or plant material.
func (a shelf) verge(at func(vec) grove) {
	if a.acrossBay() {
		return
	}
	r := rand.New(rand.NewPCG(603, 188))
	// Shorter tufts in the pockets of soil between the outcrops.
	pockets := [...]float32{12.78, 12.99, 13.14, 14.69, 14.95, 15.29, 16.78, 17.04}
	const scattered = 344
	for i := range scattered + len(pockets)*8 {
		z := 10.7 + 7.22*r.Float32()
		x := -18.0 - 2.15*r.Float32() - max(0, 12.94-z)*.51
		y := a.heightAt(x, z)
		if i >= scattered {
			z = pockets[(i-scattered)/8] + .34*(r.Float32()-.5)
			x = -18.115 + .163*(z-14) - .23*r.Float32() - .27*max(0, 13.9-z)
			y = a.faceHeight(x, z)
		}
		if y < .063 || y > 1.19 {
			continue
		}
		root := vec{x, y - .035, z - coastZ}
		g := at(root)
		h := .118 + .192*r.Float32() + .068*coastNoise(x*1.67, z*2.11)
		green := blend(vec{.067, .17, .033}, vec{.32, .45, .080}, r.Float32())
		if i >= scattered {
			h = .074 + h*.39
			green = blend(green, vec{.49, .35, .083}, .42*r.Float32())
		}
		for range 10 {
			out := groveDir(2 * math.Pi * r.Float64())
			t := vec{-out[2], 0, out[0]}
			length := h * (.61 + .63*r.Float32())
			width := .0036 + .007*r.Float32()
			tilt := .27 + .81*r.Float32()
			p := root.Add(out.Mul(.055 * r.Float32()))
			base := uint32(len(g.mesh.Vertices) / gfx.MeshExtraVertexFloats)
			for _, uv := range [...][2]float32{{-1, 0}, {1, 0}, {-.71, .58}, {.71, .58}, {0, 1}} {
				u, v := uv[0], uv[1]
				q := p.Add(t.Mul(width * u)).Add(out.Mul(length * tilt * (.12*v + .74*v*v)))
				q[1] += length * v * (1 - .19*tilt*v)
				n := vec{0, .28 + tilt*v, 0}.Sub(out.Mul(.78)).Normalize()
				g.vertex(q, n, t, .72+u*.012, .008+.016*v, green.Mul(.22+v*(.91+.17*u)))
			}
			g.mesh.Indices = append(g.mesh.Indices, base, base+1, base+2, base+2, base+1, base+3, base+2, base+3, base+4)
		}
	}
}
