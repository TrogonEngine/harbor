package game

import (
	"slices"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/contracts/weather"
	"github.com/trogonengine/trogon/graphics/render"
	"github.com/trogonengine/trogon/graphics/render/lighting/environment"
)

func TestRunningLights(t *testing.T) {
	h := harbor{navigation: [2]gfx.MaterialID{8, 9}, cabin: 7, lamp: 4, opal: 5, jade: 6}
	h.waterfront()
	var p gfx.FramePacket
	for _, hour := range []float64{0, 12, 17.25} {
		day := environment.At(hour)
		for _, seconds := range []float32{.5, 5, 16, 28} {
			h.seconds = seconds
			for _, b := range h.fleet(h.wind()) {
				p.Reset()
				p.Instances = append(p.Instances, h.objects...)
				pose := b.float(p.Instances, func(x, z float32) (float32, bool) { return seaLevel + .02*x - .01*z, true })
				b.lightBoat(&p, 0, h.cabin, h.navigation, day.Lamps, pose)
				h.switchLights(&p, 0, 0, day)
				for i, mat := range h.navigation {
					seen := 0
					for _, o := range p.Instances[b.first:b.end] {
						if o.Material != mat {
							continue
						}
						if o.Color[0] != day.Lamps {
							t.Fatal("sidelight emission did not follow the clock")
						}
						for _, l := range p.Lights {
							if l.Color != runningLights[i] {
								continue
							}
							side := float32(2*i - 1)
							if l.Type != gfx.LightSpot || l.Intensity != .21*day.Lamps || l.Position != o.Transform.Col(3).Vec3() ||
								l.Position.Sub(b.center).Dot(b.across)*side < .29 || l.Direction.Dot(b.across)*side < .54 || l.Direction.Dot(b.along) < .32 {
								t.Fatalf("detached or reversed sidelight %d at %v seconds: %+v", i, seconds, l)
							}
							seen++
						}
					}
					if seen != 1 {
						t.Fatalf("expected one source per lens, got %d", seen)
					}
				}
			}
		}
	}
}

func TestWindOnCrown(t *testing.T) {
	h := harbor{crown: 3}
	top := mgl32.Translate3D(-3, 7, 1)
	w := weather.Wind{Velocity: mgl32.Vec2{2.1, 6.85}, Gust: .86}
	minZ, maxZ := float32(1), float32(-1)
	for i := range 121 {
		w.Seconds = float32(i) / 30
		parts := []gfx.Instance{{Mesh: 2, Transform: top}, {Mesh: 3, Transform: top}}
		h.swayCrowns(parts, w)
		if parts[0].Transform != top || parts[1].Transform.Col(3) != top.Col(3) {
			t.Fatal("crown slid off trunk")
		}
		z := parts[1].Transform.Col(1)[2]
		minZ, maxZ = min(z, minZ), max(z, maxZ)
	}
	if maxZ-minZ < .04 {
		t.Fatal("crown motion too small", minZ, maxZ)
	}
}

func TestWakeWithoutDraws(t *testing.T) {
	var h harbor
	var reference passage
	var in core.InputSnapshot
	for step := range 420 {
		h.calm = step >= 145 && step < 260
		h.walk(&in)
		reference.advance(h.wind())
	}
	want := reference.wakes(render.Wake{})
	if len(want) == 0 || h.voyage.drive != reference.drive || !slices.Equal(h.voyage.wakes(render.Wake{}), want) {
		t.Fatal("a skipped frame dropped changes in wind or stern pulses")
	}
}

func TestWakeStaysOnCourse(t *testing.T) {
	var regular, skipped passage
	w := weather.Wind{Velocity: mgl32.Vec2{2.1, 6.85}, Gust: .86}
	for tick := range 361 {
		w.Seconds = float32(tick) / 60
		regular.advance(w)
	}
	skipped.advance(w)
	initial := slices.Clone(regular.wakes(render.Wake{}))
	if len(initial) != len(regular.rings)-1 || !slices.Equal(initial, skipped.wakes(render.Wake{})) {
		t.Fatal("skipped draws changed the wake", len(initial))
	}
	regular.advance(w)
	if !slices.Equal(initial, regular.wakes(render.Wake{})) {
		t.Fatal("repeated draw emitted extra waves")
	}
	w.Seconds++
	regular.advance(w)
	after := regular.wakes(render.Wake{})
	for i, old := range initial[:8] {
		newer := after[i+4]
		if newer.Position != old.Position || newer.Age != old.Age+1 || newer.Velocity != (mgl32.Vec2{}) {
			t.Fatal("old wave turned with stern", old, newer)
		}
	}
	regular.advance(weather.Wind{Seconds: 2})
	if len(regular.wakes(render.Wake{})) != 0 {
		t.Fatal("wave from a future tick survived rewind")
	}
}

func TestWakeCamera(t *testing.T) {
	h := harbor{z: startZ}
	if err := h.selectView("wake"); err != nil || !h.followWake {
		t.Fatal("could not select wake camera", err)
	}
	for i := range 181 {
		h.seconds = float32(i) / 5
		b := h.fleet(h.wind())[1]
		eye, forward := b.wakeCamera()
		if eye[1] < 5 || eye.Sub(b.center).Dot(b.along) > -6.9 || forward[1] >= 0 {
			t.Fatal("camera lost stern", eye, forward)
		}
	}
	h.nextView()
	if h.followWake || h.z != startZ || h.lit != 0 {
		t.Fatal("following boat affected walk")
	}
}

func TestBoatsClearChannel(t *testing.T) {
	h := harbor{}
	h.islands()
	h.waterfront()
	w := weather.Wind{Velocity: mgl32.Vec2{2.1, 6.85}, Gust: .86}
	left, right := float32(0), float32(0)
	for i := range 361 {
		w.Seconds = float32(i) / 10
		f := h.fleet(w)
		b := f[1]
		left, right = min(left, b.center[0]), max(right, b.center[0])
		if f[0].center.Sub(b.center).Len() < 5 {
			t.Fatal("hulls intersect", w.Seconds)
		}
		for _, k := range []float32{-2.43, 0, 2.43} {
			at := b.center.Add(b.along.Mul(k))
			if h.seabed(at[0], at[2]) > seaLevel-1 {
				t.Fatal("crossing too shallow", w.Seconds, at)
			}
		}
		wake := b.sternWake()
		bow := mgl32.Vec2{b.along[0], b.along[2]}
		if wake.Velocity.Len() > 0 && wake.Velocity.Normalize().Dot(bow) < .999 || wake.Position.Sub(mgl32.Vec2{b.center[0], b.center[2]}).Dot(bow) > -1.6 {
			t.Fatal("wake not tracking stern", wake)
		}
	}
	if right-left < 20 {
		t.Fatal("boat did not cross the bay", left, right)
	}
}

func TestDriveAndWashFollowWind(t *testing.T) {
	var h harbor
	h.waterfront()
	h.startWind(true)
	start := h.fleet(h.wind())[1]
	h.seconds = 5
	idle := h.fleet(h.wind())[1]
	if start.center != idle.center || idle.sternWake().Amplitude != 0 {
		t.Fatal("propulsion without wind")
	}
	h.startWind(false)
	h.seconds = 10
	driven := h.fleet(h.wind())[1]
	wake := driven.sternWake()
	if driven.center == idle.center || wake.Amplitude <= 0 || driven != h.fleet(h.wind())[1] {
		t.Fatal("no drive or repeated integration", driven)
	}
	h.startWind(true)
	h.seconds += 1
	coast := h.fleet(h.wind())[1].sternWake()
	if coast.Amplitude <= 0 || coast.Amplitude >= wake.Amplitude {
		t.Fatal("expected coasting", coast, wake)
	}
}
