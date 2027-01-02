package game

import (
	"testing"
	"time"

	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// Check the visible direction of each hand from both ends of the street.
func TestShopClock(t *testing.T) {
	var h harbor
	h.populate()
	g := h.groups[0]
	for _, first := range h.gallery.hands {
		if first <= g.first || first+1 >= g.last || h.objects[first].MotionID == 0 || h.objects[first+1].MotionID == 0 {
			t.Fatal("hands outside pottery shop", first)
		}
	}
	c := dayClock{active: true, hour: 12, period: 24 * time.Second}
	check := func(hour, minute vec) {
		t.Helper()
		instances := append([]gfx.Instance(nil), h.objects...)
		h.gallery.setTime(instances, c)
		for i, first := range h.gallery.hands {
			for j, want := range []vec{hour, minute} {
				if i == 1 {
					want[0] *= -1
				}
				pose := instances[first+j].Transform
				if pose.Col(1).Vec3().Sub(want).Len() > .0001 || pose.Col(3) != h.objects[first+j].Transform.Col(3) {
					t.Fatal("clock", c.hour, "face", i, "hand", j, pose.Col(1), want)
				}
			}
		}
	}
	check(vec{0, 1, 0}, vec{0, 1, 0})
	c.advance(3.5)
	check(vec{.9659258, -.258819, 0}, vec{0, -1, 0})
	c.paused = true
	c.advance(6)
	check(vec{.9659258, -.258819, 0}, vec{0, -1, 0})
	c.hour = 23.75
	check(vec{-.130526, .991445, 0}, vec{-1, 0, 0})
	c.paused = false
	c.advance(.25)
	check(vec{0, 1, 0}, vec{0, 1, 0})
	c.active = false
	check(vec{.382683, -.92388, 0}, vec{1, 0, 0})
}

func TestGalleryGroups(t *testing.T) {
	var h harbor
	art := &h.town.art
	art.pilaster.mesh, art.railing.mesh, art.clock.mesh = 77, 78, 79
	h.populate()
	for i, g := range h.groups[:10] {
		var pieces [3]int
		for _, o := range h.objects[g.first:g.last] {
			if o.Mesh >= 77 && o.Mesh <= 79 {
				pieces[o.Mesh-77]++
			}
		}
		want := [10][3]int{0: {3, 2, 2}, 1: {3, 0, 0}, 3: {3, 2, 0}, 5: {3, 2, 0}, 6: {3, 0, 0}, 8: {0, 2, 0}}
		if pieces != want[i] {
			t.Fatal("shop", i, "has", pieces, "want", want[i])
		}
	}
}
