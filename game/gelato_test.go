package game

import (
	"math"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	harborstage "github.com/trogonengine/harbor/stage"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/contracts/weather"
)

func TestGelatoCart(t *testing.T) {
	st := harborstage.Default()
	h := harbor{stage: &st}
	count := 0
	err := h.loadGelato(func(m *assets.Mesh, p *cargoPiece) error {
		count++
		p.mesh = gfx.MeshID(count)
		p.material = gfx.MaterialID(count + 10)
		t.Log(p.name, m.VertexCount, "vertices", m.IndexCount()/3, "triangles", len(m.LODs), "coarser levels")
		if m.IndexCount()/3 > map[string]int{"gelados": 11000, "casquinhas": 4500, "taca": 5400}[p.name] || len(m.LODs) == 0 {
			t.Fatal("mesh budget", p.name)
		}
		dim := uint32(512)
		base := float32(servingY)
		if p.name == "gelados" {
			dim = 1024
			base = -.005
		}
		set, err := cargoMaps(p.name)
		if err != nil {
			return err
		}
		for _, tex := range []*gfx.TextureData{&set.Color, &set.Normal, &set.Packed} {
			if tex.Width != dim || tex.Height != dim || dim>>(len(tex.Mips)-1) != 1 {
				t.Fatal("texture budget", p.name, tex.Label, tex.Width, len(tex.Mips))
			}
		}
		minY := float32(10)
		for i := range int(m.VertexCount) {
			v := p.transform.Mul4x1(vec(m.Position(i)).Vec4(1)).Vec3()
			if v[2] <= walkEnd || v[0] > -1.9 || pavementHeight(v[0], v[2]) != highStreet {
				t.Fatal("cart leaves square", p.name, v)
			}
			minY = min(minY, v[1])
			if p.name != "gelados" && v[1] < servingY+.015 {
				local := h.gelato.body.local(v[0], v[2])
				if mgl32.Abs(local[0]+.056) > .684 || mgl32.Abs(local[1]-.264) > .103 {
					t.Fatal("foot outside serving board", p.name, local)
				}
			}
		}
		if mgl32.Abs(minY-base) > .001 {
			t.Fatal("support", p.name, minY)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	h.parkGelato()
	if count != 3 || len(h.objects) != 9 || len(h.lights) != 1 {
		t.Fatal("incomplete cart", count, len(h.objects), len(h.lights))
	}
	c := &h.gelato
	for _, side := range []float32{-1, 1} {
		h.x, h.z = cartX+side*.86*c.body.sin, cartZ+side*.86*c.body.cos
		for range 18 {
			h.move(-side*.05*c.body.sin, -side*.05*c.body.cos)
		}
		if d := c.body.distance(c.body.local(h.x, h.z)).Len(); mgl32.Abs(d-walkRadius) > .001 {
			t.Fatal("contact", side, d)
		}
	}
	for name, route := range routes {
		for i := 0; i <= route.ticks; i++ {
			v := route.pose(float32(i) / float32(route.ticks))
			if x, z := c.body.slide(v.x, v.z); x != v.x || z != v.z {
				t.Fatal(name, "crosses cart", i)
			}
		}
	}
	for i := range parasolPanels {
		for _, r := range []float32{0, .33, .87} {
			p := cartFrame().Mul4x1(canopyPoint(i, .5, r).Vec4(1))
			if y := h.rainHeight(p[0], p[2]); mgl32.Abs(p[1]+highStreet-y) > .001 {
				t.Fatal("rain shelter", i, r, y, p[1])
			}
		}
	}
	if c.rain(cartX+1.49, cartZ) != 0 {
		t.Fatal("shelter extends past canopy")
	}
	original := h.objects[c.fabricIndex].Transform
	c.breeze(h.objects, weather.Wind{Velocity: mgl32.Vec2{4, 2}, Seconds: 5})
	next := h.objects[c.fabricIndex].Transform
	delta := func(v vec) float32 { return next.Mul4x1(v.Vec4(1)).Sub(original.Mul4x1(v.Vec4(1))).Len() }
	edge := canopyPoint(4, .5, 1)
	if delta(edge) > .00001 || delta(edge.Sub(vec{0, .203, 0})) < .00001 {
		t.Fatal("hem should move only along the free edge")
	}
	st.Palms[0] = vec{cartX, 0, cartZ}
	other := harbor{stage: &st}
	if err := other.loadGelato(func(*assets.Mesh, *cargoPiece) error { t.Fatal("cart overlaps a relocated palm"); return nil }); err != nil {
		t.Fatal(err)
	}
	other.parkGelato()
	if len(other.objects) > 0 || len(other.lights) > 0 || other.gelato.rain(cartX, cartZ) > 0 {
		t.Fatal("phantom cart")
	}
}

func TestGelatoDetail(t *testing.T) {
	for _, m := range []*gfx.MeshData{gelatoCanvas(false), gelatoCanvas(true), gelatoLights(), gelatoBrass(), gelatoTray()} {
		if len(m.LODs) != 1 || len(m.LODs[0].Indices) >= len(m.Indices) || m.LODs[0].Error <= 0 {
			t.Fatal("missing coarse level", m.Label)
		}
		t.Log(m.Label, len(m.Indices)/3, len(m.LODs[0].Indices)/3)
		for _, x := range m.Vertices {
			if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
				t.Fatal("invalid vertex", m.Label)
			}
		}
		for _, indices := range [][]uint32{m.Indices, m.LODs[0].Indices} {
			if len(indices) == 0 || len(indices)%3 != 0 {
				t.Fatal("invalid triangles", m.Label)
			}
			for _, i := range indices {
				if int(i) >= len(m.Vertices)/m.Format.Floats() {
					t.Fatal("invalid index", m.Label, i)
				}
			}
		}
	}
}
func TestGelatoTour(t *testing.T) {
	h := harbor{camera: viewpoints["verao"]}
	start, look := h.gelatoCamera()
	prev, dir := start, look.Normalize()
	for i := 1; i <= 720; i++ {
		h.seconds = float32(i) / 60
		eye, fwd := h.gelatoCamera()
		local := cartFrame().Inv().Mul4x1(eye.Vec4(1))
		if local[2] < .53 || local[1] < 1.3 || local[1] > 1.62 || eye.Sub(prev).Len() > .025 || fwd.Normalize().Dot(dir) < .998 {
			t.Fatal("tour clearance or discontinuity", i, local)
		}
		prev, dir = eye, fwd.Normalize()
	}
	if start.Sub(prev).Len() > .0001 || look.Normalize().Sub(dir).Len() > .0001 {
		t.Fatal("tour does not loop")
	}
}

func TestGelatoSignPerspective(t *testing.T) {
	h := harbor{}
	h.gelato.body.mesh = 1
	h.gelato.sign = 23
	h.parkGelato()
	var panel mgl32.Mat4
	for _, item := range h.objects {
		if item.Material == h.gelato.sign {
			panel = item.Transform
		}
	}
	if panel == (mgl32.Mat4{}) {
		t.Fatal("no enamel sign")
	}
	for _, name := range []string{"ferragens", "gelados", "largo"} {
		h.camera = viewpoints[name]
		eye, dir := h.cameraPose()
		_, view := h.cameraView(eye, dir)
		screen := gfx.PerspectiveReverseZ(.96, 1920.0/1080, .07).Mul4(view).Mul4(panel)
		project := func(x, y float32) mgl32.Vec2 {
			v := screen.Mul4x1(vec{x, y, 0}.Vec4(1))
			if v[3] <= 0 || mgl32.Abs(v[0]) > v[3] || mgl32.Abs(v[1]) > v[3] {
				t.Fatal(name, "clipped sign", v)
			}
			return mgl32.Vec2{960 * v[0] / v[3], 540 * v[1] / v[3]}
		}
		l, r := project(-1, 1).Sub(project(-1, -1)).Len(), project(1, 1).Sub(project(1, -1)).Len()
		t.Logf("%s sign heights %.2f and %.2f px", name, l, r)
		if name == "ferragens" {
			w := project(1, 1).Sub(project(-1, 1)).Len()
			if top := project(1, 1).Sub(project(-1, 1)); mgl32.Abs(top[1]) > .1 {
				t.Fatal("sign not level", top)
			}
			if mgl32.Abs(l-r) > .1 || mgl32.Abs(w/l-1024.0/320) > .001 {
				t.Fatal("skew in face-on view", l, r, w)
			}
		}
		if name == "gelados" && max(l, r)/min(l, r) > 1.08 {
			t.Fatal("excessive foreshortening", l, r)
		}
	}
}
