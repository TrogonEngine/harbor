package game

import (
	"math"

	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// A half rosette shared by the street planters. Old fronds arch over
// the lip and new growth stands upright in the centre.
func fernSpray() *gfx.MeshData {
	m := &gfx.MeshData{Label: "sword fern", Format: gfx.MeshPosNormalUVTangentUV1Color}
	up := vec{0, 1, 0}
	for j, azimuth := range [...]float32{.17, 1.49, 2.84, .88, 2.21, 1.74} {
		out := vec{float32(math.Cos(float64(azimuth))), 0, float32(math.Sin(float64(azimuth)))}
		side := out.Cross(up)
		young := float32(j) / 5
		reach := 1.02 - .78*young*young
		rise := .38 + .79*young
		arch := .43 - .30*young
		curve := func(t float32) vec {
			return out.Mul(reach * t * (.32 + .68*t)).
				Add(up.Mul(t * (rise + 4*arch*(1-t)))).
				Add(side.Mul(.11 * t * t))
		}
		green := blend(vec{.066, .227, .029}, vec{.249, .469, .057}, young)
		coloredPatch(m, 12, 1, func(u, v float32) (vec, vec) {
			p := curve(u).Add(side.Mul((v - .5) * (.032 - .023*u)))
			return p, green.Mul(.65 + .63*u)
		})
		// Paired, folded leaflets narrow towards the tip. Attach them
		// directly to the samples used by the spine's triangle strip.
		for i := 2; i < 12; i++ {
			t := float32(i) / 12
			root := curve(t)
			along := curve(t + .01).Sub(curve(t - .01)).Normalize()
			normal := side.Cross(along).Normalize()
			length := .05 + .141*float32(math.Sin(float64(t)*math.Pi))
			for _, sign := range [...]float32{-1, 1} {
				direction := side.Mul(sign).Add(along.Mul(.36 + .54*t))
				// Keep the widest section when the distant mesh drops
				// the centre fold, or the fronds thin out to bare ribs.
				coloredPatch(m, 4, 2, func(u, v float32) (vec, vec) {
					fold := 2*v - 1
					width := .007 + .047*4*u*(1-u)
					p := root.Add(direction.Mul(u * length)).Add(along.Mul(fold * width))
					p = p.Add(normal.Mul(length*u*(.39-.58*u) - .27*width*fold*fold))
					return p, green.Mul((.51 + .46*t + .25*u) * (1 - .25*fold*fold))
				})
			}
		}
	}
	// The palm material uses UV.y for tip flutter. Derive the weight
	// from the distance to the shared root to keep each joint together.
	for i := 0; i < len(m.Vertices); i += m.Format.Floats() {
		p := vec(m.Vertices[i : i+3])
		m.Vertices[i+7] = .078 * p.Len()
		if p[1] == 0 {
			m.Vertices[i+7] = 0
		}
	}
	return m
}

// Older, low-hanging blades lose some chlorophyll towards the tips.
// UV.x runs from the narrow central rib to the edges of each frond.
func tintCrown(m *gfx.MeshData) *gfx.MeshData {
	stride := m.Format.Floats()
	verts := make([]float32, 0, len(m.Vertices)/stride*gfx.MeshExtraVertexFloats)
	for i := 0; i < len(m.Vertices); i += stride {
		v := m.Vertices[i : i+stride]
		edge := float32(math.Abs(float64(v[6]-.5)) * 2)
		age := min(1, max(0, .28-v[1]))
		light := .68 + .29*v[7] + .074*coastNoise(v[0]*8, v[2]*8)
		c := blend(vec{.435, .864, .605}, vec{.945, .655, .322}, age*age)
		if edge < .1 {
			c = vec{.993, .916, .52}
		}
		c = c.Mul(light)
		verts = append(verts, v...)
		verts = append(verts, 0, 0, c[0], c[1], c[2], 1)
	}
	m.Vertices = verts
	m.Format = gfx.MeshPosNormalUVTangentUV1Color
	return m
}
