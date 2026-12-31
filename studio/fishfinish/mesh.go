package main

import (
	"fmt"
	"math"

	"github.com/go-gl/mathgl/mgl64"
)

type vec = mgl64.Vec3
type uv = [2]float32

const tau = math.Pi * 2

func v3(p [3]float32) vec { return vec{float64(p[0]), float64(p[1]), float64(p[2])} }
func f3(p vec) [3]float32 { return [3]float32{float32(p[0]), float32(p[1]), float32(p[2])} }
func (m *mesh) vertex(p, n vec, t uv) uint32 {
	k := uint32(len(m.pos))
	m.pos = append(m.pos, f3(p))
	m.norm = append(m.norm, f3(n))
	m.uv = append(m.uv, t)
	return k
}
func (m *mesh) check() error {
	for i, p := range m.pos {
		t := m.uv[i]
		if !(math.Abs(v3(m.norm[i]).Len()-1) < .015 && t[0] >= 0 && t[0] <= 1 && t[1] >= 0 && t[1] <= 1 && v3(p).Len() < .8 && p[1] >= 0) {
			return fmt.Errorf("invalid vertex %d at %v, normal %v, uv %v", i, p, m.norm[i], t)
		}
	}
	return nil
}

// Surface positions in metres. Differentiate on both sides of a shared
// sample so smooth surfaces stay continuous even at a UV seam.
func (m *mesh) patch(cols, rows int, surface func(u, v float64) vec, tex func(u, v float64) uv) {
	const h = .00001
	stride := uint32(cols + 1)
	for j := 0; j <= rows; j++ {
		for i := 0; i <= cols; i++ {
			u, v := float64(i)/float64(cols), float64(j)/float64(rows)
			du := surface(u+h, v).Sub(surface(u-h, v))
			dv := surface(u, v+h).Sub(surface(u, v-h))
			k := m.vertex(surface(u, v), du.Cross(dv).Normalize(), tex(u, v))
			if i > 0 && j > 0 {
				m.indices = append(m.indices, k-stride-1, k-stride, k, k-stride-1, k, k-1)
			}
		}
	}
}
func solid(x, y float32) func(float64, float64) uv {
	return func(u, v float64) uv { return uv{x + .02*float32(u-.5), y + .02*float32(v-.5)} }
}
