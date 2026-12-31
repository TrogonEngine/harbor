package main

import (
	"math"
	"testing"
)

func TestFrondComponents(t *testing.T) {
	// Two leaves share only the centre of the crown. The first has
	// duplicate positions across a UV seam.
	m := mesh{positions: []point{{0, 0, 0}, {1, 0, 0}, {1, 1, 0}, {1, 1, 0}, {1, 2, 0}, {2, 2, 0}, {-1, 1, 0}, {-2, 1, 0}},
		indices: []uint32{0, 1, 2, 3, 4, 5, 6, 0, 7}}
	for _, tc := range []struct {
		radius          float64
		parts, vertices int
	}{{.21, 2, 7}, {-1, 1, 8}} {
		n, count := 0, 0
		for _, p := range components(m, vec{}, tc.radius) {
			if len(p) != 0 {
				n++
				count += len(p)
			}
		}
		if n != tc.parts || count != tc.vertices {
			t.Fatal("wrong number of parts or vertices", n, count)
		}
	}
}

func TestAlmondTrunk(t *testing.T) {
	m := mesh{positions: []point{{.15, 0, .1}, {1, 4, .16}},
		normals: []point{{0, 0, 1}, {.6, 0, .8}}}
	orig := m.positions[0]
	spreadAlmond(m)
	n := vector(m.normals[1])
	if m.positions[0] != orig || math.Abs(n.Len()-1) > .00001 || m.positions[1][2] == .16 {
		t.Fatal("bad root, crown or normal", m)
	}
}
