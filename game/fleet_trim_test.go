package game

import (
	"slices"
	"testing"

	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// Compare per-boat and fleet submission through gusts and a backwards seek.
// Workers must never reorder palettes or share a solver.
func TestFleetTrim(t *testing.T) {
	makeHarbor := func() *harbor {
		h := &harbor{sail: 1, jib: 2, pennant: 3}
		h.waterfront()
		return h
	}
	one, all := makeHarbor(), makeHarbor()
	var a, b gfx.FramePacket
	for _, tick := range []int{0, 1, 3, 4, 5, 9, 8, 10, 10, 15} {
		for _, test := range []struct {
			h *harbor
			p *gfx.FramePacket
		}{{one, &a}, {all, &b}} {
			h, p := test.h, test.p
			h.seconds = float32(tick) / 60
			h.windInput(tick == 3 || tick == 8)
			p.Reset()
			p.Instances = append(p.Instances, h.objects...)
			p.Environment.Wind = h.wind()
			for _, boat := range h.fleet(p.Environment.Wind) {
				boat.float(p.Instances, func(x, z float32) (float32, bool) { return seaLevel + .01*(x+z), true })
			}
		}
		one.trim(&a, 0, 0)
		one.trim(&a, 0, 1)
		all.trim(&b, 0, 0, 1)
		if len(a.Joints) == 0 || !slices.Equal(a.Joints, b.Joints) || !slices.Equal(a.Palettes, b.Palettes) {
			t.Fatalf("fleet palette mismatch at tick %d", tick)
		}
		for i := range a.Instances {
			if a.Instances[i].Palette != b.Instances[i].Palette {
				t.Fatalf("instance %d at tick %d", i, tick)
			}
		}
	}
}
