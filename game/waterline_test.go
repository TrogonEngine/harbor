package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/weather"
)

// Compare the packed curves with the boat builders' original contact
// functions, including each end plane and the skiff's narrow foam band.
func TestHullWaterlines(t *testing.T) {
	var h harbor
	for _, seconds := range []float32{0, 1.3, 7.9, 24.2} {
		wind := weather.Wind{Seconds: seconds, Velocity: mgl32.Vec2{2.1, 6.85}, Gust: .86}
		boats, skiff := h.fleet(wind), skiffAt(wind)
		shapes := append(boats.hulls(nil), skiff.hull())
		for _, b := range shapes {
			for i := -56; i <= 56; i++ {
				for j := -56; j <= 56; j++ {
					x, z := b.Center[0]+float32(i)*.1, b.Center[1]+float32(j)*.1
					want := max(-3, min(3, boats.waterline(x, z), 2.6*skiff.waterline(x, z)))
					got := float32(3)
					for k := range shapes {
						got = min(got, shapes[k].Distance(x, z))
					}
					if !(mgl32.Abs(max(-3, got)-want) < 2e-5) {
						t.Fatalf("at t=%g (%g,%g): edge %g, want %g", seconds, x, z, got, want)
					}
				}
			}
		}
	}
}
