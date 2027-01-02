package game

import (
	"math"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func TestCoffeeWindow(t *testing.T) {
	var h harbor
	meshes := map[gfx.MeshID]*assets.Mesh{}
	items := map[gfx.MeshID]string{}
	budgets := map[string]int{"cafeteira": 9800, "moinho": 5200, "jarra": 6000, "bule": 4100}
	if err := h.loadCafe(func(m *assets.Mesh, p *cargoPiece) error {
		p.mesh = gfx.MeshID(len(meshes) + 1)
		p.material = gfx.MaterialID(10 + p.mesh)
		meshes[p.mesh], items[p.mesh] = m, p.name
		limit, ok := budgets[p.name]
		if !ok {
			return nil
		}
		t.Log(p.name, m.IndexCount()/3, "triangles", len(m.LODs), "coarser levels")
		if m.IndexCount()/3 > limit || len(m.LODs) == 0 {
			t.Fatal("mesh budget", p.name)
		}
		maps, err := cargoMaps(p.name)
		if err != nil {
			return err
		}
		edge := 512
		if p.name == "cafeteira" {
			edge = 1024
		}
		for _, tex := range []*gfx.TextureData{&maps.Color, &maps.Normal, &maps.Packed} {
			if int(tex.Width) != edge || tex.Width != tex.Height || tex.Width>>(len(tex.Mips)-1) != 1 {
				t.Fatal("texture budget", tex.Label)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(meshes) != 7 {
		t.Fatal("cafe upload count", len(meshes))
	}
	// An offset shop catches assumptions about the built-in stage.
	base := vec{-6.08, .145, 1.76}
	at := func(d, y, u float32) vec { return base.Add(vec{d, y, u}) }
	h.coffeeWindow(at, mgl32.HomogRotate3DY(math.Pi/2))
	if len(h.lights) != 1 || h.lights[0].Direction[0] >= 0 || h.lights[0].Direction[1] >= 0 {
		t.Fatal("window light")
	}
	counts := map[string]int{"cafeteira": 1, "moinho": 1, "bule": 1, "bica": 2, "nata": 2}
	var last [][2]float32
	for _, o := range h.objects {
		m := meshes[o.Mesh]
		if m == nil {
			continue
		}
		name := items[o.Mesh]
		counts[name]--
		if o.Material != gfx.MaterialID(10+o.Mesh) {
			t.Fatal("material", name)
		}
		bottom, lo, hi := float32(3), float32(3), float32(-3)
		for i := range int(m.VertexCount) {
			p := o.Transform.Mul4x1(vec(m.Position(i)).Vec4(1)).Vec3().Sub(base)
			if !(p[0] < -.129 && p[0] > -.671 && mgl32.Abs(p[2]-.64) < 1.14 && p[1] < 1.75) {
				t.Fatal("outside counter", name, p)
			}
			bottom, lo, hi = min(bottom, p[1]), min(lo, p[2]), max(hi, p[2])
		}
		want := float32(.816)
		if name == "nata" {
			want += .008
		}
		if mgl32.Abs(bottom-want) > .0001 {
			t.Fatal("support", name, bottom)
		}
		for _, r := range last {
			if r[0] < hi && r[1] > lo {
				t.Fatal("overlapping window props", name, lo, hi, r)
			}
		}
		last = append(last, [2]float32{lo, hi})
	}
	for k, n := range counts {
		if n != 0 {
			t.Fatal("wrong count", k, n)
		}
	}
	h.objects = nil
	h.cafe(at)
	vases := 0
	for _, o := range h.objects {
		if o.Mesh != h.posy.mesh {
			continue
		}
		vases++
		m := meshes[o.Mesh]
		bottom := float32(2)
		for i := range int(m.VertexCount) {
			p := o.Transform.Mul4x1(vec(m.Position(i)).Vec4(1)).Vec3().Sub(h.cafeBase)
			if p[0]*p[0]+p[2]*p[2] > .105*.105 {
				t.Fatal("flowers touch place settings", p)
			}
			bottom = min(bottom, p[1])
		}
		if mgl32.Abs(bottom-tableTop) > .0001 {
			t.Fatal("vase support", bottom)
		}
	}
	if vases != 1 {
		t.Fatal("missing centerpiece")
	}
	x, y, z := h.cafeBase[0], h.cafeBase[1]+tableTop, h.cafeBase[2]
	if r := h.cafeRain(x, z); r < y+.19 || r > y+h.posy.height+.001 {
		t.Fatal("rain misses flowers", r)
	}
	if r := h.cafeRain(x+.112, z); mgl32.Abs(r-y) > .0001 {
		t.Fatal("rain hits empty air", r)
	}
	if err := h.selectView("torra"); err != nil {
		t.Fatal(err)
	}
	var prev, start vec
	for i := 0; i <= 720; i++ {
		h.seconds = float32(i) / 60
		eye, dir := h.cameraPose()
		aim := eye.Add(dir).Sub(base)
		if eye[1] < y+h.posy.height+.1 || mgl32.Abs(aim[2]-.64) > .12 || mgl32.Abs(aim[0]+.404) > .001 {
			t.Fatal("camera lost boiler", i, eye, aim)
		}
		if i == 0 {
			start = eye
		} else if eye.Sub(prev).Len() > .008 {
			t.Fatal("camera jumped", i)
		}
		if i == 360 && eye.Sub(start).Len() < 1 {
			t.Fatal("static camera")
		}
		prev = eye
	}
	if !start.ApproxEqualThreshold(prev, .00001) {
		t.Fatal("camera loop")
	}
}
