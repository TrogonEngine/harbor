package game

import (
	"bytes"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/contracts/texcodec"
)

func TestTropicalTrees(t *testing.T) {
	var h harbor
	h.islands()
	var models [3]treeModel
	var gold []byte
	for i, name := range [...]string{"mangueira", "ipe", "ipe-rosa"} {
		tex, err := treeColor(name)
		if err != nil {
			t.Fatal(err)
		}
		size, levels := uint32(1024), 11
		if name == "mangueira" {
			size, levels = 2048, 12
		}
		if tex.Width != size || tex.Height != size || len(tex.Mips) != levels {
			t.Fatal("incomplete mip chain", name)
		}
		if i == int(goldenIpe) {
			gold = tex.Mips[0]
		}
		if i == int(pinkIpe) && bytes.Equal(gold, tex.Mips[0]) {
			t.Fatal("missing pink blossom variant")
		}
		clear, solid := 0, 0
		if tex.Format != gfx.FormatBC7RGBAUnormSRGB {
			t.Fatal("expected BC7 colour", tex.Format)
		}
		for j := 0; j < len(tex.Mips[0]); j += 16 {
			pixels, err := texcodec.DecodeBC7(tex.Mips[0][j : j+16])
			if err != nil {
				t.Fatal(err)
			}
			for _, pixel := range pixels {
				if pixel[3] < 40 {
					clear++
				}
				if pixel[3] > 214 {
					solid++
				}
			}
		}
		if clear < 10000 || solid < 100000 {
			t.Fatal("missing mask or foliage", name, clear, solid)
		}
		if i == int(pinkIpe) {
			models[i] = models[goldenIpe]
			models[i].material = 99
			continue
		}
		m, err := cargoMesh(name)
		if err != nil {
			t.Fatal(err)
		}
		if m.IndexCount()/3 > 10000 || m.VertexCount > 16000 || len(m.Meshlets) == 0 {
			t.Fatal("tree mesh exceeds budget or is missing meshlets", name)
		}
		t.Log(name, "vertices", m.VertexCount, "triangles", m.IndexCount()/3, "LODs", len(m.LODs), "bounds", m.Bounds)
		models[i] = treeModel{gfx.MeshID(i + 1), gfx.MaterialID(i + 1), treeFoot(m), m.Bounds.Max[1] - m.Bounds.Min[1]}
	}
	trees := h.plantTropicalTrees(models)
	if len(trees) != len(tropicalSites) {
		t.Fatal("missing trees", len(trees))
	}
	var counts [3]int
	for i, tree := range trees {
		site := tropicalSites[i]
		counts[site.species]++
		m := models[site.species]
		root := tree.Transform.Mul4x1(m.base.Vec4(1)).Vec3()
		if root.Sub(vec{site.x, h.seabed(site.x, site.z) - .205, site.z}).Len() > .001 || root[1] < seaLevel {
			t.Fatal("misplaced tree", site, root)
		}
		if mgl32.Abs(tree.Transform.Col(1).Len()*m.height-site.height) > .001 || tree.Mesh != m.mesh || tree.Material != m.material {
			t.Fatal("wrong size or species", site)
		}
	}
	t.Logf("mango trees %d, yellow ipês %d, pink ipês %d", counts[0], counts[1], counts[2])
	if min(counts[0], counts[1], counts[2]) == 0 {
		t.Fatal("absent tree species")
	}
	// A sculpted stage can put a site under water.
	if trees := (&harbor{}).plantTropicalTrees(models); len(trees) != 0 {
		t.Fatal("tree in open water")
	}
	for _, view := range []string{"mangueira", "mangas", "ipes"} {
		if err := h.selectView(view); err != nil {
			t.Fatal(err)
		}
	}
}
