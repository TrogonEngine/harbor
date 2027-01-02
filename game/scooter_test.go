package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	harborstage "github.com/trogonengine/harbor/stage"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func TestParkedScooter(t *testing.T) {
	st := harborstage.Default()
	h := harbor{stage: &st}
	uploaded := 0
	var tyres [2]bool
	err := h.prepareScooter(func(m *assets.Mesh, p *cargoPiece) error {
		uploaded++
		p.mesh = gfx.MeshID(uploaded)
		p.material = gfx.MaterialID(uploaded + 10)
		t.Log(p.name, m.IndexCount()/3, "triangles", len(m.LODs), "coarser levels")
		limit := map[string]int{"scooter": 15000, "helmet": 6200, "valise": 4000}[p.name]
		if m.IndexCount()/3 > limit || len(m.LODs) == 0 {
			t.Fatal("mesh budget", p.name)
		}
		set, err := cargoMaps(p.name)
		if err != nil {
			return err
		}
		for _, tex := range []*gfx.TextureData{&set.Color, &set.Normal, &set.Packed} {
			if tex.Width != tex.Height || tex.Width > 1024 || tex.Width < 512 || tex.Width>>(len(tex.Mips)-1) != 1 {
				t.Fatal("texture budget", tex.Label)
			}
		}
		low := float32(10)
		for i := range int(m.VertexCount) {
			v := p.transform.Mul4x1(vec(m.Position(i)).Vec4(1))
			low = min(low, v[1])
			if v[0] < 2.55+walkRadius || v[0] > walkHalf-walkRadius {
				t.Fatal("blocked passage", p.name, v)
			}
			if p.name == "scooter" && v[1] < .105 {
				if u := p.local(v[0], v[2])[0]; u < -.45 {
					tyres[0] = true
				} else if u > .45 {
					tyres[1] = true
				}
			}
		}
		if p.name != "scooter" && (low < .938 || low > .965) {
			t.Fatal("accessory misses the seat", p.name, low)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	h.parkScooter()
	if len(h.objects) != 3 || !tyres[0] || !tyres[1] {
		t.Fatal("missing scooter, luggage or wheel contact", tyres, len(h.objects))
	}
	for _, q := range []struct{ u, v, lo, hi float32 }{
		{.13, seatAxis, 1.21, 1.30}, {.49, seatAxis, 1.05, 1.14}, {-.16, seatAxis, .35, .55}, {.8, -.3, 0, .11},
	} {
		p := &h.scooter.body
		x, z := scooterX+q.u*p.cos+q.v*p.sin, scooterZ-q.u*p.sin+q.v*p.cos
		if y := h.rainHeight(x, z) - walkLevel(scooterZ, false); y < q.lo || y > q.hi {
			t.Fatal("rain shelter", q, y)
		}
	}
	for name, route := range routes {
		for i := 0; i <= route.ticks; i++ {
			v := route.pose(float32(i) / float32(route.ticks))
			x, z := h.scooter.body.slide(v.x, v.z)
			if x != v.x || z != v.z {
				t.Fatal(name, "crosses scooter", i)
			}
		}
	}
	for _, x := range []float32{2.55, walkHalf} {
		h.x, h.z = x, -6
		for range 76 {
			h.move(0, -.05)
		}
		if h.x != x || h.z > -9.7 {
			t.Fatal("cannot pass scooter", x, h.x, h.z)
		}
	}
	for _, side := range []float32{-1, 1} {
		h.x, h.z = scooterX+side*.8, scooterZ
		for range 18 {
			h.move(-side*.054, 0)
		}
		p := &h.scooter.body
		if d := p.distance(p.local(h.x, h.z)).Len(); mgl32.Abs(d-walkRadius) > .001 {
			t.Fatal("contact", side, d)
		}
	}
	st.Palms[7] = vec{scooterX, .103, scooterZ}
	other := harbor{stage: &st}
	if err := other.prepareScooter(func(*assets.Mesh, *cargoPiece) error { t.Fatal("uploaded hidden scooter"); return nil }); err != nil {
		t.Fatal(err)
	}
	other.parkScooter()
	if len(other.objects) > 0 || other.scooter.rain(scooterX, scooterZ) > 0 {
		t.Fatal("bike remained in planter")
	}
}
