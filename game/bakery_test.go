package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func TestMarketStock(t *testing.T) {
	var s harbor
	want := map[string]int{"broa": 1, "folhados": 1, "pao": 12, "pera": 32, "maca": 32, "abacaxi": 3, "uvas": 3, "bananas": 2}
	names := map[gfx.MeshID]string{}
	err := s.stock.load(func(m *assets.Mesh, p *cargoPiece) error {
		tris := m.IndexCount() / 3
		t.Log(p.name, tris, "triangles", len(m.LODs), "coarser levels")
		budget, edge := 8300, 512
		switch p.name {
		case "pera", "maca":
			budget, edge = 1000, 256
		case "pao":
			budget = 1200
		}
		if tris > budget || tris == 0 || (tris > 5000 && len(m.LODs) == 0) {
			t.Fatal("mesh budget", p.name)
		}
		maps, err := cargoMaps(p.name)
		if err != nil {
			return err
		}
		for _, tex := range []*gfx.TextureData{&maps.Color, &maps.Normal, &maps.Packed} {
			if int(tex.Width) != edge || tex.Width != tex.Height || tex.Width>>(len(tex.Mips)-1) != 1 {
				t.Fatal("texture budget", tex.Label)
			}
		}
		data, err := m.MeshData()
		if err != nil {
			return err
		}
		stride := data.Format.Floats()
		for i := 0; i < len(data.Vertices); i += stride {
			v := data.Vertices[i:]
			n, tan := vec(v[3:6]), vec(v[8:11])
			if !(mgl32.Abs(n.Len()-1) < .001 && mgl32.Abs(tan.Len()-1) < .001 && mgl32.Abs(n.Dot(tan)) < .001) {
				t.Fatal("surface basis", p.name, i, n, tan)
			}
		}
		lo := p.transform.Mul4x1(vec(m.Bounds.Min).Vec4(1)).Vec3()
		hi := p.transform.Mul4x1(vec(m.Bounds.Max).Vec4(1)).Vec3()
		switch p.name {
		case "pao":
			if mgl32.Abs(lo[1]+.28) > .001 || mgl32.Abs(hi[1]-.28) > .001 {
				t.Fatal("bread pivot", lo, hi)
			}
		case "pera", "maca":
			if mgl32.Abs(lo[1]+.94) > .001 || mgl32.Abs(max(hi[0]-lo[0], hi[2]-lo[2])-2) > .001 {
				t.Fatal("fruit fit", p.name, lo, hi)
			}
		case "broa", "folhados":
			if mgl32.Abs(lo[1]) > .001 || hi[0]-lo[0] > .69 || hi[2]-lo[2] > .536 {
				t.Fatal("basket exceeds counter", p.name, lo, hi)
			}
		}
		p.mesh = gfx.MeshID(len(names) + 1)
		p.material = gfx.MaterialID(p.mesh)
		names[p.mesh] = p.name
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	at := func(x, y, z float32) vec { return vec{-x, y, z} }
	s.bakery(at, mgl32.Ident4())
	s.parkBicycle()
	s.fruitStand(at)
	for _, obj := range s.objects {
		if name, ok := names[obj.Mesh]; ok {
			want[name]--
		}
	}
	for name, count := range want {
		if count != 0 {
			t.Fatal("unexpected stock count", name, count)
		}
	}
}
