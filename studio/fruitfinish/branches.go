package main

import "fmt"

// The mango export has a connected trunk and crown and separate fruit.
// The branch export has one connected stem and fruit, with twelve leaf
// islands. Weld across UV seams only to find those groups. Keep each
// corner's original texture coordinates and normals in the output.
func branchParts(m *mesh, leaves bool) error {
	parent := map[point]point{}
	var root func(point) point
	root = func(p point) point {
		next, ok := parent[p]
		if !ok || p == next {
			return p
		}
		parent[p] = root(next)
		return parent[p]
	}
	for i := 0; i < len(m.indices); i += 3 {
		a := root(m.positions[m.indices[i]])
		for _, j := range m.indices[i+1 : i+3] {
			b := root(m.positions[j])
			if b != a {
				parent[b] = a
			}
		}
	}
	counts := map[point]int{}
	var main point
	for _, p := range m.positions {
		r := root(p)
		counts[r]++
		if counts[r] > counts[main] {
			main = r
		}
	}
	if (leaves && len(counts) != 13) || (!leaves && len(counts) != 22) {
		return fmt.Errorf("unexpected Meshy export with %d connected parts", len(counts))
	}
	var out mesh
	remap := map[uint32]uint32{}
	for _, index := range m.indices {
		if (root(m.positions[index]) == main) == leaves {
			continue
		}
		idx, ok := remap[index]
		if !ok {
			idx = uint32(len(out.positions))
			remap[index] = idx
			out.positions = append(out.positions, m.positions[index])
			out.normals = append(out.normals, m.normals[index])
			out.tex = append(out.tex, m.tex[index])
		}
		out.indices = append(out.indices, idx)
	}
	*m = out
	return nil
}
