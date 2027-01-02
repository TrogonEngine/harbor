package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func TestArchitecturalArt(t *testing.T) {
	for name, size := range map[string]vec{
		"gelosia": {1.116, 2.03, .233}, "jacaranda": {1.314, 2.455, .338}, "balcao": {1.561, 1.255, .738},
		"gradil": {2.176, .797, .065}, "pilastra": {.356, 2.473, .24}, "relogio": {.97, .97, .126},
	} {
		m, err := cargoMesh(name)
		if err != nil {
			t.Fatal(err)
		}
		mesh, err := m.MeshData()
		if err != nil {
			t.Fatal(err)
		}
		counts := []int{len(mesh.Indices) / 3}
		for _, level := range mesh.LODs {
			counts = append(counts, len(level.Indices)/3)
		}
		for i, n := range counts {
			if n <= 0 || (i > 0 && n >= counts[i-1]) {
				t.Fatal("invalid detail levels", name, counts)
			}
		}
		if counts[0] > 16000 || len(counts) != 4 || mesh.Format != gfx.MeshPosNormalUVTangent {
			t.Fatal("missing tangents, distance levels or triangle budget", name, counts)
		}
		maps, err := cargoMaps(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, tex := range []gfx.TextureData{maps.Color, maps.Packed, maps.Normal} {
			if tex.Width != 2048 || tex.Height != 2048 || len(tex.Mips) != 12 {
				t.Fatal("incomplete architectural map", tex.Label)
			}
		}
		p := fittedJoinery(name, m.Bounds)
		lo := p.transform.Mul4x1(vec(m.Bounds.Min).Vec4(1))
		hi := p.transform.Mul4x1(vec(m.Bounds.Max).Vec4(1))
		if mgl32.Abs(lo[2]) > .0001 || mgl32.Abs(lo[1]) > .0001 || mgl32.Abs(lo[0]+hi[0]) > .0001 || hi.Sub(lo).Vec3().Sub(size).Len() > .0001 {
			t.Fatal("joinery does not fit the wall bays", name, lo, hi)
		}
	}
}

func TestShopReturnGroups(t *testing.T) {
	var h harbor
	art := &h.town.art
	for i, p := range []*cargoPiece{&art.balcony, &art.shuttered, &art.door} {
		p.mesh = gfx.MeshID(i + 1)
		p.transform = mgl32.Ident4()
	}
	h.opal = 7
	h.populate()
	for slot, g := range h.groups[:10] {
		var fixtures, doors, windows, guards int
		for _, o := range h.objects[g.first:g.last] {
			switch o.Mesh {
			case art.balcony.mesh:
				guards++
			case art.shuttered.mesh:
				windows++
			case art.door.mesh:
				doors++
			}
			if o.Material == h.opal {
				fixtures++
			}
		}
		if slot%5 == 0 || slot%5 == 4 {
			if windows < 1 || guards < 1 || fixtures != 2 || ((slot == 4 || slot == 5) != (doors == 1)) {
				t.Fatal("incomplete corner group", slot, doors, windows, guards, fixtures)
			}
		} else if slot == 2 {
			if guards != 2 || doors+windows != 0 || fixtures != 1 {
				t.Fatal("missing paired balconies", slot, guards)
			}
		} else if guards+doors+windows > 0 || fixtures != 1 {
			t.Fatal("end wall placed on an adjoining shop", slot)
		}
	}
}
