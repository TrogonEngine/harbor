package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	harborstage "github.com/trogonengine/harbor/stage"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render/resources/virtualtexture"
)

func TestQuayQuality(t *testing.T) {
	a := harborstage.Default()
	a.ReflectionSize = 1536
	for _, low := range []bool{false, true} {
		if low {
			a.Quality = "low"
		}
		opt := stagedOptions(&a)
		scene := opt.scene()
		cfg := opt.graphics("", 8, true)
		if cfg.TransparentShadows == low || scene.enhanced == low || !cfg.DynamicGI.Enabled {
			t.Fatal("quality did not propagate to the material and lighting settings", a.Quality)
		}
		c := scene.oceanConfig()
		if low && (c.Grid != 84 || c.ReflectionSize != 512) || !low && (c.Grid != 176 || c.ReflectionSize != 1536) {
			t.Fatal("ocean detail", c)
		}
	}
}

func TestRunoff(t *testing.T) {
	var p gfx.FramePacket
	s := harbor{dampStone: 7}
	s.quayDecals(&p)
	if len(p.Decals) != 0 {
		t.Fatal("dry stone under missing cargo")
	}
	s.cargo = []cargoPiece{{shipment: shipment{name: "catch", x: 2, z: -17}}}
	s.quayDecals(&p)
	if len(p.Decals) != 2 {
		t.Fatal("expected runoff below fish boxes")
	}
	for _, d := range p.Decals {
		if d.Transform.Col(2).Vec3().Normalize().Dot(vec{0, 1, 0}) < .999 || d.Material != 7 || d.Transform[13] > .01 {
			t.Fatal("projector must face paving", d)
		}
	}
	p.Reset()
	p.Environment.Climate.Wetness = .32
	s.quayDecals(&p)
	if len(p.Decals) != 12 {
		t.Fatal("expected damp margins in addition to fresh catch")
	}
	rgba := runoffPixels()
	for i := range 128 {
		for _, j := range []int{i, 127*128 + i, i * 128, i*128 + 127} {
			if rgba[j*4+3] != 0 {
				t.Fatal("projection seam on outer border", j)
			}
		}
	}
}

func TestTrikePageBudget(t *testing.T) {
	m, err := cargoMaps("trike")
	if err != nil {
		t.Fatal(err)
	}
	c, err := virtualtexture.FromMaterial(&m.Color, &m.Normal, &m.Packed, 128, 9, true)
	if err != nil {
		t.Fatal(err)
	}
	q := quayPages{cache: c}
	for _, distance := range []float32{24, 12, 6, 2, 21, 2} {
		level := q.pageLevel(mgl32.Vec3{0, 0, distance})
		stats, err := q.cache.Update(trikeRect, level, 64)
		if err != nil || stats.Pending != 0 || stats.Mip != level || stats.Resident > 81 {
			t.Fatalf("incomplete pages at %g m: %+v %v", distance, stats, err)
		}
		if distance == 2 && level != 0 || distance > 20 && level != 3 {
			t.Fatal("incorrect distance level", level)
		}
	}
}

func TestTrikeApproach(t *testing.T) {
	m, err := cargoMaps("trike")
	if err != nil {
		t.Fatal(err)
	}
	c, err := virtualtexture.FromMaterial(&m.Color, &m.Normal, &m.Packed, 128, 9, true)
	if err != nil {
		t.Fatal(err)
	}
	q := quayPages{cache: c}
	for _, level := range []int{3, 2, 3, 2} {
		stats, err := q.request(level, 0)
		if err != nil || stats.Mip != level || stats.Resident != 5 || stats.Loaded != 0 || stats.Pending != 0 {
			t.Fatalf("mip %d not ready without a page read: %+v %v", level, stats, err)
		}
		q.resident = stats.Resident
	}
}

func TestBayDepths(t *testing.T) {
	s := harbor{}
	a, err := s.bayDepths()
	if err != nil {
		t.Fatal(err)
	}
	data := a.Snapshot()
	if len(data) != 321*321 || mgl32.Abs(data[0].Bed+data[0].Depth-seaLevel) > .00001 {
		t.Fatal("inconsistent wave depth")
	}
}

func TestBounceGridClearsTheQuay(t *testing.T) {
	s := harbor{enhanced: true}
	s.buildBounceGeometry()
	v := s.quayLight
	if v == nil || v.Min[1] <= 0 || v.Min[1] >= .5 || v.Min[2] >= postZ || v.Max[2] <= startZ {
		t.Fatal("indirect light needs above-ground probes over the quay and stalls", v)
	}
	for _, q := range quayModels {
		if q.x < v.Min[0] || q.x > v.Max[0] || q.z < v.Min[2] || q.z > v.Max[2] {
			t.Fatal("outside lit volume", q.name)
		}
	}
	if err := s.Shutdown(nil); err != nil {
		t.Fatal(err)
	}
}
