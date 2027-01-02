package game

import (
	"math"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render/lighting/environment"
)

func TestSignHardware(t *testing.T) {
	for _, m := range []*gfx.MeshData{boardFrame(), boardBracket(), boardFittings(), boardShade(), clockHand(false), clockHand(true), clockDial(), clockBracket(), galleryFrame()} {
		n := m.Format.Floats()
		for j := 0; j < len(m.Vertices); j += n {
			v := m.Vertices[j:][:n]
			for _, x := range v {
				if !(mgl32.Abs(x) <= math.MaxFloat32) {
					t.Fatal(m.Label, "invalid vertex", j/n)
				}
			}
			if mgl32.Abs(vec(v[3:6]).Len()-1) > 1e-4 {
				t.Fatal(m.Label, "invalid normal")
			}
		}
		levels := [][]uint32{m.Indices}
		for _, lod := range m.LODs {
			levels = append(levels, lod.Indices)
		}
		for _, indices := range levels {
			if len(indices) == 0 || len(indices)%3 != 0 {
				t.Fatal(m.Label, "bad triangles")
			}
			for _, i := range indices {
				if int(i) >= len(m.Vertices)/n {
					t.Fatal(m.Label, i)
				}
			}
		}
	}
}

func TestSignLightAim(t *testing.T) {
	for _, side := range []float32{-1, 1} {
		s := harbor{lamp: 1, signShade: 2, panel: 3, sphere: 4, signs: [4]gfx.MaterialID{5}, dry: true}
		at := func(d, y, u float32) vec { return vec{(6 - d) * side, y, 2 + u} }
		s.hangingSign(at, 0, -.68, 2.74)
		if len(s.lights) != 2 {
			t.Fatal("both faces need lamps")
		}
		center := at(boardReach, 2.74, -.68)
		for j, l := range s.lights {
			if !l.Shadows || l.Type != gfx.LightSpot || l.Direction[1] >= 0 {
				t.Fatal("missing sign projection", l)
			}
			k := float32(2*j - 1)
			front := center.Add(vec{0, 0, k * boardFace})
			for _, x := range []float32{-.5, 0, .5} {
				for _, y := range []float32{-.5, 0, .5} {
					d := front.Add(vec{x, y, 0}).Sub(l.Position)
					if d.Len() > l.Range || d.Normalize().Dot(l.Direction) < float32(math.Cos(float64(l.Outer))) {
						t.Fatal("outside cone", j, x, y, l)
					}
				}
			}
			lamps, shades, faces := 0, 0, 0
			for _, o := range s.objects {
				p := o.Transform.Col(3).Vec3()
				switch {
				case o.Mesh == s.panel && p == front:
					if o.Transform.Col(2).Vec3()[2]*k < .99 {
						t.Fatal("reversed lettering")
					}
					faces++
				case p == l.Position && o.Material == s.lamp:
					lamps++
				case p == l.Position && o.Mesh == s.signShade:
					if o.Transform.Col(1).Vec3().Dot(l.Direction) > -.999 {
						t.Fatal("misaligned shade")
					}
					shades++
				}
			}
			if lamps != 1 || shades != 1 || faces != 1 {
				t.Fatal("missing fixture", side, j, lamps, shades, faces)
			}
		}
		for _, hour := range []float64{12, 17, 17.25, 18.35, 0, 12} {
			p := gfx.FramePacket{Instances: append([]gfx.Instance(nil), s.objects...), Lights: append([]gfx.Light(nil), s.lights...)}
			d := environment.At(hour)
			s.switchLights(&p, 0, 0, d)
			for i, o := range p.Instances {
				if o.Transform != s.objects[i].Transform {
					t.Fatal("sign moved with the clock")
				}
				if o.Material == s.lamp && o.Color[0] != d.Lamps {
					t.Fatal("bulb disagrees with daylight")
				}
				if o.Mesh == s.panel && o.Color != white.Vec4(1) {
					t.Fatal("lettering changed with the lamp")
				}
			}
			for i, l := range p.Lights {
				if l.Intensity != s.lights[i].Intensity*d.Lamps {
					t.Fatal("cone disagrees with bulb", hour)
				}
			}
		}
	}
}
