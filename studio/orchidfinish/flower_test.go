package main

import (
	"math"
	"testing"
)

// A pollen cap and a lip belong to each flower. Count connected UV patches
// independently of the tessellation, and reject zero-area triangles.
func TestFlowerPatches(t *testing.T) {
	for name, want := range map[string]int{"falena": 7, "pintada": 6, "cattleya": 3} {
		t.Run(name, func(t *testing.T) {
			var m mesh
			m.bloom(name)
			if err := m.check(); err != nil {
				t.Fatal(err)
			}
			group := roots(m)
			var seen [4]map[int]bool
			for i := range seen {
				seen[i] = map[int]bool{}
			}
			for i, uv := range m.uv {
				if uv[0] < .76 {
					t.Fatal("petal on original atlas")
				}
				seen[int(4*uv[1])][group[i]] = true
			}
			if len(seen[0]) != 5*want || len(seen[1]) != want || len(seen[2]) != want || len(seen[3]) == 0 {
				t.Fatalf("unexpected sepal/petal, lip, column or stem counts: %d %d %d %d", len(seen[0]), len(seen[1]), len(seen[2]), len(seen[3]))
			}
			pos := func(k int) vec { v := m.pos[m.indices[k]]; return vec{float64(v[0]), float64(v[1]), float64(v[2])} }
			for i := 0; i < len(m.indices); i += 3 {
				p := pos(i)
				area := pos(i + 1).Sub(p).Cross(pos(i + 2).Sub(p)).Len()
				if math.IsNaN(area) || area < 1e-12 {
					t.Errorf("collapsed face %d", i/3)
					break
				}
			}
		})
	}
}

func TestPruneKeepsUVSeams(t *testing.T) {
	m := mesh{
		pos:     [][3]float32{{0, .2, 0}, {.1, .2, 0}, {.1, .44, .1}, {0, .2, 0}, {0, .52, 0}, {.1, .6, 0}, {.14, .46, .09}, {.16, .49, .08}, {.15, .51, .11}, {0, .4, .16}, {.03, .41, .16}, {.02, .47, .19}},
		indices: []uint32{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11},
	}
	m.norm = make([][3]float32, len(m.pos))
	m.uv = make([][2]float32, len(m.pos))
	m.uv[3] = [2]float32{1, .5}
	p := prune("cattleya", m)
	if len(p.indices) != 9 || p.pos[0] != p.pos[3] || p.uv[3] != [2]float32{.75, .5} || p.pos[8] != m.pos[8] {
		t.Fatal("failed to preserve a leaf seam or bud attachment")
	}
}
