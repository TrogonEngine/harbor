package game

import (
	"math"
	"testing"
)

func TestSeaSeed(t *testing.T) {
	a, b := sceneOptions{seaSeed: 4242}.scene(), sceneOptions{seaSeed: 82023}.scene()
	if a.oceanConfig().ShoreSeed != 4242 || b.oceanConfig().ShoreSeed != 82023 {
		t.Fatal("lost wave seed")
	}
	if err := a.selectView("ondas"); err != nil {
		t.Fatal(err)
	}
	eye, look := a.cameraPose()
	var changed, repeat, delta float64
	var previous float32
	for i := range 3600 {
		a.seconds = float32(i) / 60
		x := a.windLoss()
		b.seconds = a.seconds
		changed += math.Abs(float64(b.windLoss() - x))
		a.seconds += 9
		repeat += math.Abs(float64(a.windLoss() - x))
		a.seconds = float32(i) / 60
		if a.windLoss() != x || x < 0 || x > 1 {
			t.Fatal("invalid or unstable wind", i, x)
		}
		if i != 0 {
			delta = max(delta, math.Abs(float64(previous-x)))
		}
		previous = x
	}
	if changed < 10 || repeat < 10 || delta > .03 {
		t.Fatalf("seed separation %g, nine-second difference %g, peak step %g", changed, repeat, delta)
	}
	if y, d := a.cameraPose(); y != eye || d != look || eye[1] <= seaLevel {
		t.Fatal("changing wave observation point", y, d)
	}
}
