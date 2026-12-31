package game

import (
	"math"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	harborstage "github.com/trogonengine/harbor/stage"
)

func TestDeliveryBicycle(t *testing.T) {
	triangles, far := 0, 0
	var wheels [2]bool
	for i, part := range bicycleMeshes() {
		if len(part.LODs) != 1 || !(part.LODs[0].Error > 0) || len(part.LODs[0].Indices) >= len(part.Indices) {
			t.Fatal("bad detail level", part.Label)
		}
		triangles += len(part.Indices) / 3
		far += len(part.LODs[0].Indices) / 3
		stride := part.Format.Floats()
		for k := 0; k < len(part.Vertices); k += stride {
			v := part.Vertices[k:][:stride]
			for _, x := range v {
				if !(mgl32.Abs(x) <= math.MaxFloat32) {
					t.Fatal("bad vertex", part.Label, k)
				}
			}
			if v[1] < -1e-5 {
				t.Fatal("below pavement", part.Label, v[:3])
			}
			if i == bikeMatte && v[1] < 1e-5 {
				for j, x := range []float32{rearAxle, frontAxle} {
					if mgl32.Abs(v[0]-x) < .001 {
						wheels[j] = true
					}
				}
			}
		}
		for _, indices := range [][]uint32{part.Indices, part.LODs[0].Indices} {
			if len(indices)%3 != 0 {
				t.Fatal(part.Label, "incomplete triangles")
			}
			for _, idx := range indices {
				if int(idx) >= len(part.Vertices)/stride {
					t.Fatal(part.Label, "bad index")
				}
			}
		}
	}
	if !wheels[0] || !wheels[1] {
		t.Fatal("wheel off the ground", wheels)
	}
	t.Log("Bicycle triangles, full and distant", triangles, far)
}

func TestCycleClearance(t *testing.T) {
	s := harbor{}
	for _, x := range []float32{2.55, walkHalf} {
		s.x, s.z = x, startZ
		for range 500 {
			s.move(0, -.05)
		}
		if s.x != x || s.z > -13 {
			t.Fatal("blocked passage", s.x, s.z)
		}
	}
	for name, route := range routes {
		for k := 0; k <= route.ticks; k++ {
			p := route.pose(float32(k) / float32(route.ticks))
			x, z := s.slideBike(p.x, p.z)
			if x != p.x || z != p.z {
				t.Fatal(name, k, "route crosses bicycle", p)
			}
		}
	}
	for _, u := range []float32{rearAxle, .25, frontAxle} {
		for _, side := range []float32{-1, 1} {
			s.x, s.z = bikeX+u*bikeCos+side*bikeSin, bikeZ-u*bikeSin+side*bikeCos
			for range 15 {
				s.move(-side*.054*bikeSin, -side*.054*bikeCos)
			}
			p := bikeLocal(s.x, s.z)
			if p[1]*side < .439 || u == .25 && p[1]*side < .54 {
				t.Fatal("walked into bicycle", p)
			}
		}
	}
	stage := harborstage.Default()
	s.stage = &stage
	if !s.bikeSpace() {
		t.Fatal("missing from default stage")
	}
	stage.Palms[5] = vec{bikeX, .103, bikeZ}
	s.parkBicycle()
	if len(s.objects) > 0 {
		t.Fatal("placed through a custom palm")
	}
	if x, z := s.slideBike(bikeX, bikeZ); x != float32(bikeX) || z != float32(bikeZ) {
		t.Fatal("invisible collision")
	}
}

func TestBicycleRain(t *testing.T) {
	s := harbor{}
	for _, c := range []struct{ u, top float32 }{{basketX, 1.015}, {-.307, .983}, {rearAxle, .709}, {frontAxle, 1.015}, {.14, .002}} {
		x, z := bikeX+c.u*bikeCos, bikeZ-c.u*bikeSin
		if y := s.rainHeight(x, z); mgl32.Abs(y-pavementHeight(bikeX, bikeZ)-c.top) > .0001 {
			t.Fatal(c, y)
		}
	}
}

func TestDeliveryView(t *testing.T) {
	s := harbor{camera: viewpoints["bicycle"]}
	want, axis := s.cameraPose()
	if err := s.selectView("delivery"); err != nil {
		t.Fatal(err)
	}
	last, look := s.cameraPose()
	for i := 1; i <= routes["delivery"].ticks; i++ {
		s.place(deliveryPose(float32(i) / 600))
		eye, forward := s.cameraPose()
		if i == 360 && (eye.Sub(want).Len() > 1e-5 || forward.Sub(axis).Len() > 1e-5) {
			t.Fatal("missed preset", eye, forward)
		}
		if eye.Sub(last).Len() > .03 || forward.Sub(look).Len() > .008 {
			t.Fatal("abrupt camera move", i)
		}
		last, look = eye, forward
	}
}
