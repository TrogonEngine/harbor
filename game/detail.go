package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render/scene/surfaces"
)

// Batch painted metal, joinery and other small parts by material.
type detailMesh struct{ *gfx.MeshData }

func (p detailMesh) sweep(color vec, radius float32, sides int, closed bool, points ...vec) {
	t := surfaces.Tube{Path: points, Color: color, Radius: radius, Sides: sides, Closed: closed}
	if err := t.AppendTo(p.MeshData); err != nil {
		panic(err)
	}
}

func (p detailMesh) rod(c vec, radius float32, points ...vec) {
	p.sweep(c, radius, 8, false, points...)
}

func (p detailMesh) block(c, center, half vec, r float32) {
	tintedBlock(p.MeshData, center, half, r, c, mgl32.Vec2{})
}

func (p detailMesh) dome(c, center, half vec) {
	coloredPatch(p.MeshData, 16, 10, func(u, v float32) (vec, vec) {
		sn, cs := math.Sincos(float64(u) * 2 * math.Pi)
		y, r := math.Sincos((float64(v) - .5) * 3.125)
		return center.Add(vec{float32(cs*r) * half[0], float32(y) * half[1], -float32(sn*r) * half[2]}), c
	})
}

func arcPoint(origin vec, r float32, a float64) vec {
	s, c := math.Sincos(a)
	return origin.Add(vec{r * float32(c), r * float32(s), 0})
}

func (p detailMesh) hoop(c, origin vec, radius, wire float32, segments, sides int) {
	path := make([]vec, segments)
	for i := range path {
		path[i] = arcPoint(origin, radius, 2*math.Pi*float64(i)/float64(segments))
	}
	p.sweep(c, wire, sides, true, path...)
}

// Each patch has its own tangent frame. Sample the actual surface on
// both sides of the vertex so folds catch highlights as the viewer moves.
func coloredPatch(m *gfx.MeshData, cols, rows int, sample func(u, v float32) (vec, vec)) {
	first := uint32(len(m.Vertices) / gfx.MeshExtraVertexFloats)
	stride := uint32(cols + 1)
	const h = .001
	for j := 0; j <= rows; j++ {
		v := float32(j) / float32(rows)
		for i := 0; i <= cols; i++ {
			u := float32(i) / float32(cols)
			p, c := sample(u, v)
			r, _ := sample(u+h, v)
			l, _ := sample(u-h, v)
			b, _ := sample(u, v+h)
			a, _ := sample(u, v-h)
			t := r.Sub(l).Normalize()
			n := t.Cross(b.Sub(a)).Normalize()
			k := uint32(len(m.Vertices) / gfx.MeshExtraVertexFloats)
			m.Vertices = append(m.Vertices, p[0], p[1], p[2], n[0], n[1], n[2], u, v,
				t[0], t[1], t[2], 1, 0, 0, c[0], c[1], c[2], 1)
			if i*j > 0 {
				m.Indices = append(m.Indices, k-stride-1, k-stride, k, k-stride-1, k, k-1)
			}
		}
	}
	simplifyPatch(m, first, uint32(cols), uint32(rows))
}

func farLevel(m *gfx.MeshData) *gfx.MeshLOD {
	if len(m.LODs) == 0 {
		m.LODs = []gfx.MeshLOD{{}}
	}
	return &m.LODs[0]
}

// A coarse triangle covers four triangles of the original patch. The
// surfaces agree at its three corners, so their maximum separation is
// attained at an edge midpoint. Measure it in object space and let the
// renderer select this level only when it projects below one pixel.
func simplifyPatch(m *gfx.MeshData, first, cols, rows uint32) {
	lod := farLevel(m)
	if cols%2 != 0 || rows%2 != 0 {
		lod.Indices = append(lod.Indices, m.Indices[len(m.Indices)-int(cols*rows)*6:]...)
		return
	}
	point := func(i uint32) vec {
		k := int(i) * m.Format.Floats()
		return vec(m.Vertices[k : k+3])
	}
	measure := func(a, b uint32) {
		d := point(a).Add(point(b)).Mul(.5).Sub(point((a + b) / 2))
		lod.Error = max(lod.Error, d.Len())
	}
	for j := uint32(0); j < rows; j += 2 {
		for i := uint32(0); i < cols; i += 2 {
			a := first + j*(cols+1) + i
			b := a + 2
			c := a + 2*(cols+1)
			d := c + 2
			measure(a, b)
			measure(a, c)
			measure(a, d)
			measure(b, d)
			measure(c, d)
			lod.Indices = append(lod.Indices, a, b, d, a, d, c)
		}
	}
}
