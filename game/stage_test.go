package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	harborstage "github.com/trogonengine/harbor/stage"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/gameplay"
)

func TestAuthoredHarbor(t *testing.T) {
	a := harborstage.Default()
	if err := a.Validate(); err != nil {
		t.Fatal(err)
	}
	s := stagedOptions(&a).scene()
	for i, want := range stations {
		if s.station(i).Sub(want).Len() > 1e-5 {
			t.Fatal(s.station(i), want)
		}
	}
	a.Shops[6][0] += .4
	a.Mooring[0] = -4
	a.Palms[0] = vec{-2, .103, 5}
	a.ReflectBuildings = true
	a.Cinematic = true
	a.Weather.Sky = "rain"
	a.Weather.WindSpeed = 0
	a.Hour = 12
	s = stagedOptions(&a).scene()
	s.lamp, s.jade, s.opal, s.cabin = 1, 2, 3, 4
	s.populate()
	s.bindGroups()
	if s.boats[0].x != -4 || s.wind().Velocity.Len() != 0 || s.windLoss() != 1 {
		t.Fatal("mooring or wind")
	}
	s.x, s.z = -2, 5
	s.move(0, 0)
	if s.x <= -1.3 || s.rainHeight(-2, 5) < 7 {
		t.Fatal("palm did not move with collision and shelter")
	}
	s.seconds = 6
	var p gfx.FramePacket
	if err := s.frame(&p, 320, 180, gfx.TargetOffscreen); err != nil {
		t.Fatal(err)
	}
	shot := a.Camera[1]
	shot.Eye[1] += streetLift(shot.Eye[0], shot.Eye[2], true)
	if p.Views[0].View != shot.View() || p.Environment.Climate.Rain <= 0 || !p.Instances[s.groups[6].first].ReflectInWater {
		t.Fatal("camera, rain or reflection missing")
	}
}

func TestHarborGroupGraph(t *testing.T) {
	a := harborstage.Default()
	a.Groups = []harborstage.Group{{Index: 1, Scale: white, Rotation: mgl32.QuatIdent(), Nodes: []gameplay.Node{{Op: gameplay.Interact, Next: 2}, {Op: gameplay.Move, Axis: 2, Value: .3, Next: 3}, {Op: gameplay.Light, Value: 2}}}}
	s := stagedOptions(&a).scene()
	s.populate()
	s.bindGroups()
	g := s.groups[1]
	s.lit = 1
	s.stepGroups(true)
	s.stepGroups(false)
	if s.frameErr != nil {
		t.Fatal(s.frameErr)
	}
	for range 2 {
		objects := append([]gfx.Instance(nil), s.objects...)
		lights := append([]gfx.Light(nil), s.lights...)
		s.drawGroups(objects, lights)
		if mgl32.Abs(objects[g.first].Transform[14]-s.objects[g.first].Transform[14]-.3) > 1e-5 || lights[g.light].Intensity != s.lights[g.light].Intensity*2 || mgl32.Abs(s.station(0)[2]-3.1) > 1e-5 {
			t.Fatal("mesh, trigger or fixture lost group transform")
		}
	}
}

func TestStagedPuddleQuality(t *testing.T) {
	a := harborstage.Default()
	a.Weather.Sky = "rain"
	s := stagedOptions(&a).scene()
	s.populate()
	s.bindGroups()
	var p gfx.FramePacket
	check := func(want float32) {
		t.Helper()
		p.Reset()
		if err := s.frame(&p, 320, 180, gfx.TargetOffscreen); err != nil {
			t.Fatal(err)
		}
		c := p.Environment.Climate
		if c.Puddles <= 0 || c.PuddleReflections != want {
			t.Fatalf("quality %q, puddles %v, reflection strength %v, want %v", a.Quality, c.Puddles, c.PuddleReflections, want)
		}
	}
	check(.88)
	a.PuddleReflections = .25
	check(.25)
	a.Quality = "low"
	check(0)
}

func TestStageRejectsInvalidInputs(t *testing.T) {
	for i, mutate := range []func(*harborstage.Stage){
		func(s *harborstage.Stage) { s.DaySeconds = 0 },
		func(s *harborstage.Stage) { s.Groups = []harborstage.Group{{Index: 22}} },
		func(s *harborstage.Stage) { s.ReflectionSize = 1 },
		func(s *harborstage.Stage) { s.PuddleReflections = 1.1 },
		func(s *harborstage.Stage) { s.Sculpt[0].Radius = 0 },
		func(s *harborstage.Stage) { s.Weather.Sky = "unknown" },
	} {
		s := harborstage.Default()
		mutate(&s)
		if s.Validate() == nil {
			t.Fatal(i)
		}
	}
}

func TestSternImpactsAreSingleUse(t *testing.T) {
	s := harbor{gpuRipples: true, seconds: 1}
	b := boatPose{velocity: mgl32.Vec2{2, 0}, center: vec{0, 0, -33}, along: vec{1, 0, 0}, across: vec{0, 0, 1}}
	hits := s.waterImpacts(b)
	if len(hits) != 2 || hits[0].Height <= 0 || hits[0].Position[1] >= hits[1].Position[1] {
		t.Fatal(hits)
	}
	if len(s.waterImpacts(b)) != 0 {
		t.Fatal("same interval added twice")
	}
	s.seconds += .125
	if len(s.waterImpacts(b)) != 2 {
		t.Fatal("next interval was missed")
	}
	s.seconds += .125
	b.velocity = mgl32.Vec2{}
	if len(s.waterImpacts(b)) != 0 {
		t.Fatal("stationary boat added impacts")
	}
}

func TestStageGraphicsAndCameras(t *testing.T) {
	s := harborstage.Default()
	s.AutoProxies, s.GI, s.Cinematic = true, true, true
	s.VRAMMiB = 512
	s.Quality = "low"
	opt := stagedOptions(&s)
	cfg := opt.graphics("", 8, true)
	if !cfg.DynamicGI.AutoProxies || cfg.DynamicGI.BurstProbeBudget <= cfg.DynamicGI.ProbeBudget || cfg.VRAMBudget != 512<<20 || cfg.ShadowSize >= 1280 || opt.scene().oceanConfig().ReflectionSize > 512 {
		t.Fatal("settings did not reach renderer")
	}
	if s.Sculpt[0].Height(-29, -60) != 0 {
		t.Fatal("unmodified brush changed terrain")
	}
	s.Sculpt[0].Center[1] = -3
	if s.Sculpt[0].Height(-29, -60) != -3 || s.Sculpt[0].Height(-20, -60) != 0 {
		t.Fatal("terrain brush centre or edge")
	}
}
