package game

import (
	"testing"

	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
	"github.com/trogonengine/trogon/graphics/render/backend/null"
)

func TestBeachImpact(t *testing.T) {
	s := harbor{enhanced: true}
	s.islands()
	for i, name := range []string{"laje", "recife"} {
		m, err := cargoMesh(name)
		if err != nil {
			t.Fatal(err)
		}
		id := gfx.MeshID(i + 1)
		dst := []*beachProp{&s.ledge, &s.reef}[i]
		*dst = beachProp{mesh: id, unit: beachBasis(m.Bounds)}
		s.bakeReef(id, m)
	}
	s.locateBreakers()
	if len(s.surf.lips) < 4 {
		t.Fatal("missing rocky rims")
	}
	basin, err := s.bayDepths()
	if err != nil {
		t.Fatal(err)
	}
	blocked := 0
	for _, cell := range basin.Snapshot() {
		if cell.Blocked[0] || cell.Blocked[1] {
			blocked++
		}
	}
	if blocked == 0 {
		t.Fatal("no sealed rock faces")
	}
	d := null.New(null.Config{})
	defer d.Close()
	r, err := render.New(d, render.Config{NoBackgroundPrewarm: true})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	cfg := s.oceanConfig()
	cfg.WindAngle = 1.2740903
	cfg.ReflectionSize = 0
	s.ocean, err = r.NewOcean(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer s.ocean.Close()
	field, err := s.ocean.Refract(basin)
	if err != nil {
		t.Fatal(err)
	}
	var p gfx.FramePacket
	var highest float32
	var peak, active int
	for i := range 180 {
		p.Reset()
		s.seconds = float32(i) / 30
		err = s.ocean.Append(&p, render.OceanFrame{Refraction: field, Center: vec{0, seaLevel, -34}, Seconds: float64(s.seconds), Bed: s.waveBed, BedRevision: 1})
		if err != nil {
			t.Fatal(err)
		}
		s.spray(&p, vec{11.53, .86, -29.15})
		if len(p.Billboards) > 0 {
			active++
		}
		peak = max(peak, len(p.Billboards))
		for _, b := range p.Billboards {
			if b.Position[0] > 10 && b.Position[0] < 15 {
				highest = max(highest, b.Position[1]+b.Up[1]*b.HalfSize[1]-seaLevel)
			}
		}
	}
	t.Logf("%d barrier cells, %d exposed rims, spray in %d/180 frames, peak %d sheets, highest over foreground reef %.3f m", blocked, len(s.surf.lips), active, peak, highest)
	if active == 0 || active == 180 || peak > maxSheets || highest < .08 || highest > .8 {
		t.Fatal("spray missing, excessive or continuous")
	}
	for i := range 60 {
		s.surf.advance(6+float32(i)/30, vec{11.53, .86, -29.15}, func(float32, float32) (float32, bool) { return seaLevel, true })
	}
	if len(s.surf.jets) > 0 {
		t.Fatal("still water emitted a splash")
	}
}
