package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func hillsideTestModel(t *testing.T, name string) treeModel {
	t.Helper()
	m, err := cargoMesh(name)
	if err != nil {
		t.Fatal(err)
	}
	if m.IndexCount()/3 > 5200 || len(m.Meshlets) == 0 || len(m.LODs) == 0 {
		t.Fatal(name, "missing clusters, LODs or oversized mesh", m.IndexCount()/3, len(m.Meshlets), len(m.LODs))
	}
	maps, err := cargoMaps(name)
	if err != nil {
		t.Fatal(err)
	}
	for _, tex := range []gfx.TextureData{maps.Color, maps.Normal, maps.Packed} {
		if tex.Width != 1024 || tex.Height != 1024 || len(tex.Mips) != 11 {
			t.Fatal(tex.Label, "incomplete mip chain")
		}
	}
	t.Log(name, m.IndexCount()/3, "triangles", len(m.LODs), "coarser levels")
	return treeModel{mesh: 44, material: 55, base: treeFoot(m), height: m.Bounds.Max[1] - m.Bounds.Min[1]}
}

func TestEpiphyte(t *testing.T) {
	if err := mangoSurface().Validate(); err != nil {
		t.Fatal(err)
	}
	orchid := hillsideTestModel(t, "silvestre")
	var h harbor
	h.islands()
	mango, err := cargoMesh("mangueira")
	if err != nil {
		t.Fatal(err)
	}
	h.tropical = h.plantTropicalTrees([3]treeModel{{base: treeFoot(mango), height: mango.Bounds.Max[1] - mango.Bounds.Min[1]}, {height: 6}, {height: 6}})
	d := crownDetails{orchid: orchid}
	h.attachCrowns(d)
	if err := h.selectView("epifita"); err != nil {
		t.Fatal(err)
	}
	eye, aim := h.cameraPose()
	count := 0
	for _, item := range h.tropical {
		if item.Mesh != orchid.mesh {
			continue
		}
		count++
		root := item.Transform.Mul4x1(orchid.base.Vec4(1)).Vec3()
		local := h.tropical[0].Transform.Inv().Mul4x1(root.Vec4(1)).Vec3()
		if local.Sub(vec{-.04, 1.67, .82}).Len() > .10 || item.Material != orchid.material {
			t.Fatal("orchid detached from fork", local)
		}
		flower := root.Add(item.Transform.Col(1).Vec3().Mul(.86 * orchid.height))
		if aim.Normalize().Dot(flower.Sub(eye).Normalize()) < .965 || eye[1] < h.seabed(eye[0], eye[2]) {
			t.Fatal("flower out of view", flower)
		}
	}
	if count != 1 {
		t.Fatal("orchid count", count)
	}
	var flooded harbor
	flooded.attachCrowns(d)
	if len(flooded.tropical) != 0 {
		t.Fatal("floating orchids")
	}
}

func TestGranite(t *testing.T) {
	stone := hillsideTestModel(t, "granito")
	var h, water harbor
	h.islands()
	h.placeGranite(stone)
	water.placeGranite(stone)
	if len(water.tropical) != 0 || len(h.tropical) != len(graniteSites) {
		t.Fatal("wrong site count", len(h.tropical))
	}
	for i, item := range h.tropical {
		p := graniteSites[i]
		foot := item.Transform.Mul4x1(stone.base.Vec4(1)).Vec3()
		buried := h.seabed(p.x, p.z) - foot[1]
		if mgl32.Abs(foot[0]-p.x) > .001 || mgl32.Abs(foot[2]-p.z) > .001 || buried < .03 || buried >= .72*p.height || item.Mesh != stone.mesh {
			t.Fatal("floating or buried block", i, foot, buried)
		}
	}
	for z := float32(13.6); z < 16.9; z += .04 {
		for x := float32(-17.84) + .163*(z-14); x <= -17; x += .05 {
			if h.seabed(x, z) > 0 {
				t.Fatal("soil on pavement", x, z)
			}
		}
	}
	if err := h.selectView("pedras"); err != nil {
		t.Fatal(err)
	}
	eye, aim := h.cameraPose()
	if eye[1] < h.seabed(eye[0], eye[2]) || aim[0] > -.7 || aim[1] >= 0 {
		t.Fatal("bank out of view")
	}
}
