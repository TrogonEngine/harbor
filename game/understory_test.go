package game

import (
	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"math"
	"testing"
)

func TestUnderstory(t *testing.T) {
	var h, water harbor
	h.islands()
	for i, c := range []struct {
		name   string
		sites  []understorySite
		size   uint32
		levels int
	}{
		{"guaimbe", guaimbeSites[:], 1024, 11},
		{"bromelia", bromeliaSites[:], 512, 10},
	} {
		mesh, err := cargoMesh(c.name)
		if err != nil {
			t.Fatal(err)
		}
		if mesh.IndexCount()/3 > 3500 || len(mesh.Meshlets) == 0 {
			t.Fatal("missing clusters or oversized plant", c.name)
		}
		maps, err := cargoMaps(c.name)
		if err != nil {
			t.Fatal(err)
		}
		if maps.Color.Format != gfx.FormatBC7RGBAUnormSRGB || maps.Normal.Format != gfx.FormatBC5RGUnorm || maps.Packed.Format != gfx.FormatBC7RGBAUnorm {
			t.Fatal("wrong PBR formats", c.name)
		}
		for _, tex := range []gfx.TextureData{maps.Color, maps.Normal, maps.Packed} {
			if tex.Width != c.size || tex.Height != c.size || len(tex.Mips) != c.levels {
				t.Fatal("incomplete mip chain", tex.Label)
			}
		}
		m := treeModel{mesh: gfx.MeshID(i + 1), material: gfx.MaterialID(i + 1), base: treeFoot(mesh), height: mesh.Bounds.Max[1] - mesh.Bounds.Min[1]}
		start := len(h.tropical)
		h.plantUnderstory(m, c.sites)
		water.plantUnderstory(m, c.sites)
		for j, p := range c.sites {
			if h.seabed(p.x, p.z) < .09 {
				t.Errorf("site underwater in default stage %s %d %.4f", c.name, j, h.seabed(p.x, p.z))
			}
		}
		if len(h.tropical)-start != len(c.sites) {
			t.Fatalf("missing %s, got %d wanted %d", c.name, len(h.tropical)-start, len(c.sites))
		}
		for j, plant := range h.tropical[start:] {
			p := c.sites[j]
			root := plant.Transform.Mul4x1(m.base.Vec4(1)).Vec3()
			gap := h.seabed(p.x, p.z) - root[1]
			if mgl32.Abs(root[0]-p.x) > .001 || mgl32.Abs(root[2]-p.z) > .001 || gap <= 0 || gap > p.height*.18 || root[1] < seaLevel || plant.Transform.Col(1).Normalize()[1] < .84 {
				t.Fatal("plant out of place", c.name, p, root)
			}
			if mgl32.Abs(plant.Transform.Col(1).Len()*m.height-p.height) > .001 || plant.Mesh != m.mesh || plant.Material != m.material || understoryCover(p.x, p.z) > .23 {
				t.Fatal("wrong placement or coverage", c.name, p)
			}
		}
		t.Log(c.name, len(c.sites), "plants", mesh.IndexCount()/3, "triangles", m.base)
	}
	if len(water.tropical) > 0 || understoryCover(19, 14) != 1 {
		t.Fatal("changed unrelated terrain")
	}
	for _, name := range []string{"guaimbe", "bromelias", "submata"} {
		if err := h.selectView(name); err != nil {
			t.Fatal(err)
		}
		eye, aim := h.cameraPose()
		if eye[1] < h.seabed(eye[0], eye[2]) || aim[0] > -.5 {
			t.Fatal(name, "camera underground or facing away")
		}
	}
}

func TestDetailShoots(t *testing.T) {
	for _, name := range []string{"ramo", "folhas", "florada", "guaimbe", "bromelia", "silvestre"} {
		m, err := cargoMesh(name)
		if err != nil {
			t.Fatal(err)
		}
		data, err := m.MeshData()
		if err != nil {
			t.Fatal(err)
		}
		last := len(data.Indices)
		var deviation float32
		if len(data.LODs) < 3 {
			t.Fatal("missing distance levels", name)
		}
		for i, l := range data.LODs {
			if l.Error <= deviation || math.IsNaN(float64(l.Error)) || l.Error > .06 || len(l.Indices) == 0 || len(l.Indices)%3 != 0 || len(l.Indices) >= last {
				t.Fatal("invalid level", name, i)
			}
			last, deviation = len(l.Indices), l.Error
		}
		t.Log(name, len(data.Indices)/3, "to", last/3, "triangles", len(data.LODs), "distance levels")
	}
}

func TestFallenLeaves(t *testing.T) {
	fan, err := cargoMesh("folhas")
	if err != nil {
		t.Fatal(err)
	}
	src, err := fan.MeshData()
	if err != nil {
		t.Fatal(err)
	}
	blade := leafOutline(src)
	t.Log("leaf triangles", len(blade)/3)
	if len(blade) < 45 || len(blade) > 90 || len(blade)%3 != 0 {
		t.Fatal("missing or oversized UV island")
	}
	var h harbor
	h.islands()
	count := 0
	for _, a := range h.shelves {
		if a.acrossBay() || a.step > .3 {
			continue
		}
		m := gfx.MeshData{Format: gfx.MeshPosNormalUVTangentUV1Color}
		a.fallenLeaves(&m, blade)
		if len(m.Indices)%len(blade) != 0 || len(m.Indices)*m.Format.Floats() != len(m.Vertices) {
			t.Fatal("invalid leaf geometry")
		}
		count += len(m.Indices) / len(blade)
		for i, idx := range m.Indices {
			v := m.Vertices[i*m.Format.Floats():]
			n, tangent := vec(v[3:6]), vec(v[8:11])
			above := v[1] - a.faceHeight(v[0], v[2])
			if int(idx) != i || above < 0 || above > .04 || mgl32.Abs(n.Dot(tangent)) > .001 || mgl32.Abs(n.Len()-1) > .001 || mgl32.Abs(tangent.Len()-1) > .001 {
				t.Fatal("misplaced leaf", i, above)
			}
		}
	}
	if count < 50 || count > 185 {
		t.Fatal("wrong amount of litter", count)
	}
	t.Log(count, "fallen leaves")
}
