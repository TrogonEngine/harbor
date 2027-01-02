package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func TestLemonTree(t *testing.T) {
	h := harbor{}
	err := h.lemon.prepare(func(m *assets.Mesh, p *cargoPiece) error {
		t.Log(m.VertexCount, "vertices", m.IndexCount()/3, "triangles", len(m.LODs), "coarser levels")
		if m.IndexCount()/3 > 11500 || m.VertexCount > 10000 || len(m.LODs) == 0 {
			t.Fatal("tree mesh budget")
		}
		set, err := cargoMaps(p.name)
		if err != nil {
			return err
		}
		for _, tex := range []*gfx.TextureData{&set.Color, &set.Normal, &set.Packed} {
			if tex.Width != 1024 || tex.Height != 1024 || tex.Width>>(len(tex.Mips)-1) != 1 {
				t.Fatal("incomplete texture", tex.Label)
			}
		}
		data, err := m.MeshData()
		if err != nil {
			return err
		}
		before := p.transform
		rootLemonTree(&data, p)
		minY, maxY := float32(10), float32(-10)
		for i := range int(m.VertexCount) {
			k := i * data.Format.Floats()
			pos := vec(data.Vertices[k : k+3])
			world := p.transform.Mul4x1(pos.Vec4(1))
			if world.Sub(before.Mul4x1(vec(m.Position(i)).Vec4(1))).Len() > .00001 {
				t.Fatal("wind pivot moved mesh", i)
			}
			if world[1] < .48 && (pos[1] > 0 || world[0] > -walkHalf-walkRadius) {
				t.Fatal("pot moves or blocks passage", world)
			}
			minY, maxY = min(minY, world[1]), max(maxY, world[1])
		}
		t.Logf("vertical extent %.3f to %.3f m", minY, maxY)
		if mgl32.Abs(minY) > .001 || mgl32.Abs(maxY-lemonHeight) > .001 {
			t.Fatal("tree scale or ground contact")
		}
		p.mesh, p.material = 134, 213
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if h.lemon.rain(lemonX, lemonZ) < .4 || h.lemon.rain(lemonX+1.1, lemonZ) != 0 {
		t.Fatal("bad rain coverage")
	}
	h.inland()
	count := 0
	for _, obj := range h.objects {
		if obj.Mesh == h.lemon.mesh {
			count++
		}
	}
	if count != 1 {
		t.Fatal("tree count", count)
	}
}
