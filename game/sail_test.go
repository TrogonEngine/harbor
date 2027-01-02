package game

import (
	"math"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/contracts/weather"
)

func TestCanvasInfluences(t *testing.T) {
	for _, cut := range []sailCut{mainCut, jibCut} {
		var c sailCloth
		c.build(cut)
		mesh := sailcloth(cut)
		if sailCount > gfx.MaxPaletteJoints || len(mesh.Skin) != len(mesh.Vertices)/mesh.Format.Floats() || len(c.faces) != sailDiv*sailDiv {
			t.Fatal("incomplete net")
		}
		for i, b := range mesh.Skin {
			var sum float32
			var rest vec
			for k, j := range b.Joints {
				if j >= sailCount || b.Weights[k] < 0 {
					t.Fatal(i, j, b)
				}
				sum += b.Weights[k]
				rest = rest.Add(c.rest[j].Mul(b.Weights[k]))
			}
			p := vec(mesh.Vertices[i*mesh.Format.Floats():][:3])
			if mgl32.Abs(sum-1) > 1e-5 || p.Sub(rest).Len() > .02 {
				t.Fatal("bad mapping", i, p, rest, b)
			}
		}
	}
}

func TestCanvasFolds(t *testing.T) {
	for _, cut := range []sailCut{mainCut, jibCut} {
		var peak float32
		for i := range 81 {
			u := float32(i) / 80
			if cut.gather(u, 0) != 0 || cut.gather(0, u) != 0 || mgl32.Abs(cut.gather(1-u, u)) > 1e-7 {
				t.Fatal("gathers separated from a sail edge")
			}
			for j := range 81 - i {
				peak = max(peak, mgl32.Abs(cut.gather(u, float32(j)/80)))
			}
		}
		if !(peak > .002 && peak < .012) {
			t.Fatalf("invalid fold amplitude %f", peak)
		}
	}
}

func TestSailRigging(t *testing.T) {
	for _, cut := range []sailCut{mainCut, jibCut} {
		var c sailCloth
		var frame gfx.FramePacket
		w := weather.Wind{Velocity: mgl32.Vec2{0, 7}, Gust: .48}
		var maxStretch, maxSpeed float32
		for step := 0; step <= 300; step++ {
			// Wind starts on one side, then the boat changes tack.
			w.Seconds = float32(step) / 60
			turn := min(1, max(0, (w.Seconds-1)/1.5)) * math.Pi
			pose := mgl32.Translate3D(w.Seconds, .12*float32(math.Sin(float64(w.Seconds)*2)), -31).Mul4(mgl32.HomogRotate3DY(turn))
			prev := c.pos
			c.advance(cut, pose, w)
			frame.Reset()
			o := gfx.Instance{Transform: pose}
			c.bind(&frame, &o)
			if o.Palette != 1 || len(frame.Joints) != sailCount {
				t.Fatal("missing palette")
			}
			for i, q := range c.pos {
				p := pose.Mul4(frame.Joints[i]).Mul4x1(c.rest[i].Vec4(1)).Vec3()
				if !(p.Sub(q).Len() < .0001) {
					t.Fatal("joint left its sample", step, i, p, q)
				}
				if c.pinned[i] && pose.Mul4x1(c.rest[i].Vec4(1)).Vec3().Sub(p).Len() > .0001 {
					t.Fatal("stray pin", step, i)
				}
				if step > 0 {
					maxSpeed = max(maxSpeed, q.Sub(prev[i]).Len()*60)
				}
			}
			for _, l := range c.links {
				maxStretch = max(maxStretch, c.pos[l.A].Sub(c.pos[l.B]).Len()/l.Length)
			}
			center := c.pos[sailIndex(5, 4)]
			depth := pose.Inv().Mul4x1(center.Vec4(1))[2]
			if step == 60 && depth < .1 || step == 300 && depth > -.1 {
				t.Errorf("cloth did not refill on the leeward side: %d %v", step, depth)
			}
		}
		if maxStretch > 1.09 || maxSpeed > 8 {
			t.Fatal("excess stretching or instability during tack", maxStretch, maxSpeed)
		}
	}
}

func TestClothRepeatAndSeek(t *testing.T) {
	w := weather.Wind{Velocity: mgl32.Vec2{2.1, 6.85}, Gust: .86}
	pose := mgl32.Ident4()
	var a, b sailCloth
	a.advance(mainCut, pose, w)
	b.advance(mainCut, pose, w)
	for i := 1; i <= 120; i++ {
		w.Seconds = float32(i) / 60
		a.advance(mainCut, pose, w)
		if i%2 == 0 {
			b.advance(mainCut, pose, w)
			prev := b.pos
			b.advance(mainCut, pose, w)
			if prev != b.pos {
				t.Fatal("repeating a frame advanced the simulation")
			}
		}
	}
	for i := range a.pos {
		if a.pos[i].Sub(b.pos[i]).Len() > .0001 {
			t.Fatal("render frequency changed the simulation", i, a.pos[i], b.pos[i])
		}
	}
	w.Seconds = 0
	a.advance(mainCut, pose, w)
	var fresh sailCloth
	fresh.advance(mainCut, pose, w)
	if fresh.pos != a.pos {
		t.Fatal("seek left stale velocity")
	}
}

func BenchmarkSail(b *testing.B) {
	var c sailCloth
	var p gfx.FramePacket
	o := gfx.Instance{Transform: mgl32.Ident4()}
	w := weather.Wind{Velocity: mgl32.Vec2{2.1, 6.85}, Gust: .86}
	c.advance(mainCut, o.Transform, w)
	c.bind(&p, &o)
	for b.Loop() {
		w.Seconds += 1.0 / 60
		p.Reset()
		c.advance(mainCut, o.Transform, w)
		c.bind(&p, &o)
	}
}

func TestWindControl(t *testing.T) {
	var h harbor
	h.startWind(true)
	if h.wind().Velocity.Len() != 0 {
		t.Fatal("calm start")
	}
	h.windInput(true)
	half := h.quiet
	for range 48 {
		h.windInput(false)
	}
	if half <= 0 || half >= 1 || h.quiet != 0 || h.wind().Velocity.Len() < 6 {
		t.Fatal("breeze did not fade in")
	}
	h.windInput(true)
	for range 48 {
		h.windInput(false)
	}
	if h.wind().Velocity.Len() != 0 {
		t.Fatal("wind did not settle")
	}
}

func TestWindLoad(t *testing.T) {
	var h harbor
	var c sailCloth
	pose := mgl32.Ident4()
	var peak, lull, rest, refill float32
	for frame := range 450 {
		h.seconds = float32(frame) / 60
		h.windInput(frame == 240 || frame == 350)
		c.advance(mainCut, pose, h.wind())
		d := c.pos[sailIndex(5, 4)][2]
		switch frame {
		case 35:
			peak = d
		case 133:
			lull = d
		case 345:
			rest = d
		case 447:
			refill = d
		}
	}
	if peak < .2 || lull >= peak*.86 || rest >= peak*.6 || refill < .25 {
		t.Fatalf("peak=%v lull=%v rest=%v refill=%v", peak, lull, rest, refill)
	}
}

func TestSailsAtSea(t *testing.T) {
	h := harbor{sail: 1, jib: 2, pennant: 3}
	h.waterfront()
	var frame gfx.FramePacket
	var stretch float32
	mast, boom := float32(10), float32(10)
	for f := 0; f <= 2160; f++ {
		h.seconds = float32(f) / 60
		h.windInput(f == 410 || f == 600)
		frame.Reset()
		frame.Instances = append(frame.Instances, h.objects...)
		frame.Environment.Wind = h.wind()
		for i, boat := range h.fleet(frame.Environment.Wind) {
			boat.float(frame.Instances, func(x, z float32) (float32, bool) {
				return seaLevel + .11*float32(math.Sin(float64(.46*x+.79*z+1.84*h.seconds))), true
			})
			h.trim(&frame, 0, i)
			for k := boat.first; k < boat.end; k++ {
				o := frame.Instances[k]
				if o.Mesh == 0 {
					continue
				}
				pal := frame.Palettes[o.Palette-1]
				joints := frame.Joints[pal.First : pal.First+pal.Count]
				if o.Mesh == h.pennant {
					var prev vec
					for k, joint := range joints {
						at := joint.Mul4x1(mgl32.Vec4{float32(k) / pennantSections, 0, 0, 1}).Vec3()
						if k == 0 && at.Len() > .0001 || k > 0 && !(mgl32.Abs(at.Sub(prev).Len()-1.0/pennantSections) < .0001) {
							t.Fatal("detached or stretched pennant", f, k, at)
						}
						prev = at
					}
					continue
				}
				c := &h.rigs[i].main
				if o.Mesh == h.jib {
					c = &h.rigs[i].jib
				}
				for j, r := range c.rest {
					at := joints[j].Mul4x1(r.Vec4(1)).Vec3()
					if !(at.Sub(r).Len() < 1.25) {
						t.Fatal("unstable cloth", f, i, j, at)
					}
					mast = min(mast, mgl32.Vec2{at[0] + .099, at[2]}.Len())
					if o.Mesh == h.sail {
						boom = min(boom, mgl32.Vec2{at[1] + .06, at[2]}.Len())
					}
				}
				for _, l := range c.links {
					stretch = max(stretch, c.pos[l.A].Sub(c.pos[l.B]).Len()/l.Length)
				}
			}
		}
		if len(frame.Palettes) != 5 {
			t.Fatal("expected two pennants and three sails")
		}
	}
	if !(stretch < 1.09 && mast > .045 && boom > .037) {
		t.Fatal("excess strain or contact with rigging", stretch, mast, boom)
	}
}
