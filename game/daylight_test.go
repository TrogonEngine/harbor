package game

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/core"
	"github.com/trogonengine/trogon/core/contracts/gfx"
	"github.com/trogonengine/trogon/core/contracts/platform"
	"github.com/trogonengine/trogon/render/environment"
)

func TestDayCycle(t *testing.T) {
	c := dayClock{active: true, period: 12 * time.Second, hour: 23.5}
	c.advance(.5)
	if c.hour != .5 || !strings.Contains(c.title(), "00:30") {
		t.Fatal("midnight", c)
	}
	c.advance(12)
	c.paused = true
	c.advance(1)
	if c.hour != .5 || environment.WrapHour(-.25) != 23.75 {
		t.Fatal("loop / pause", c)
	}
	if environment.At(0) != environment.At(24) || environment.At(-1) != environment.At(23) {
		t.Fatal("lighting fails to loop")
	}
	prev := environment.At(0)
	for i := 1; i <= 24*60; i++ {
		d := environment.At(float64(i) / 60)
		if !(math.Abs(float64(d.Key.Direction.Len()-1)) < 1e-5 && d.Key.Direction[1] <= 0 && d.Key.Shadows) {
			t.Fatal("invalid light", i, d.Key)
		}
		if d.Sky.Horizon.Sub(prev.Sky.Horizon).Len() > .06 || d.Key.Color.Sub(prev.Key.Color).Len() > .1 || d.Key.Direction.Sub(prev.Key.Direction).Len() > .055 {
			t.Fatal("discontinuity", i, prev, d)
		}
		for _, k := range []float32{d.Lamps, d.Rain, d.Wet, d.Night, d.Sun} {
			if !(k >= 0 && k <= 1) {
				t.Fatal("invalid blend", i, k)
			}
		}
		prev = d
	}
	day, moon := environment.At(12), environment.At(0)
	if day.Rain != 0 || day.Wet != 0 || day.Night != 0 || day.Lamps != 0 || moon.Lamps != 1 || moon.Night != 1 || moon.Key.Color[2] <= moon.Key.Color[0] || moon.Key.Color.Len() >= day.Key.Color.Len() {
		t.Fatal("day / night", day, moon)
	}
	if environment.At(17.4).Rain <= 0 || environment.At(19.5).Rain != 0 || environment.At(19.5).Wet <= 0 || environment.At(6.25).Rain <= 0 {
		t.Fatal("rain and draining street")
	}
}

func TestClockControlsAndView(t *testing.T) {
	h := harbor{z: 5, x: .56, yaw: .12, steps: .1}
	start, look := h.cameraPose()
	a := core.NewApp()
	if err := a.AddSystem(core.FixedUpdate, core.System{Name: "clock", ReadsRes: core.Types(core.T[*core.InputSnapshot]()), Run: func(ctx *core.SystemCtx) { h.walk(ctx.MustResource[*core.InputSnapshot]()) }}); err != nil {
		t.Fatal(err)
	}
	if err := a.Start(); err != nil {
		t.Fatal(err)
	}
	defer a.Shutdown()
	tap := func(k uint16) {
		for _, kind := range []core.InputKind{core.InputPress, core.InputRelease} {
			if !a.Input().Push(core.InputEvent{Kind: kind, Device: core.DeviceKeyboard, Code: k}) {
				t.Fatal("input refused")
			}
			if err := (core.ManualDriver{}).Step(a); err != nil {
				t.Fatal(err)
			}
		}
	}
	tap(platform.KeyG)
	if !h.calm || h.quiet <= 0 {
		t.Fatal("wind control")
	}
	tap(platform.KeyG)
	if h.calm || h.quiet != 0 {
		t.Fatal("wind did not return")
	}
	tap(platform.KeyL)
	if !h.noGodRays {
		t.Fatal("could not disable god rays")
	}
	tap(platform.KeyL)
	if h.noGodRays {
		t.Fatal("could not restore god rays")
	}
	tap(platform.KeyT)
	if !h.clock.active || h.clock.hour <= evening {
		t.Fatal("clock did not start", h.clock)
	}
	tap(platform.KeyP)
	timeAtPause := h.clock.hour
	for _, name := range []string{"quay", "bay", "rig", "canopy", "inland", "square", "terrace", "waterfront", "bicycle", "sign", "lane"} {
		tap(platform.KeyV)
		if h.camera != viewpoints[name] || h.clock.hour != timeAtPause || h.lit != 0 {
			t.Fatal("view disturbed game", name, h.camera, h.clock)
		}
	}
	if eye, dir := h.cameraPose(); eye != start || dir != look {
		t.Fatal("lost player pose", eye, dir)
	}
	tap(platform.KeyComma)
	if h.clock.hour != timeAtPause-1 {
		t.Fatal("step back", h.clock)
	}
	tap(platform.KeyPeriod)
	if h.clock.hour != timeAtPause {
		t.Fatal("step forward", h.clock)
	}
	tap(platform.KeyP)
	if h.clock.paused || h.clock.hour <= timeAtPause {
		t.Fatal("resume", h.clock)
	}
	tap(platform.KeyV)
	tap(platform.KeyB)
	if !h.followWake || h.camera != viewpoints["quay"] {
		t.Fatal("boat view lost the previous camera")
	}
	tap(platform.KeyB)
	if h.followWake || h.camera != viewpoints["quay"] {
		t.Fatal("did not return to quay")
	}
	tap(platform.KeyB)
	tap(platform.KeyW)
	if h.followWake || h.camera != (viewpoint{}) || h.z >= 5 {
		t.Fatal("movement did not return to street")
	}
	tap(platform.KeyV)
	tap(platform.KeyDown)
	if h.camera != (viewpoint{}) || h.tilt >= 0 {
		t.Fatal("looking down did not return to street")
	}
	tap(platform.KeyUp)
	if mgl32.Abs(h.tilt) > .00001 {
		t.Fatal("pitch failed to return to level")
	}
	tap(platform.KeyUp)
	tap(platform.KeyT)
	if h.clock.active {
		t.Fatal("sunset switch")
	}
	tap(platform.KeyPeriod)
	tap(platform.KeyV)
	tap(platform.KeyR)
	if h.clock.active || h.camera != (viewpoint{}) || h.z != startZ || h.tilt != 0 {
		t.Fatal("restart")
	}
	tap(platform.KeyB)
	h.lit = 1
	tap(platform.KeyH)
	if h.followWake || h.auto.pose == nil || h.auto.ticks != routes["ascent"].ticks || h.lit != 1 {
		t.Fatal("H did not start terrace walk from the boat view")
	}
	for range 350 {
		h.walk(&core.InputSnapshot{})
	}
	old, _ := h.cameraPose()
	tap(platform.KeyLeft)
	eye, _ := h.cameraPose()
	if h.auto.pose != nil || old != eye || h.lit != 1 {
		t.Fatal("turning did not preserve the player's position or shop progress", old, eye)
	}
	tap(platform.KeyJ)
	if h.auto.pose == nil || h.auto.ticks != routes["delivery"].ticks || h.lit != 1 {
		t.Fatal("J did not start delivery walk")
	}
	tap(platform.KeyRight)
	if h.auto.pose != nil || h.lit != 1 {
		t.Fatal("could not leave delivery walk")
	}
	tap(platform.KeyJ)
	tap(platform.KeyK)
	if h.camera != viewpoints["skiff"] || h.auto.pose != nil || h.followWake || h.cinematic {
		t.Fatal("could not switch to skiff")
	}
	x, z := h.x, h.z
	tap(platform.KeyK)
	if h.camera != (viewpoint{}) || h.x != x || h.z != z {
		t.Fatal("could not return to walking position")
	}
	tap(platform.KeyB)
	tap(platform.KeyK)
	if h.followWake || h.camera != viewpoints["skiff"] {
		t.Fatal("wake camera still active")
	}
}

func TestCaptureSampling(t *testing.T) {
	for _, fps := range []int{10, 12, 15, 20, 30, 60} {
		opt := sceneOptions{view: "delivery", clock: dayClock{active: true, hour: 18}}
		full, sampled := opt.scene(), opt.scene()
		slow := opt
		slow.captureFPS = fps
		for tick := range 120 {
			full.captureFrame(tick, 120, opt)
			if tick%(60/fps) == 0 {
				sampled.captureFrame(tick/(60/fps), fps*2, slow)
				if full.seconds != sampled.seconds || full.clock.hour != sampled.clock.hour || full.x != sampled.x || full.z != sampled.z || full.yaw != sampled.yaw {
					t.Fatal("capture rates disagree", fps, tick)
				}
			}
		}
	}
}

func TestDayFixturesAndClimate(t *testing.T) {
	h := harbor{lamp: 1, jade: 2, opal: 3, clock: dayClock{active: true, paused: true}}
	h.objects = []gfx.Instance{{Material: h.lamp, Color: white.Vec4(1), Transform: mgl32.Translate3D(0, 4, 0)}, {Material: h.jade, Color: white.Vec4(1)}, {Material: h.opal, Color: white.Vec4(1)}}
	h.lights = []gfx.Light{{Intensity: 2}, {Type: gfx.LightRect, Intensity: 3}}
	var p gfx.FramePacket
	for _, hour := range []float64{0, 12, 17.25, 12, 0} {
		h.clock.hour = hour
		p.Reset()
		if err := h.frame(&p, 640, 360, gfx.TargetOffscreen); err != nil {
			t.Fatal(err)
		}
		gain := environment.At(hour).Lamps
		for i, o := range p.Instances {
			if o.Color[0] != gain || h.objects[i].Color[0] != 1 {
				t.Fatal("bulb", hour, i, o.Color)
			}
		}
		if p.Lights[0].Intensity != 2*gain || p.Lights[1].Intensity <= 0 || h.lights[0].Intensity != 2 {
			t.Fatal("fixture drift", hour)
		}
		if (len(p.Billboards) > 0) != (hour == 17.25) {
			t.Fatal("rain", hour)
		}
	}
	h.clock.hour, h.dry = 17.25, true
	p.Reset()
	if err := h.frame(&p, 640, 360, gfx.TargetOffscreen); err != nil || len(p.Billboards) > 0 || p.Environment.Climate.Wetness != 0 {
		t.Fatal("dry override", err)
	}
}

func TestShopfrontLighting(t *testing.T) {
	h := harbor{
		clock: dayClock{active: true, paused: true}, frost: 10, glass: 11, dimRoom: 12,
		shops: [4]gfx.MaterialID{1, 2, 3, 4}, market: [4]gfx.MaterialID{5, 6, 7, 8},
		front: shopfront{foyer: 1, diffuser: 2},
	}
	h.populate()
	for _, hour := range []float64{0, 12, 17.25, 0} {
		h.clock.hour = hour
		var p gfx.FramePacket
		if err := h.frame(&p, 640, 360, gfx.TargetOffscreen); err != nil {
			t.Fatal(err)
		}
		gain := environment.At(hour).Lamps
		for i, g := range h.groups[:10] {
			var rooms, fans, spill int
			open := i == 1 || i == 3 || i == 6 || i == 7 || i == 8
			want := float32(0)
			if open {
				want = gain
			}
			for _, o := range p.Instances[g.first:g.last] {
				switch o.Mesh {
				case h.front.foyer:
					rooms++
					if (o.Material == h.shops[2]) != open {
						t.Fatal("foyer and shop disagree", i)
					}
				case h.front.diffuser:
					fans++
					if o.Material != h.frost || o.Color[0] != want {
						t.Fatal("incorrect fanlight at", i, hour, o.Color)
					}
				}
			}
			for _, l := range p.Lights[g.light:g.endLight] {
				if l.Type == gfx.LightPoint && l.Position[1] == 1.83 {
					spill++
					if !open || l.Shadows || l.Intensity != .24*want {
						t.Fatal("incorrect spill at", i, hour, l)
					}
				}
			}
			if rooms != 1 || fans != 1 || (spill == 1) != open {
				t.Fatal("incomplete doorway", i, rooms, fans, spill)
			}
		}
	}
}

func TestSunShafts(t *testing.T) {
	measure := func(hour float64, disabled, shadows bool, fogScale float32) gfx.VolumetricFog {
		s := harbor{clock: dayClock{active: true, hour: hour}, noGodRays: disabled}
		var p gfx.FramePacket
		environment.Illuminate(&p, hour, 0)
		p.Sun.Shadows = shadows
		p.Environment.Fog.Density *= fogScale
		before := p.Environment.Fog
		s.sunShafts(&p)
		f := p.Environment.Fog
		if f.Density != before.Density || f.Color != before.Color || f.Distance != before.Distance {
			t.Fatal("changed background fog")
		}
		return f
	}
	sunset := measure(17.25, false, true, 1)
	if sunset.SunShafts[0] <= measure(12, false, true, 1).SunShafts[0] || sunset.SunShaftDistance <= 0 || sunset.SunShaftDistance > 56 {
		t.Fatal(sunset)
	}
	for _, f := range []gfx.VolumetricFog{
		measure(0, false, true, 1), measure(6, false, true, 1), measure(18, false, true, 1), measure(22, false, true, 1),
		measure(17, true, true, 1), measure(17, false, false, 1), measure(17, false, true, 0),
	} {
		if f.SunShafts != (vec{}) {
			t.Fatal("unexpected shaft at night or with effect disabled", f)
		}
	}
}
