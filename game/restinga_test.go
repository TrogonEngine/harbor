package game

import (
	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/contracts/texcodec"
	"testing"
)

func TestRestinga(t *testing.T) {
	var h, water harbor
	h.islands()
	for i, c := range []struct {
		name  string
		width uint32
		sites []coastalTree
	}{{"coqueiro", 2048, coconutSites[:]}, {"amendoeira", 1024, almondSites[:]}} {
		m, err := cargoMesh(c.name)
		if err != nil {
			t.Fatal(err)
		}
		data, err := m.MeshData()
		if err != nil {
			t.Fatal(err)
		}
		height := m.Bounds.Max[1] - m.Bounds.Min[1]
		depth := m.Bounds.Max[2] - m.Bounds.Min[2]
		if height <= 0 || depth/height < .47 || m.IndexCount()/3 > 7000 || len(data.LODs) < 3 || len(m.Meshlets) == 0 {
			t.Fatal(c.name, "flat or oversized tree, or missing levels", depth, height, m.IndexCount()/3, len(data.LODs))
		}
		last := len(data.Indices)
		var deviation float32
		for j, level := range data.LODs {
			if level.Error <= deviation || len(level.Indices) >= last || len(level.Indices)%3 != 0 {
				t.Fatal(c.name, j, "invalid LOD")
			}
			last, deviation = len(level.Indices), level.Error
		}
		tex, err := treeColor(c.name)
		if err != nil {
			t.Fatal(err)
		}
		if tex.Format != gfx.FormatBC7RGBAUnormSRGB || tex.Width != c.width || tex.Height != c.width || 1<<(len(tex.Mips)-1) != c.width {
			t.Fatal(c.name, "missing mip chain")
		}
		opaque, clear := 0, 0
		for j := 0; j < len(tex.Mips[0]); j += 16 * 17 {
			pixels, err := texcodec.DecodeBC7(tex.Mips[0][j : j+16])
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range pixels {
				if p[3] < 45 {
					clear++
				}
				if p[3] > 215 {
					opaque++
				}
			}
		}
		if min(opaque, clear) < 500 {
			t.Fatal(c.name, "missing cutout", opaque, clear)
		}
		tree := treeModel{mesh: gfx.MeshID(i + 2), material: gfx.MaterialID(i + 1), base: treeFoot(m), height: height}
		n := len(h.tropical)
		h.plantRestinga(tree, c.sites)
		water.plantRestinga(tree, c.sites)
		if len(h.tropical)-n != len(c.sites) || len(water.tropical) != 0 {
			t.Fatal(c.name, "wrong number of dry sites", len(h.tropical)-n)
		}
		for j, item := range h.tropical[n:] {
			p := c.sites[j]
			pos := item.Transform.Mul4x1(tree.base.Vec4(1)).Vec3()
			ground := vec{p.x, h.seabed(p.x, p.z) - .2, p.z}
			if pos.Sub(ground).Len() > .001 || item.Mesh != tree.mesh || item.Material != tree.material || ridgeCover(p.x, p.z) > .2 || mgl32.Abs(item.Transform.Col(1).Len()*height-p.height) > .001 {
				t.Fatal(c.name, j, "bad placement", pos, ground)
			}
		}
		t.Log(c.name, len(c.sites), "instances", m.IndexCount()/3, "to", last/3, "triangles", height, "m high", depth, "m deep")
	}
	if ridgeCover(18, 8) != 1 || ridgeCover(-25, -56) != 1 {
		t.Fatal("changed distant forest")
	}
	for _, name := range []string{"coqueiral", "amendoeira", "restinga"} {
		if err := h.selectView(name); err != nil {
			t.Fatal(err)
		}
		eye, forward := h.cameraPose()
		if eye[1] <= h.seabed(eye[0], eye[2]) || forward[0] > -.6 {
			t.Fatal(name, "underground or facing away")
		}
	}
}
