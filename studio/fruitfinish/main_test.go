package main

import (
	"math"
	"reflect"
	"testing"
)

// Starting with two triangles on a folded sheet, vary the UV continuity
// and the crease. The winding, all corner positions and all UVs must survive.
func TestSmooth(t *testing.T) {
	a, b, c, d := point{0, 0, 0}, point{1, 0, 0}, point{0, 1, 0}, point{1, 1, .2}
	up := point{0, 0, 1}
	next := point{-.19245, -.19245, .96225}
	for _, tc := range []struct {
		name   string
		normal point
		seam   bool
		count  int
	}{
		{"joined", next, false, 4}, {"uv edge", next, true, 5}, {"opposite", point{0, 0, -1}, false, 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := mesh{positions: []point{a, b, c, c, b, d}, normals: []point{up, up, up, tc.normal, tc.normal, tc.normal},
				tex: []uv{{0, 0}, {1, 0}, {0, 1}, {0, 1}, {1, 0}, {1, 1}}, indices: []uint32{0, 1, 2, 3, 4, 5}}
			if tc.seam {
				m.tex[3] = uv{.1, .9}
			}
			out := smooth(m)
			if len(out.positions) != tc.count || len(out.indices) != 6 || !reflect.DeepEqual(out, smooth(m)) {
				t.Fatal("unstable vertex or index count")
			}
			for j, k := range out.indices {
				if out.positions[k] != m.positions[j] || out.tex[k] != m.tex[j] || math.Abs(vector(out.normals[k]).Len()-1) > 1e-5 {
					t.Fatal("changed corner or invalid normal", j)
				}
			}
			if tc.seam && out.normals[out.indices[2]] != out.normals[out.indices[3]] {
				t.Fatal("visible shading crease at UV seam")
			}
		})
	}
}
