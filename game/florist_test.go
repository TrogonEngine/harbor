package game

import (
	"math"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	harborstage "github.com/trogonengine/harbor/stage"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func TestFloristBench(t *testing.T) {
	s := harbor{}
	b := &s.flowerStand
	var uploads int
	err := b.prepare(func(m *assets.Mesh, p *cargoPiece) error {
		uploads++
		p.mesh = gfx.MeshID(uploads)
		p.material = gfx.MaterialID(uploads + 10)
		edge, budget := 512, 5000
		switch p.name {
		case "girassois":
			edge, budget = 1024, 11000
		case "margaridas":
			budget = 7500
		case "peonias":
			budget = 9500
			b.petals = 98
			petals := peonyPetals()
			if len(petals.Indices) == 0 || len(petals.Indices)/3 > 6800 || len(petals.LODs) != 1 || len(petals.LODs[0].Indices)*4 != len(petals.Indices) {
				t.Fatal("unexpected peony detail budget")
			}
			t.Log("peony petals", len(petals.Indices)/3, "triangles", len(petals.LODs[0].Indices)/3, "at distance")
			for i := 0; i < len(petals.Vertices); i += petals.Format.Floats() {
				v := petals.Vertices[i:]
				if !(v[1] > .15 && v[1] < .412 && mgl32.Abs(vec(v[3:6]).Len()-1) < .001) {
					t.Fatal("bad peony vertex", i, v[:6])
				}
			}
		case "hortensia":
			edge, budget = 1024, 13000
			data, err := m.MeshData()
			if err != nil {
				return err
			}
			if data.Format != gfx.MeshPosNormalUVTangent {
				t.Fatal("unexpected source vertex layout")
			}
			tintHydrangea(&data)
			florets := hydrangeaFlorets(&data)
			if len(florets.Indices) == 0 || len(florets.LODs) != 1 || len(florets.LODs[0].Indices)*4 != len(florets.Indices) {
				t.Fatal("florets missing or bad lower detail mesh")
			}
			t.Log("florets", len(florets.Indices)/3, "triangles", len(florets.LODs[0].Indices)/3, "at distance")
			b.florets = 99
			for k := 0; k < len(florets.Vertices); k += florets.Format.Floats() {
				v := florets.Vertices[k:]
				if !(v[1] > .23 && v[1] < .48 && mgl32.Abs(vec(v[3:6]).Len()-1) < .0001) {
					t.Fatal("bad floret vertex", k)
				}
			}
			if len(data.Vertices) != int(m.VertexCount)*data.Format.Floats() {
				t.Fatal("lost hydrangea vertices")
			}
			for k := 0; k < len(data.Vertices); k += data.Format.Floats() {
				v := data.Vertices[k:]
				if v[1] < .2 && vec(v[14:17]) != white {
					t.Fatal("glaze was tinted")
				}
				if v[1] > .32 && v[16] <= v[14] {
					t.Fatal("missing blue tint")
				}
			}
		}
		if m.IndexCount()/3 > budget || len(m.LODs) < 1 {
			t.Fatal(p.name, "mesh budget or LODs")
		}
		t.Log(p.name, m.IndexCount()/3, "triangles", len(m.LODs), "coarser levels")
		set, err := cargoMaps(p.name)
		if err != nil {
			return err
		}
		for _, tex := range []*gfx.TextureData{&set.Color, &set.Packed, &set.Normal} {
			if int(tex.Width) != edge || tex.Width != tex.Height || tex.Width>>(len(tex.Mips)-1) != 1 {
				t.Fatal("bad mips", p.name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	at := func(x, y, z float32) vec { return vec{-5.88 + x, y, -8 + z} }
	s.flowers(at)
	count := 0
	var onBench, onGround [][2]float32
	var pot, sepals, pail, petals mgl32.Mat4
	for _, obj := range s.objects {
		if obj.Mesh == 0 {
			continue
		}
		if obj.Mesh == b.petals {
			petals = obj.Transform
			continue
		}
		if obj.Mesh == b.florets {
			sepals = obj.Transform
			continue
		}
		p := b.pieces[obj.Mesh-1]
		if p.name == "peonias" {
			pail = obj.Transform
		}
		if p.name == "hortensia" {
			pot = obj.Transform
		}
		if obj.Material != p.material {
			t.Fatal("wrong material", p.name)
		}
		count++
		mesh, err := cargoMesh(p.name)
		if err != nil {
			t.Fatal(err)
		}
		support, intervals := float32(0), &onBench
		if p.name == "peonias" || p.name == "margaridas" {
			support, intervals = flowerPaving-benchTop, &onGround
		}
		low, high := vec{10, 10, 10}, vec{-10, -10, -10}
		for i := range int(mesh.VertexCount) {
			v := obj.Transform.Mul4x1(vec(mesh.Position(i)).Vec4(1)).Vec3()
			if v[0] > -walkHalf-walkRadius || v[0] < -5.81 || v[2] < -8.52 {
				t.Fatal(p.name, "outside display", v)
			}
			v = v.Sub(b.origin)
			v[1] -= support
			for j := range 3 {
				low[j] = min(low[j], v[j])
				high[j] = max(high[j], v[j])
			}
			if intervals == &onGround {
				if v[0] < .26 {
					t.Fatal(p.name, "touches bench", v)
				}
				continue
			}
			if v[1] < .004 && (mgl32.Abs(v[0]) > .249 || mgl32.Abs(v[2]) > .935) {
				t.Fatal(p.name, "base off slats", v)
			}
		}
		t.Logf("%s bounds %.3f to %.3f", p.name, low, high)
		for _, other := range *intervals {
			if low[2] < other[1] && high[2] > other[0] {
				t.Error("overlapping arrangements", p.name, low[2], high[2], other)
			}
		}
		*intervals = append(*intervals, [2]float32{low[2], high[2]})
		if mgl32.Abs(low[1]) > .0001 {
			t.Fatal(p.name, "not resting on support", low)
		}
	}
	if petals != pail || pail == (mgl32.Mat4{}) {
		t.Fatal("detached peony flowers")
	}
	if sepals != pot || pot == (mgl32.Mat4{}) {
		t.Fatal("detached florets")
	}
	if count != 5 || uploads != count {
		t.Fatal("expected five props", count, uploads)
	}
	for _, q := range []struct{ dx, dz, lo, hi float32 }{
		{0, 0, .46, .72}, {0, -.71, .19, .42}, {0, .69, .47, .72}, {0, -.82, 0, .42},
		{frontRow, .683, .025, .22}, {frontRow, .21, -.131, .05},
	} {
		h := s.rainHeight(b.origin[0]+q.dx, b.origin[2]+q.dz) - benchTop - walkLevel(b.origin[2], false)
		if h < q.lo || h > q.hi {
			t.Fatal("rain missed display", q, h)
		}
	}
	if b.rain(b.origin[0]+frontRow, b.origin[2]-.31) != 0 {
		t.Fatal("dry spot in front of watering can")
	}
	if b.rain(-walkHalf, -7.42) != 0 {
		t.Fatal("sheltered the walking route")
	}
}

func TestFloristCamera(t *testing.T) {
	stage := harborstage.Default()
	delta := vec{.3, .35, -.22}
	stage.Shops[3] = vec(stage.Shops[3]).Add(delta)
	for _, name := range []string{"flowers", "buques", "girassois", "cesto", "hortensia", "regador"} {
		var s harbor
		if err := s.selectView(name); err != nil {
			t.Fatal(err)
		}
		eye, aim := s.cameraPose()
		s.stage = &stage
		moved, dir := s.cameraPose()
		if moved.Sub(eye).Sub(delta).Len() > .0001 || aim.Sub(dir).Len() > .0001 {
			t.Fatal("florist camera did not follow shop", name)
		}
	}
	h := harbor{camera: viewpoints["buques"]}
	start, dir := h.cameraPose()
	last := start
	for i := 1; i <= 600; i++ {
		h.seconds = float32(i) / 60
		p, d := h.cameraPose()
		if p.Sub(last).Len() > .009 || math.IsNaN(float64(d.Len())) || d[0] >= 0 || p[0] < -4.45 {
			t.Fatal("bad camera path", i, p, d)
		}
		if i == 300 && p[1]-start[1] < .55 {
			t.Fatal("missing rise to the sunflowers")
		}
		if i == 600 && (p.Sub(start).Len() > .0001 || d.Sub(dir).Len() > .0001) {
			t.Fatal("open camera loop")
		}
		last = p
	}
}
