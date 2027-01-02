package main

import (
	"encoding/binary"
	"fmt"
	"github.com/trogonengine/trogon/content/assets/bake/meshopt"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
)

// Thin leaf edges can move along their own boundaries. The default
// importer locks all open edges, which leaves few collapses on petals.
// Measure each level from the intact mesh and keep its original UV seams.
func shootLevels(name string, raw []byte) ([]byte, error) {
	var targets []int
	switch name {
	case "laje", "recife":
		targets = []int{2280, 1140, 650}
	case "leque", "salsa", "clusia":
		targets = []int{3500, 2050, 1100, 640}
	case "canoa":
		targets = []int{3200, 1750}
	case "costao":
		targets = []int{1500, 780}
	case "pilastra":
		targets = []int{6100, 4520, 3410}
	case "gradil":
		targets = []int{10400, 8700, 7200}
	case "relogio":
		targets = []int{9900, 8150, 6660}
	case "balcao":
		// The frame and the metalwork contain many narrow UV islands. Allow
		// simplification along their edges, preserving the near mesh untouched.
		targets = []int{13300, 11800, 10700}
	case "gelosia":
		targets = []int{9700, 7100, 5700}
	case "jacaranda":
		targets = []int{10400, 8000, 6750}
	case "coqueiro":
		targets = []int{3600, 2870, 2330}
	case "amendoeira":
		targets = []int{3500, 2680, 2010}
	case "ramo":
		targets = []int{3350, 2300, 1780}
	case "folhas":
		targets = []int{1050, 620, 350, 225}
	case "florada":
		targets = []int{2350, 1990, 1840}
	case "guaimbe":
		targets = []int{1930, 1320, 1040}
	case "silvestre":
		targets = []int{3200, 2300, 1700}
	case "bromelia":
		targets = []int{1600, 920, 600, 475}
	default:
		return raw, nil
	}
	guid, m, err := assets.DecodeMesh(raw, assets.DefaultLimits())
	if err != nil {
		return nil, err
	}
	data, err := m.MeshData()
	if err != nil {
		return nil, err
	}
	m.LODs = nil
	previous := len(data.Indices)
	for _, target := range targets {
		ix, deviation := meshopt.Simplify(data.Vertices, data.Format.Floats(), data.Indices, target*3, 0, nil)
		if len(ix) == 0 || len(ix)*100 > previous*95 {
			break
		}
		lod := assets.MeshLOD{Error: deviation, Indices: make([]byte, 0, len(ix)*m.IndexFormat.Size())}
		for _, k := range ix {
			if m.IndexFormat == assets.Index16 {
				lod.Indices = binary.LittleEndian.AppendUint16(lod.Indices, uint16(k))
			} else {
				lod.Indices = binary.LittleEndian.AppendUint32(lod.Indices, k)
			}
		}
		m.LODs = append(m.LODs, lod)
		previous = len(ix)
		fmt.Printf("%s level %d: %d triangles, error %.6f m\n", name, len(m.LODs), len(ix)/3, deviation)
	}
	if err := m.Validate(assets.DefaultLimits()); err != nil {
		return nil, err
	}
	return assets.EncodeMesh(guid, m), nil
}
