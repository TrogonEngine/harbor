package game

import (
	"math"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	harborstage "github.com/trogonengine/harbor/stage"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/contracts/weather"
	"github.com/trogonengine/trogon/graphics/render/lighting/environment"
)

func TestSkiffMeshes(t *testing.T) {
	for _, m := range skiffMeshes() {
		n := m.Format.Floats()
		if len(m.Indices) == 0 || len(m.Indices)%3 != 0 || len(m.Vertices)%n != 0 {
			t.Fatal(m.Label, "incomplete mesh")
		}
		for _, i := range m.Indices {
			if int(i) >= len(m.Vertices)/n {
				t.Fatal(m.Label, "missing vertex", i)
			}
		}
		for j := 0; j < len(m.Vertices); j += n {
			v := m.Vertices[j : j+n]
			for _, f := range v {
				if !(mgl32.Abs(f) <= math.MaxFloat32) {
					t.Fatal(m.Label, "invalid vertex", j/n)
				}
			}
			if mgl32.Abs(vec(v[3:6]).Len()-1) > 1e-4 {
				t.Fatal(m.Label, "invalid normal", j/n)
			}
		}
	}
	m := skiffPainter()
	if len(m.Skin) != len(m.Vertices)/m.Format.Floats() || len(m.Skin) != 9*(painterSteps+1) {
		t.Fatal("incomplete rope skin")
	}
	for i, v := range m.Skin {
		if v.Weights[0] != 1 || int(v.Joints[0]) != i/9 {
			t.Fatal("unbound ring", i)
		}
	}
}

func TestSkiffMooring(t *testing.T) {
	h := harbor{opal: 77}
	h.waterfront()
	b := &h.skiff
	if b.end-b.first != skiffParts+3 {
		t.Fatal("missing boat or lamp")
	}
	for _, o := range h.objects[b.first : b.end+2] {
		if !o.ReflectInWater || o.MotionID == 0 {
			t.Fatal("missing reflection or motion history")
		}
	}
	rest, lamp := h.objects[b.first].Transform, h.lights[b.light]
	var p gfx.FramePacket
	const base, lights = 2, 1
	var first mgl32.Mat4
	for i := range 241 {
		p.Reset()
		p.Instances = append(p.Instances, gfx.Instance{}, gfx.Instance{})
		p.Instances = append(p.Instances, h.objects...)
		p.Lights = append(p.Lights, gfx.Light{})
		p.Lights = append(p.Lights, h.lights...)
		p.AddPalette(3)
		sec := float32(i) / 12
		at := skiffAt(weather.Wind{Seconds: sec})
		b.float(&p, base, lights, at, func(x, z float32) (float32, bool) {
			return seaLevel + .054*float32(math.Sin(float64(.62*x+.53*z+sec))), true
		})
		tr := p.Instances[base+b.first].Transform
		if i == 0 {
			first = tr
		} else if i == 18 && tr.Col(3).Sub(first.Col(3)).Len() < .05 {
			t.Fatal("skiff did not move")
		}
		if mgl32.Abs(tr.Mat3().Det()-1) > .00001 {
			t.Fatal("hull distorted")
		}
		sky := environment.At([]float64{12, 19}[i%2])
		h.switchLights(&p, base, lights, sky)
		glass, light := p.Instances[base+b.end-1], p.Lights[lights+b.light]
		if light.Position != glass.Transform.Col(3).Vec3() || light.Position.Sub(tr.Mul4x1(skiffLamp.Vec4(1)).Vec3()).Len() > .00001 || glass.Color[0] != sky.Lamps || light.Intensity != lamp.Intensity*sky.Lamps {
			t.Fatal("light detached from lantern", i)
		}
		for k, eye := range skiffEyes {
			line := p.Instances[base+b.end+k]
			pal := p.Palettes[line.Palette-1]
			if pal.Count != painterSteps+1 {
				t.Fatal("missing rings")
			}
			var last vec
			var length float32
			for j, joint := range p.Joints[pal.First : pal.First+pal.Count] {
				q := line.Transform.Mul4(joint).Mul4x1(mgl32.Vec4{0, 0, painterSpacing * float32(j), 1}).Vec3()
				if j == 0 {
					if q != painterAnchor(k) {
						t.Fatal("fixed point moved")
					}
				} else {
					length += q.Sub(last).Len()
				}
				if q[2] >= -19.214 && q[1] < .075 {
					t.Fatal("line intersects coping", q)
				}
				last = q
			}
			if !(last.Sub(tr.Mul4x1(eye.Vec4(1)).Vec3()).Len() < .00001) || mgl32.Abs(length-b.length[k]) > .001 {
				t.Fatal("line detached or stretched", i, k, length, b.length[k], last)
			}
		}
	}
	if rest != h.objects[b.first].Transform || lamp != h.lights[b.light] {
		t.Fatal("rest pose changed")
	}
}

func TestSkiffContact(t *testing.T) {
	for i := range 12 {
		b := skiffAt(weather.Wind{Seconds: float32(i)})
		rot := mgl32.Rotate3DY(b.yaw)
		for j := -10; j <= 10; j++ {
			for _, side := range []float32{-1, 1} {
				p := b.center.Add(rot.Mul3x1(skiffPoint(float32(j)*.1, 0, side)))
				if mgl32.Abs(b.waterline(p[0], p[2])) > 1e-5 {
					t.Fatal("waterline separated from planks", p)
				}
			}
		}
		if b.waterline(b.center[0], b.center[2]) >= 0 || b.waterline(skiffX, postZ) <= 0 {
			t.Fatal("inside/outside reversed")
		}
	}
	stage := harborstage.Default()
	stage.Mooring = vec{skiffX, 0, -23}
	h := harbor{stage: &stage}
	h.moorSkiff()
	if h.skiff.end != 0 || len(h.objects)+len(h.lights) != 0 {
		t.Fatal("custom sailboat mooring obstructed")
	}
}
