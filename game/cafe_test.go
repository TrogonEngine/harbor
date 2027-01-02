package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func TestCafeSetting(t *testing.T) {
	h := harbor{saucer: 9}
	at := func(x, y, z float32) vec { return vec{-5.81 + x, y, 2 + z} }
	for i, item := range []struct {
		name         string
		piece        *cargoPiece
		size         float32
		budget, edge int
	}{
		{"marujo", &h.marujo, .78, 9000, 1024},
		{"bica", &h.bica, .162, 4500, 512},
		{"nata", &h.nata, .103, 4000, 512},
	} {
		mesh, err := cargoMesh(item.name)
		if err != nil {
			t.Fatal(err)
		}
		data, err := mesh.MeshData()
		if err != nil {
			t.Fatal(err)
		}
		if len(data.Indices) == 0 || len(data.Indices)/3 > item.budget || len(data.LODs) < 1 {
			t.Fatal(item.name, "unexpected geometry", len(data.Indices)/3, len(data.LODs))
		}
		t.Log(item.name, len(data.Indices)/3, "triangles", len(data.LODs), "coarser levels")
		maps, err := cargoMaps(item.name)
		if err != nil {
			t.Fatal(err)
		}
		for _, tex := range []*gfx.TextureData{&maps.Color, &maps.Packed, &maps.Normal} {
			if int(tex.Width) != item.edge || tex.Height != tex.Width || tex.Width>>(len(tex.Mips)-1) != 1 {
				t.Fatal("bad texture dimensions or mips", tex.Label)
			}
		}
		*item.piece = shipment{name: item.name, size: item.size, tint: white}.fit(mesh.Bounds)
		item.piece.mesh = gfx.MeshID(i + 1)
	}
	h.cafe(at)
	counts := [4]int{}
	for _, o := range h.objects {
		if o.Mesh == 0 || o.Mesh == h.saucer {
			continue
		}
		counts[o.Mesh]++
		item := []cargoPiece{{}, h.marujo, h.bica, h.nata}[o.Mesh]
		mesh, err := cargoMesh(item.name)
		if err != nil {
			t.Fatal(err)
		}
		minY := float32(10)
		for i := range int(mesh.VertexCount) {
			pt := o.Transform.Mul4x1(vec(mesh.Position(i)).Vec4(1)).Vec3()
			minY = min(pt[1], minY)
			if o.Mesh == h.marujo.mesh {
				if pt[0] > -walkHalf-walkRadius || pt[0] < -5.8 || pt[2] < 3.1 || pt[2] > 3.79 {
					t.Fatal("dog outside the space between chair and pot", pt)
				}
			} else {
				v := pt.Sub(h.cafeBase)
				if r := (mgl32.Vec2{v[0], v[2]}); r.Len() > .352 || r.Len() < .072 {
					t.Fatal("breakfast outside table or touching vase", pt)
				}
			}
		}
		base := float32(.103)
		if o.Mesh != h.marujo.mesh {
			base += tableTop
		}
		if o.Mesh == h.nata.mesh {
			base += .008
		}
		if mgl32.Abs(minY-base) > .0001 {
			t.Fatal(item.name, "incorrect support", minY, base)
		}
	}
	if counts != [4]int{0, 1, 2, 2} {
		t.Fatal("cafe settings", counts)
	}
	for _, pt := range []vec{h.cafeBase.Add(dogOffset), h.cafeBase.Add(vec{.099, 0, .20}), h.cafeBase.Add(vec{-.10, 0, .194})} {
		if h.rainHeight(pt[0], pt[2]) <= pt[1]+.1 {
			t.Fatal("rain missed", pt)
		}
	}
	if h.rainHeight(-walkHalf, 3.4) > walkLevel(3.4, false)+.11 {
		t.Fatal("cafe shelters the walkway")
	}
	plate := dessertPlate()
	if len(plate.LODs) != 1 || len(plate.LODs[0].Indices)*4 >= len(plate.Indices) {
		t.Fatal("plate detail not reduced")
	}
}
