package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func TestGardenModels(t *testing.T) {
	for _, name := range []string{"faial", "barro", "bastao", "anturio", "maranta"} {
		m, err := cargoMesh(name)
		if err != nil {
			t.Fatal(err)
		}
		data, err := m.MeshData()
		if err != nil {
			t.Fatal(err)
		}
		levels := []int{len(data.Indices) / 3}
		for _, lod := range data.LODs {
			if len(lod.Indices)%3 != 0 || len(lod.Indices) == 0 || len(lod.Indices)/3 >= levels[len(levels)-1] {
				t.Fatal("invalid LOD", name)
			}
			levels = append(levels, len(lod.Indices)/3)
		}
		t.Log(name, levels, "base", treeFoot(m))
		if data.Format != gfx.MeshPosNormalUVTangent || len(data.Meshlets) == 0 || len(levels) < 2 || levels[0] > 7500 || mgl32.Abs(m.Bounds.Min[1]) > .0001 {
			t.Error(name, "bad origin or missing levels", levels)
		}
		set, err := cargoMaps(name)
		if err != nil {
			t.Fatal(err)
		}
		if set.Color.Format != gfx.FormatBC7RGBAUnormSRGB || set.Normal.Format != gfx.FormatBC5RGUnorm || set.Packed.Format != gfx.FormatBC7RGBAUnorm {
			t.Error(name, "wrong texture formats")
		}
		edge := uint32(1024)
		if name == "faial" {
			edge = 2048
		}
		for _, tex := range []gfx.TextureData{set.Color, set.Normal, set.Packed} {
			if tex.Width != edge || tex.Height != edge || edge>>(len(tex.Mips)-1) != 1 {
				t.Fatal(name, "invalid mip chain", tex.Label)
			}
		}
	}
	for _, name := range []string{"bastao", "anturio", "maranta", "ramo"} {
		tex, err := quayTexture(name + "-leaf")
		if err != nil || tex.Format != gfx.FormatBC7RGBAUnorm || len(tex.Mips) != 11 {
			t.Error("missing linear thickness map", name, err)
		}
	}
}

func TestGardenArrangement(t *testing.T) {
	h := harbor{enhanced: true, dry: true}
	g := &h.garden
	g.contact = 21
	for i, item := range []struct {
		name string
		dst  *treeModel
	}{
		{"faial", &g.faience}, {"barro", &g.earth}, {"bastao", &g.heliconia}, {"anturio", &g.anthurium}, {"maranta", &g.maranta},
	} {
		m, err := cargoMesh(item.name)
		if err != nil {
			t.Fatal(err)
		}
		*item.dst = treeModel{mesh: gfx.MeshID(i + 10), material: gfx.MaterialID(i + 11), base: treeFoot(m), height: m.Bounds.Max[1] - m.Bounds.Min[1]}
	}
	h.populate()
	n, decks := 0, 0
	for i, o := range h.objects {
		if o.Mesh != g.faience.mesh && o.Mesh != g.earth.mesh {
			continue
		}
		n++
		if o.MotionID != 0 || i+1 >= len(h.objects) || h.objects[i+1].MotionID == 0 {
			t.Fatal("planter is not stationary or stem is rigid", i)
		}
		if o.Transform[13] > highStreet+1 {
			decks++
		}
		if o.Transform[14] > approachZ && o.Transform[14] < stairZ {
			radius := o.Transform.Col(0).Vec3().Len() * .24
			if mgl32.Abs(o.Transform[12])-radius < stairClearance+walkRadius || o.Transform[14]-radius < approachZ+walkRadius {
				t.Fatal("blocked walking path", o.Transform.Col(3))
			}
		}
		if o.Mesh == g.faience.mesh {
			// Compare the root at the base of the stems with the bounds of the soil.
			foliage := h.objects[i+1]
			model := g.anthurium
			if foliage.Mesh == g.heliconia.mesh {
				model = g.heliconia
			} else if foliage.Mesh == g.maranta.mesh {
				model = g.maranta
			}
			soil := o.Transform.Mul4x1(vec{0, .35 * .92, 0}.Vec4(1)).Vec3()
			root := foliage.Transform.Mul4x1(model.base.Vec4(1)).Vec3()
			if root[1] >= soil[1] || root.Sub(soil).Len() > .035 {
				t.Error("plant not seated in soil", root, soil)
			}
		}
	}
	if decks != 2 || len(g.patches) != 8 || n < 10 {
		t.Error("missing pots or contact shadows", n, decks, len(g.patches))
	}
	t.Log("pots", n, "raised", decks, "contact patches", len(g.patches))
	for _, name := range []string{"jardim", "heliconia", "anturio", "faial", "maranta"} {
		if err := h.selectView(name); err != nil {
			t.Fatal(err)
		}
		_, f := h.cameraPose()
		lens := h.gardenLens(f)
		if name != "jardim" && (lens.DefocusPixels <= 0 || lens.FocusDistance < .6) {
			t.Error("missing focus", name)
		}
	}
	h.camera = viewpoint{}
	if h.gardenLens(vec{}).DefocusPixels != 0 {
		t.Error("walk camera inherited defocus")
	}
}
