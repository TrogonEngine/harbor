package game

import "testing"

func TestIslandRelief(t *testing.T) {
	var s harbor
	s.islands()
	// Check the eroded surface, which also supports the trees and buildings.
	bands := [][2]float32{{12, 16}, {19, 24}, {23, 31}, {20, 26}, {38, 48}}
	if len(s.shelves) != len(bands) {
		t.Fatalf("got %d terrain patches, want %d", len(s.shelves), len(bands))
	}
	for i, a := range s.shelves {
		var peak, x, z float32
		for j, y := range a.heights {
			if y > peak {
				peak, x, z = y, a.x+float32(j%a.cols)*a.step, a.z+float32(j/a.cols)*a.step
			}
		}
		t.Logf("shelf %d: %.2f m at (%.1f, %.1f)", i, peak, x, z)
		if peak < bands[i][0] || peak > bands[i][1] {
			t.Errorf("shelf %d peak %.2f outside %v", i, peak, bands[i])
		}
	}
	west, pass, east := s.seabed(-16, 57), s.seabed(0, 55), s.seabed(38, 18)
	if west < 17 || west-pass < 7 || east-pass < 4 {
		t.Errorf("ridge profile lost its saddle: west %.2f, pass %.2f, east %.2f", west, pass, east)
	}
	low, high := s.seabed(-9, 35.9), s.seabed(-13.4, 44.4)
	t.Logf("village terraces: %.2f m, %.2f m", low, high)
	if low < highStreet+terraceY+1 || high-low < 3 {
		t.Errorf("village terraces too flat: %.2f, %.2f", low, high)
	}
	for _, h := range []float32{-.41, 0, .04} {
		for _, p := range []summit{villageSpurs[0], baySpurs[0]} {
			if got := highGround(p.x, p.z, h); got != h {
				t.Errorf("coast moved from %v to %v", h, got)
			}
		}
	}
	for z := float32(-18); z < 24; z += .5 {
		for x := float32(-2); x <= 2; x += .5 {
			if s.seabed(x, z) > pavementHeight(x, z)-.05 {
				t.Fatalf("bank crosses path at %v %v", x, z)
			}
		}
	}
}

func TestIslandViews(t *testing.T) {
	var s harbor
	s.islands()
	for _, name := range []string{"ilha", "serra", "morros", "voo", "canal", "farol", "cume"} {
		if err := s.selectView(name); err != nil {
			t.Fatal(err)
		}
		s.seconds = 0
		start, _ := s.cameraPose()
		for j := range 25 {
			s.seconds = float32(j)
			eye, aim := s.cameraPose()
			if !(eye[1] > s.seabed(eye[0], eye[2]) && aim.Len() > .8) {
				t.Fatal("invalid viewpoint", name, eye, aim)
			}
			if name == "voo" {
				travel := eye.Sub(start).Len()
				if j == 12 && travel < 40 || j == 24 && travel > .001 {
					t.Fatalf("unexpected flight displacement %.2f m at %d s", travel, j)
				}
			}
		}
	}
}
