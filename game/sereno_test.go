package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// Each glass neck must mate with its own socket and with a real cable drop.
func TestPlazaFixtures(t *testing.T) {
	h := harbor{festoon: 1, socket: 2, sleeve: 3, lamp: 4, opal: 5, clock: dayClock{active: true, paused: true}}
	fittings := make(map[vec]int)
	for _, c := range h.populate() {
		if len(c.Points) == 2 && c.Points[1][2] > 9 {
			fittings[c.Points[1]]++
		}
	}
	if len(fittings) != 40 {
		t.Fatalf("got %d drops", len(fittings))
	}
	for _, o := range h.objects {
		if o.Mesh == h.festoon || o.Mesh == h.socket {
			fittings[o.Transform.Col(3).Vec3()]++
		}
	}
	for p, n := range fittings {
		if n != 3 || p[1] < 3.4 {
			t.Errorf("bad fitting at %v: %d parts", p, n)
		}
	}
	for _, hour := range []float64{12, 21} {
		h.clock.hour = hour
		var p gfx.FramePacket
		if err := h.frame(&p, 960, 540, gfx.TargetOffscreen); err != nil {
			t.Fatal(err)
		}
		for _, o := range p.Instances {
			if o.Mesh == h.festoon && (o.Color[0] > 0) != (hour == 21) {
				t.Fatal("plaza bulbs did not follow the sky", hour)
			}
		}
	}
}

func TestRailGlassClearance(t *testing.T) {
	h := harbor{sleeve: 1}
	h.stairLights()
	m := postGlass()
	for _, o := range h.objects {
		p := o.Transform.Col(3).Vec3()
		if mgl32.Abs(p[0]) != railX || mgl32.Abs(p[1]+highStreet-sleeveHeight-pavementHeight(p[0], p[2])) > .001 {
			t.Fatal("glass not on post", p)
		}
		for i := 0; i < len(m.Vertices); i += m.Format.Floats() {
			if mgl32.Abs(p[0]+m.Vertices[i]) < stairClearance+walkRadius {
				t.Fatal("glass in walking space", p)
			}
		}
	}
}
