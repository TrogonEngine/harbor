package main

import (
	"math"
	"reflect"
	"testing"
)

func TestStockSurfaces(t *testing.T) {
	tests := []struct {
		name             string
		build            func(*mesh)
		original, budget int
		max              vec
	}{
		{"crabs", (*mesh).crabs, 570, 8192, vec{.47, .48, .34}},
		{"scale", (*mesh).dial, 4014, 8000, vec{.10, .236, .115}},
		{"pargo", (*mesh).ice, 6838, 7600, vec{.543, .16, .38}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var a, b mesh
			tt.build(&a)
			tt.build(&b)
			if err := a.check(); err != nil {
				t.Fatal(err)
			}
			if len(a.indices) == 0 || tt.original+len(a.indices)/3 > tt.budget || !reflect.DeepEqual(a, b) {
				t.Fatal("invalid triangle count or non-repeatable mesh", len(a.indices)/3)
			}
			for i, p := range a.pos {
				for axis, v := range p {
					if math.Abs(float64(v)) > tt.max[axis] {
						t.Fatalf("vertex %d outside display at %v", i, p)
					}
				}
			}
			for i := 0; i < len(a.indices); i += 3 {
				x, y, z := v3(a.pos[a.indices[i]]), v3(a.pos[a.indices[i+1]]), v3(a.pos[a.indices[i+2]])
				if y.Sub(x).Cross(z.Sub(x)).Len() == 0 {
					t.Fatal("collapsed triangle", i/3)
				}
			}
		})
	}
}

func TestFinFollowsSnapper(t *testing.T) {
	p, n := [3]float32{.495, .132, .065}, [3]float32{0, 0, 1}
	a, b := layFish(84, p, n)
	c, d := layFish(1270, p, n)
	if a != c || b != d || a == p || b == n || math.Abs(v3(b).Len()-1) > 1e-6 {
		t.Fatal("detached fin", a, b, c, d)
	}
}
