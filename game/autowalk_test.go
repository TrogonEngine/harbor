package game

import (
	"math"
	"testing"

	"github.com/trogonengine/trogon/foundation/core"
	"github.com/trogonengine/trogon/foundation/core/contracts/platform"
	"github.com/trogonengine/trogon/graphics/render/scene/surfaces"
)

func TestAutoWalk(t *testing.T) {
	for view, ticks := range map[string]int{"lane": 720, "market": 1080, "ferns": 360, "ascent": 840, "delivery": 600, "postcard": 420, "sobrados": 840, "galerias": 720, "subida": 840, "orla": 720, "pegadas": 480} {
		t.Run(view, func(t *testing.T) {
			var h harbor
			var in core.InputSnapshot
			h.streetPalm(1, palmRows[0], 7, 1)
			if err := h.startWalk(view); err != nil {
				t.Fatal(err)
			}
			touched := false
			for i := range ticks {
				want := routes[view].pose(float32(i) / float32(ticks))
				if h.auto.pose == nil || (viewpoint{h.x, h.z, h.yaw, h.tilt}) != want {
					t.Fatal("live walk diverged from capture", i)
				}
				// Fractional presentation must leave progress, shop triggers
				// and the fixed player pose alone.
				lit := h.lit
				if h.auto.sample(.5) != routes[view].pose((float32(i)+.5)/float32(ticks)) ||
					h.lit != lit || h.auto.tick != i || h.x != want.x || h.z != want.z {
					t.Fatal("bad intermediate pose", i)
				}
				for _, z := range palmRows {
					if math.Hypot(math.Abs(float64(h.x))-palmX, float64(h.z-z)) < clearance-.00001 {
						t.Fatal("walk passed through planter", i)
					}
				}
				h.walk(&in)
				for _, plant := range h.stems {
					touched = touched || plant.bend != (surfaces.StemBend{})
				}
			}
			end := routes[view].pose(1)
			if h.auto.pose != nil || h.z != end.z || h.x != end.x {
				t.Fatal("walk did not finish at its endpoint")
			}
			if view == "market" && h.lit != len(stations) || view != "market" && h.lit != 0 {
				t.Fatal("unexpected number of shop visits", h.lit)
			}
			if touched != (view == "ferns") {
				t.Fatal("unexpected plant contact")
			}
			h.walk(&in)
			if h.x != end.x || h.z != end.z {
				t.Fatal("player moved after the walk ended")
			}
		})
	}
}

func TestAutoWalkTakeover(t *testing.T) {
	var h harbor
	if err := h.startWalk("bay"); err == nil {
		t.Fatal("accepted a fixed camera as a walk")
	}
	a := core.NewApp()
	if err := a.AddSystem(core.FixedUpdate, core.System{Name: "walk", ReadsRes: core.Types(core.T[*core.InputSnapshot]()), Run: func(c *core.SystemCtx) {
		h.walk(c.MustResource[*core.InputSnapshot]())
	}}); err != nil {
		t.Fatal(err)
	}
	if err := a.Start(); err != nil {
		t.Fatal(err)
	}
	defer a.Shutdown()
	for _, key := range []uint16{platform.KeyD, platform.KeyUp, platform.KeyB, platform.KeyV, platform.Key5, platform.KeyR, platform.KeyEnter} {
		h = harbor{}
		if err := h.startWalk("lane"); err != nil {
			t.Fatal(err)
		}
		for range 100 {
			h.walk(&core.InputSnapshot{})
		}
		z := h.z
		for _, kind := range []core.InputKind{core.InputPress, core.InputRelease} {
			if !a.Input().Push(core.InputEvent{Kind: kind, Device: core.DeviceKeyboard, Code: key}) {
				t.Fatal("input refused")
			}
			if err := (core.ManualDriver{}).Step(a); err != nil {
				t.Fatal(err)
			}
		}
		if key == platform.KeyEnter {
			want := subidaPose(2.0 / 840)
			if h.auto.pose == nil || h.auto.tick != 2 || h.x != want.x || h.z != want.z || h.yaw != want.yaw {
				t.Fatal("Enter did not switch to the uphill route")
			}
			continue
		}
		if h.auto.pose != nil || key != platform.KeyR && h.z != z {
			t.Fatal("walk continued or reset on takeover", key)
		}
		if key == platform.KeyD && h.x <= 0 || key == platform.KeyUp && h.tilt <= 0 ||
			key == platform.KeyB && !h.followWake || key == platform.KeyV && h.camera != viewpoints["quay"] ||
			key == platform.Key5 && h.camera != viewpoints["sereno"] || key == platform.KeyR && h.z != startZ {
			t.Fatal("first manual input was lost", key)
		}
	}
}

func TestTerraceWalk(t *testing.T) {
	h := harbor{camera: viewpoints["waterfront"], followWake: true, cinematic: true, lit: 1, steps: 1}
	if err := h.startWalk("ascent"); err != nil {
		t.Fatal(err)
	}
	if h.followWake || h.cinematic || h.camera != (viewpoint{}) || h.steps != 0 {
		t.Fatal("old camera overrides tour")
	}
	old, look := h.cameraPose()
	for i := 0; i < routes["ascent"].ticks; i++ {
		h.walk(&core.InputSnapshot{})
		eye, forward := h.cameraPose()
		if !(eye[2] >= old[2] && eye.Sub(old).Len() < .036 && forward.Sub(look).Len() < .023 && math.Abs(float64(h.x)) < float64(stairClearance) && h.lit == 1) {
			t.Fatal("discontinuous terrace tour", i, old, eye, look, forward)
		}
		old, look = eye, forward
	}
	h.camera = viewpoints["terrace"]
	want, dir := h.cameraPose()
	if old.Sub(want).Len() > .0001 || look.Sub(dir).Len() > .0001 {
		t.Fatal("tour ended away from terrace", old, look)
	}
}

func TestAutoWalkLoop(t *testing.T) {
	var h harbor
	if err := h.startWalk("delivery"); err != nil {
		t.Fatal(err)
	}
	h.auto.loop = true
	route := routes["delivery"]
	for leg := range 4 {
		for i := range route.ticks {
			tick, half := i, float32(i)+.5
			if leg%2 == 1 {
				tick, half = route.ticks-i, float32(route.ticks)-half
			}
			if h.auto.pose == nil || (viewpoint{h.x, h.z, h.yaw, h.tilt}) != route.pose(float32(tick)/float32(route.ticks)) || h.auto.sample(.5) != route.pose(half/float32(route.ticks)) {
				t.Fatalf("leg %d step %d diverged from route", leg, i)
			}
			h.walk(&core.InputSnapshot{})
		}
	}
	if err := h.startWalk("lane"); err != nil || h.auto.loop || h.auto.reverse {
		t.Fatal("loop state leaked into another walk", err)
	}
}
