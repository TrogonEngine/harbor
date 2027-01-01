package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

func TestStreetProfile(t *testing.T) {
	h := harbor{}
	mesh := streetSurface()
	if len(mesh.Indices) == 0 {
		t.Fatal("empty street")
	}
	if pavementHeight(0, -15) != 0 || pavementHeight(0, 12) != highStreet || highStreet < 2 {
		t.Fatal("missing street grade")
	}
	for k := 0; k < len(mesh.Vertices); k += mesh.Format.Floats() {
		v := mesh.Vertices[k:]
		n, tan := vec(v[3:6]), vec(v[8:11])
		if n[1] < .96 || mgl32.Abs(n.Dot(tan)) > .0001 {
			t.Fatalf("invalid road frame at %v", v[:3])
		}
		if mgl32.Abs(v[0]) <= 2.1 && v[2] < stairZ-tread/2 && (mgl32.Abs(v[1]-pavementHeight(v[0], v[2])) > .0001 || mgl32.Abs(v[1]-h.rainHeight(v[0], v[2])) > .0001) {
			t.Fatalf("road, camera and rain disagree at %v", v[:3])
		}
	}
	for _, x := range []float32{0, 4.25, -4.25} {
		h.x = x
		h.z = -16
		last, _ := h.cameraPose()
		for h.z < 14 {
			h.z += .025
			next, _ := h.cameraPose()
			if mgl32.Abs(next[1]-last[1]) > .025 {
				t.Fatal("jump at", last, next)
			}
			last = next
		}
	}
	for i, f := range streetFlights {
		for j := range 4 {
			z := f.start + (float32(j)+.5)*(f.end-f.start)/4
			y := float32(4*i+j+1) * walkRise
			if mgl32.Abs(h.rainHeight(4.1, z)-y-.105) > .001 || mgl32.Abs(pavementHeight(4.1, z)-y-.103) > .001 {
				t.Fatal("sidewalk step", i, j, z)
			}
		}
	}
}

func TestMarketTablesClearSteps(t *testing.T) {
	for _, bench := range []struct{ z, width float32 }{
		{-3 + .55 + fruitOffset, .96},
		{-8 + .58 + flowerOffset, .935},
	} {
		for _, side := range []float32{-1, 1} {
			if walkLevel(bench.z+side*(bench.width+.05), false) != walkLevel(bench.z, false) {
				t.Errorf("display at %.2f extends onto a stair", bench.z)
			}
		}
	}
}
