package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
)

// Only the three trees beside the promenade need individual leaves,
// fruit and flowers. All instances use the same buffers and textures.
type crownDetails struct {
	crown, fruit, leaves, flowers gfx.MeshID
	mango, yellow, pink           gfx.MaterialID
	fans, blooms                  []vec
	orchid                        treeModel
}

func (s *harbor) loadCrownDetails(r *render.Renderer, ipe gfx.MeshData) error {
	if len(s.tropical) == 0 {
		return nil
	}
	var d crownDetails
	var fan gfx.MeshData
	for _, item := range [...]struct {
		name string
		id   *gfx.MeshID
	}{
		{"copa", &d.crown}, {"ramo", &d.fruit}, {"folhas", &d.leaves}, {"florada", &d.flowers},
	} {
		src, err := cargoMesh(item.name)
		if err != nil {
			return err
		}
		data, err := src.MeshData()
		if err != nil {
			return err
		}
		data.Label = item.name
		if item.name == "folhas" {
			fan = data
		}
		if item.name == "copa" {
			d.fans = crownSites(data, 9, 7)
		}
		*item.id, err = r.CreateMesh(&data)
		if err != nil {
			return err
		}
	}
	d.blooms = crownSites(ipe, 8, 6)
	for _, name := range [...]string{"ramo", "florada"} {
		maps, err := cargoMaps(name)
		if err != nil {
			return err
		}
		tex, err := maps.Upload(r)
		if err != nil {
			return err
		}
		desc := gfx.MaterialDesc{
			Label: name, DoubleSided: true, Textures: tex, Surface: foliageExposure(),
			Wind:   gfx.WindBend{Bend: .066},
			Params: gfx.MaterialParams{BaseColor: white.Vec4(1), NormalScale: .83, Roughness: 1, Metallic: 1, Scatter: vec{.10, .17, .046}},
		}
		if name == "ramo" {
			if err := s.loadLitter(r, fan, tex); err != nil {
				return err
			}
			if s.enhanced {
				if err := leafOptics(r, &desc, vec{.26, .41, .104}); err != nil {
					return err
				}
			}
			d.mango, err = r.CreateMaterial(&desc)
			if err != nil {
				return err
			}
			continue
		}
		desc.Params.Scatter = vec{.28, .18, .09}
		d.yellow, err = r.CreateMaterial(&desc)
		if err != nil {
			return err
		}
		recolored, err := treeColor("florada-rosa")
		if err != nil {
			return err
		}
		desc.Label = "florada-rosa"
		desc.Textures.BaseColor, err = r.UploadTexture(&recolored)
		if err != nil {
			return err
		}
		desc.Params.Scatter = vec{.24, .11, .16}
		d.pink, err = r.CreateMaterial(&desc)
		if err != nil {
			return err
		}
	}
	orchid, err := hillsideModel(r, "silvestre", vec{.19, .12, .14})
	if err != nil {
		return err
	}
	d.orchid = orchid
	s.attachCrowns(d)
	return nil
}

func (s *harbor) attachCrowns(d crownDetails) {
	// Mirror the dry-site filter in plantTropicalTrees. The editor can
	// flood a single site without affecting the next tree's attachments.
	index := 0
	for _, site := range tropicalSites[:3] {
		if s.seabed(site.x, site.z) < .35 {
			continue
		}
		tree := s.tropical[index].Transform
		switch site.species {
		case mangoTree:
			s.tropical[index].Mesh = d.crown
			s.mangoBranches(tree, d)
			if d.orchid.height > 0 {
				s.attachOrchid(tree, d.orchid)
			}
		case goldenIpe, pinkIpe:
			material := d.yellow
			if site.species == pinkIpe {
				material = d.pink
			}
			s.ipeBranches(tree, d.blooms, d.flowers, material, uint64(site.species))
		}
		index++
	}
}

// The outer eighth of the atlas contains only sprays. Choose their
// most exposed points on the side of the tree facing the footpath (+Z).
func crownSites(m gfx.MeshData, cols, rows int) []vec {
	bins := make([]vec, cols*rows)
	// Anchor shoots at the centre of each spray.
	// The two corners on its diagonal differ in both atlas coordinates.
	stride := m.Format.Floats()
	for i, idx := range m.Indices {
		a := m.Vertices[int(idx)*stride:]
		if a[6] != .875 {
			continue
		}
		b := m.Vertices[int(m.Indices[i-i%3+(i+1)%3])*stride:]
		if b[6] != 1 || a[7] == b[7] {
			continue
		}
		v := vec(a[:3]).Add(vec(b[:3])).Mul(.5)
		if v[1] < 1.66 {
			continue
		}
		col := min(cols-1, max(0, int((v[0]+3.3)*float32(cols)/6.6)))
		row := min(rows-1, int((v[1]-1.66)*float32(rows)/4.67))
		best := &bins[col*rows+row]
		if best[1] == 0 || v[2] > best[2] {
			*best = v
		}
	}
	sites := bins[:0]
	for _, p := range bins {
		if p[1] > 0 {
			sites = append(sites, p)
		}
	}
	return sites
}

// Place each fruiting twig at its fork, keeping the fruit below the
// leaf fan. Coordinates are in the original 6 m tree's frame.
func (s *harbor) mangoBranches(tree mgl32.Mat4, details crownDetails) {
	material := details.mango
	add := func(mesh gfx.MeshID, p vec, size, heading, tilt float32, tint vec) {
		scale := size / 4
		m := tree.Mul4(mgl32.Translate3D(p[0], p[1], p[2])).
			Mul4(mgl32.HomogRotate3DY(heading)).
			Mul4(mgl32.HomogRotate3DZ(tilt)).
			Mul4(mgl32.Scale3D(scale, scale, scale)).
			Mul4(mgl32.Translate3D(.2, -3.32, -.18))
		s.tropical = append(s.tropical, gfx.Instance{Mesh: mesh, Material: material, Transform: m, Color: tint.Vec4(1)})
	}
	for _, b := range [...]struct {
		at                vec
		length, yaw, tilt float32
		tint              vec
	}{
		{vec{-2.52, 3.04, .21}, .83, -.52, -.1, vec{.88, .92, .77}},
		{vec{-1.69, 2.15, -.28}, .76, .82, .10, vec{.81, .97, .87}},
		{vec{-.95, 3.93, 1.21}, .85, -.22, .16, vec{.94, .92, .82}},
		{vec{.94, 1.96, .74}, .81, .16, .09, vec{1, 1, 1}},
		{vec{1.48, 3.28, -.18}, .78, -1.04, -.25, vec{.76, .94, .72}},
		{vec{2.65, 2.81, .51}, .79, .68, .105, vec{1, .81, .71}},
		{vec{2.07, 2.29, .074}, .65, -1.33, -.22, vec{.86, .92, .77}},
	} {
		add(details.fruit, b.at, b.length, b.yaw, b.tilt, b.tint)
	}
	// The low forks are visible from both the plaza and the fruit view.
	// Angle the shoots away from the hanging fruit, following each limb.
	add(details.leaves, vec{1.41, 1.91, .55}, .82, -.41, -.18, vec{.89, .98, .85})
	add(details.leaves, vec{1.65, 1.77, .47}, .79, .63, .12, white)
	add(details.leaves, vec{1.23, 1.78, .48}, .61, .45, .16, white.Mul(.78))
	add(details.leaves, vec{.58, 2.27, .86}, .83, -.53, .095, white.Mul(.87))
	add(details.leaves, vec{2.01, 2.51, .13}, .89, .16, .28, white.Mul(.89))
	add(details.leaves, vec{1.77, 2.35, .29}, .8, -1.04, -.18, white.Mul(.93))

	// Reuse the twelve separate leaves on the rest of the crown.
	rng := rand.New(rand.NewPCG(39, 57))
	for _, p := range details.fans {
		p[2] -= .035
		size := .79 + .56*rng.Float32()
		angle := rng.Float32() * 2 * math.Pi
		add(details.leaves, p, size, angle, (rng.Float32()-.5)*.78, white.Mul(.76+.49*rng.Float32()))
	}
}

// The stem of the flower spray starts at the bottom of the 60 cm GLB.
// Bury its base and let its trumpets fan out toward the light.
func (s *harbor) ipeBranches(tree mgl32.Mat4, sites []vec, mesh gfx.MeshID, material gfx.MaterialID, seed uint64) {
	rng := rand.New(rand.NewPCG(77, seed))
	for _, p := range sites {
		scale := .69 + .45*rng.Float32()
		m := tree.Mul4(mgl32.Translate3D(p[0], p[1]-.05, p[2]-.07)).
			Mul4(mgl32.HomogRotate3DY((rng.Float32() - .5) * 1.68)).
			Mul4(mgl32.HomogRotate3DX(.56 + .96*rng.Float32())).
			Mul4(mgl32.HomogRotate3DY(rng.Float32() * 2 * math.Pi)).
			Mul4(mgl32.Scale3D(scale, scale, scale))
		s.tropical = append(s.tropical, gfx.Instance{Mesh: mesh, Material: material, Transform: m, Color: white.Mul(.72 + .38*rng.Float32()).Vec4(1)})
	}
}
