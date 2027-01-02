package game

import (
	"bytes"
	"math"
	"testing"

	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func TestMangoAndIpeCrowns(t *testing.T) {
	d := crownDetails{crown: 4, fruit: 5, leaves: 6, flowers: 7, mango: 8, yellow: 9, pink: 10}
	for _, part := range []struct {
		name  string
		limit int
	}{
		{"copa", 8500}, {"ipe", 7000}, {"ramo", 6000}, {"folhas", 2100}, {"florada", 3400},
	} {
		src, err := cargoMesh(part.name)
		if err != nil {
			t.Fatal(err)
		}
		m, err := src.MeshData()
		if err != nil {
			t.Fatal(err)
		}
		tris := len(m.Indices) / 3
		if tris == 0 || tris > part.limit || m.Format != gfx.MeshPosNormalUVTangent || (tris >= 2048 && len(src.Meshlets) == 0) {
			t.Fatal("invalid crown mesh", part.name, tris, m.Format, len(src.Meshlets))
		}
		switch part.name {
		case "copa":
			d.fans = crownSites(m, 9, 7)
		case "ipe":
			d.blooms = crownSites(m, 8, 6)
		}
		t.Log(part.name, tris, "triangles", len(m.LODs), "additional levels")
	}
	if len(d.fans) < 32 || len(d.blooms) < 20 {
		t.Fatal("sparse canopy", len(d.fans), len(d.blooms))
	}
	t.Log(len(d.fans), "leaf groups,", len(d.blooms), "flower groups per ipê")
	for _, name := range []string{"ramo", "florada"} {
		maps, err := cargoMaps(name)
		if err != nil {
			t.Fatal(err)
		}
		size, levels := uint32(1024), 11
		if name == "florada" {
			size, levels = 512, 10
			pink, err := treeColor("florada-rosa")
			if err != nil {
				t.Fatal(err)
			}
			if pink.Width != size || len(pink.Mips) != levels || bytes.Equal(pink.Mips[0], maps.Color.Mips[0]) {
				t.Fatal("missing pink flower map")
			}
		}
		if maps.Normal.Format != gfx.FormatBC5RGUnorm || maps.Packed.Format != gfx.FormatBC7RGBAUnorm || maps.Color.Format != gfx.FormatBC7RGBAUnormSRGB {
			t.Fatal("invalid PBR formats", name)
		}
		for _, tex := range []gfx.TextureData{maps.Color, maps.Normal, maps.Packed} {
			if tex.Width != size || tex.Height != size || len(tex.Mips) != levels {
				t.Fatal("incomplete mip chain", name)
			}
		}
	}
	var h harbor
	h.islands()
	models := [3]treeModel{{mesh: 1, height: 6}, {mesh: 2, height: 6.4}, {mesh: 2, height: 6.4}}
	h.tropical = h.plantTropicalTrees(models)
	n := len(h.tropical)
	h.attachCrowns(d)
	if h.tropical[0].Mesh != d.crown || h.tropical[3].Mesh != models[0].mesh {
		t.Fatal("wrong mango crown")
	}
	counts := map[gfx.MaterialID]int{}
	for _, inst := range h.tropical[n:] {
		counts[inst.Material]++
		parent := map[gfx.MaterialID]int{d.mango: 0, d.yellow: 1, d.pink: 2}[inst.Material]
		p := h.tropical[parent].Transform.Inv().Mul4(inst.Transform).Col(3).Vec3()
		if math.IsNaN(float64(p.Len())) || p[1] < .65 || p[1] > 6.5 || p.Len() > 7.1 {
			t.Fatal("detached branch", p)
		}
	}
	if counts[d.mango] != len(d.fans)+6+7 || counts[d.yellow] != len(d.blooms) || counts[d.pink] != len(d.blooms) {
		t.Fatal("wrong branch counts", counts)
	}
	var empty harbor
	empty.attachCrowns(d)
	if len(empty.tropical) > 0 {
		t.Fatal("canopy over water")
	}
	for _, name := range []string{"florada", "cacho"} {
		if err := h.selectView(name); err != nil {
			t.Fatal(err)
		}
	}
}
