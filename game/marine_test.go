package game

import (
	"math"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	harborstage "github.com/trogonengine/harbor/stage"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func TestMarineWindows(t *testing.T) {
	var d marineDisplay
	meshes := map[gfx.MeshID]*assets.Mesh{}
	names := map[gfx.MeshID]string{}
	budgets := map[string]int{"escafandro": 10000, "flutuador": 5500, "moitao": 5000, "pargo": 7600}
	register := func(m *assets.Mesh, p *cargoPiece) {
		p.mesh = gfx.MeshID(10 + len(meshes))
		p.material = gfx.MaterialID(p.mesh + 10)
		meshes[p.mesh], names[p.mesh] = m, p.name
	}
	err := d.prepare(func(m *assets.Mesh, p *cargoPiece) error {
		register(m, p)
		if m.IndexCount()/3 > budgets[p.name] || len(m.LODs) == 0 {
			t.Fatal("mesh budget or missing LOD", p.name)
		}
		maps, err := cargoMaps(p.name)
		if err != nil {
			return err
		}
		edge := uint32(512)
		if p.name == "escafandro" || p.name == "pargo" {
			edge = 1024
		}
		for _, tex := range []*gfx.TextureData{&maps.Color, &maps.Normal, &maps.Packed} {
			if tex.Width != edge || tex.Height != edge || edge>>(len(tex.Mips)-1) != 1 {
				t.Fatal("incomplete texture", p.name, tex.Width, len(tex.Mips))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(meshes) != 4 {
		t.Fatal("expected four new meshes")
	}
	for _, q := range quayModels {
		if q.name != "crabs" && q.name != "scale" {
			continue
		}
		m, err := cargoMesh(q.name)
		if err != nil {
			t.Fatal(err)
		}
		p := q.fit(m.Bounds)
		register(m, &p)
		d.share(p, m)
	}
	for _, sign := range []float32{-1, 1} {
		h := harbor{marine: d}
		base := vec{6.5 * sign, .25, 2.1}
		at := func(depth, y, u float32) vec { return base.Add(vec{-sign * depth, y, u}) }
		h.marineWindow(at, mgl32.HomogRotate3DY(-sign*math.Pi/2), sign > 0)
		if len(h.lights) != 1 || h.lights[0].Type != gfx.LightRect || h.lights[0].Direction[0]*sign <= 0 {
			t.Fatal("light facing away", sign)
		}
		var intervals [][2]float32
		for _, o := range h.objects {
			m := meshes[o.Mesh]
			if m == nil {
				continue
			}
			name := names[o.Mesh]
			if o.Material != gfx.MaterialID(o.Mesh+10) {
				t.Fatal("wrong shared material", name)
			}
			lo, hi := vec{100, 100, 100}, vec{-100, -100, -100}
			for i := 0; i < int(m.VertexCount); i++ {
				v := o.Transform.Mul4x1(vec(m.Position(i)).Vec4(1)).Vec3().Sub(base)
				v = vec{v[0] * sign, v[1] - displayShelf, v[2] - .64}
				for j := range v {
					lo[j] = min(lo[j], v[j])
					hi[j] = max(hi[j], v[j])
				}
			}
			t.Logf("%s min %.4f max %.4f", name, lo, hi)
			if lo[0] < .129 || hi[0] > .671 || lo[2] < -1.14 || hi[2] > 1.14 || hi[1] > .94 {
				t.Error("outside worktop", name)
			}
			for _, r := range intervals {
				if r[0] < hi[2] && lo[2] < r[1] {
					t.Error("overlapping stock", name)
				}
			}
			intervals = append(intervals, [2]float32{lo[2], hi[2]})
			support := map[string]float32{"moitao": .083, "escafandro": .106, "scale": .143}[name]
			if mgl32.Abs(lo[1]-support) > .001 {
				t.Error("not resting on its support", name, lo[1], support)
			}
		}
		if len(intervals) != 3 {
			t.Fatal("missing display piece", sign)
		}
	}
}

func TestMarineCamera(t *testing.T) {
	stage := harborstage.Default()
	var h harbor
	delta := vec{.31, .484, -.26}
	for _, slot := range []int{4, 8} {
		stage.Shops[slot] = vec(stage.Shops[slot]).Add(delta)
	}
	for _, name := range []string{"armazem", "mergulho", "peixaria", "pargos", "sapateiras", "balanca", "pescado"} {
		h.stage = nil
		if err := h.selectView(name); err != nil {
			t.Fatal(err)
		}
		eye, dir := h.cameraPose()
		h.stage = &stage
		moved, aim := h.cameraPose()
		if moved.Sub(eye).Sub(delta).Len() > .0001 || dir.Sub(aim).Len() > .0001 {
			t.Fatal("camera failed to follow edited shop", name)
		}
	}
	h.camera = viewpoints["mergulho"]
	start, _ := h.cameraPose()
	prev := start
	for i := 1; i <= 480; i++ {
		h.seconds = float32(i) / 60
		eye, dir := h.cameraPose()
		if eye.Sub(prev).Len() > .008 || dir[0] >= 0 || math.IsNaN(float64(dir.Len())) {
			t.Fatal("discontinuous helmet orbit", i)
		}
		if i == 120 && eye.Sub(start).Len() < .42 {
			t.Fatal("stationary camera")
		}
		prev = eye
	}
	if prev.Sub(start).Len() > .0001 {
		t.Fatal("orbit did not close")
	}
}

func TestFishmongerLoop(t *testing.T) {
	h := harbor{camera: viewpoints["pescado"]}
	start, aim := h.cameraPose()
	prev := start
	for i := 1; i <= 720; i++ {
		h.seconds = float32(i) / 60
		eye, dir := h.cameraPose()
		if eye.Sub(prev).Len() > .013 || dir[0] < .5 || math.IsNaN(float64(dir.Len())) {
			t.Fatal("discontinuous fishmonger view", i, eye, dir)
		}
		target := eye.Add(dir)
		if i == 180 && target[2] > -8 || i == 540 && target[2] < -6.7 || i == 360 && eye[0] < 5.5 {
			t.Fatal("missed tray or dial", i, eye, target)
		}
		if i == 720 && (eye.Sub(start).Len() > .0001 || dir.Sub(aim).Len() > .0001) {
			t.Fatal("fishmonger loop did not close")
		}
		prev = eye
	}
}
