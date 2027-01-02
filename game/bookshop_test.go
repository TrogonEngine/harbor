package game

import (
	"math"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func TestBookshop(t *testing.T) {
	var b bookDisplay
	meshes := map[gfx.MeshID]*assets.Mesh{}
	err := b.prepare(func(m *assets.Mesh, p *cargoPiece) error {
		p.mesh = gfx.MeshID(len(meshes) + 1)
		p.material = gfx.MaterialID(p.mesh + 10)
		meshes[p.mesh] = m
		if m.IndexCount()/3 > 12500 || len(m.LODs) < 1 {
			t.Fatalf("%s mesh budget or LODs", p.name)
		}
		t.Log(p.name, m.IndexCount()/3, "triangles", len(m.LODs), "coarser levels")
		set, err := cargoMaps(p.name)
		if err != nil {
			return err
		}
		for _, tex := range []*gfx.TextureData{&set.Color, &set.Packed, &set.Normal} {
			if tex.Width != 1024 || tex.Width != tex.Height || tex.Width>>(len(tex.Mips)-1) != 1 {
				t.Fatal("incomplete map", p.name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(meshes) != 3 {
		t.Fatal("expected one upload per bookshop model")
	}
	for side, sign := range []float32{-1, 1} {
		h := harbor{books: b}
		// Move the shop above the standard street to catch absolute placements.
		base := vec{6.28 * sign, .18, 3.51}
		at := func(depth, y, u float32) vec { return base.Add(vec{-sign * depth, y, u}) }
		h.bookshop(at, mgl32.HomogRotate3DY(-sign*math.Pi/2), side)
		if len(h.lights) != 1 || h.lights[0].Direction[0]*sign <= 0 || h.lights[0].Direction[1] >= 0 || h.lights[0].Type != gfx.LightRect {
			t.Fatal("window light misses shelf", side)
		}
		var left, right []float32
		for _, obj := range h.objects {
			m := meshes[obj.Mesh]
			if m == nil {
				continue
			}
			if obj.Material != gfx.MaterialID(obj.Mesh+10) {
				t.Fatal("wrong bookshop material")
			}
			lo, hi, bottom := float32(10), float32(-10), float32(10)
			for i := 0; i < int(m.VertexCount); i++ {
				v := obj.Transform.Mul4x1(vec(m.Position(i)).Vec4(1)).Vec3().Sub(base)
				depth, u := v[0]*sign, v[2]-.64
				if !(depth > .13 && depth < .669 && mgl32.Abs(u) < 1.14 && v[1] < 2.15) {
					t.Fatal("outside recessed window", side, obj.Mesh, v)
				}
				lo, hi, bottom = min(lo, u), max(hi, u), min(bottom, v[1])
			}
			supported := mgl32.Abs(bottom-displayShelf) < 1e-4
			for _, wood := range h.objects {
				if wood.Mesh != h.cube {
					continue
				}
				tr := wood.Transform
				u := tr[14] - base[2] - .64
				if lo >= u-tr[10] && hi <= u+tr[10] && mgl32.Abs(bottom-(tr[13]+tr[5]-base[1])) < 1e-4 {
					supported = true
				}
			}
			if !supported {
				t.Fatal("missing bookshop support", side, obj.Mesh, bottom, lo, hi)
			}
			for j := range left {
				if lo < right[j] && hi > left[j] {
					t.Fatal("overlapping display pieces", side, lo, hi)
				}
			}
			left, right = append(left, lo), append(right, hi)
		}
		if len(left) != 3 {
			t.Fatal("incomplete window", side)
		}
	}
}
