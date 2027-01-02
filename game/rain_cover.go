package game

import (
	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
)

const (
	rainCell = .02
	rainCols = 92
	rainRows = 40
)

// Heights above the local ground, sampled every 2 cm in the object's frame.
type rainCover [rainCols][rainRows]float32

// Rasterize the top surfaces once so rain can fall past the mirrors,
// under the handles and between leaves without runtime ray casts.
func (c *rainCover) cover(m *assets.Mesh, local mgl32.Mat4, base float32) {
	pts := make([]vec, m.VertexCount)
	for i := range pts {
		v := local.Mul4x1(vec(m.Position(i)).Vec4(1)).Vec3()
		pts[i] = vec{v[0]/rainCell + (rainCols-1)*.5, v[1] + base, v[2]/rainCell + (rainRows-1)*.5}
	}
	for i := 0; i < m.IndexCount(); i += 3 {
		a := pts[m.Index(i)]
		u := pts[m.Index(i+1)].Sub(a)
		v := pts[m.Index(i+2)].Sub(a)
		det := u[0]*v[2] - v[0]*u[2]
		if mgl32.Abs(det) < 1e-7 {
			continue
		}
		left, right := max(0, int(a[0]+min(0, u[0], v[0]))), min(rainCols-1, int(a[0]+max(0, u[0], v[0])))
		near, far := max(0, int(a[2]+min(0, u[2], v[2]))), min(rainRows-1, int(a[2]+max(0, u[2], v[2])))
		for x := left; x <= right; x++ {
			for z := near; z <= far; z++ {
				dx, dz := float32(x)-a[0], float32(z)-a[2]
				t, q := (dx*v[2]-dz*v[0])/det, (dz*u[0]-dx*u[2])/det
				if t >= 0 && q >= 0 && t+q <= 1 {
					c[x][z] = max(c[x][z], a[1]+u[1]*t+v[1]*q)
				}
			}
		}
	}
}

func (c *rainCover) height(x, z float32) float32 {
	i, j := x/rainCell+rainCols/2, z/rainCell+rainRows/2
	if i < 0 || j < 0 || int(i) >= len(c) || int(j) >= len(c[0]) {
		return 0
	}
	return c[int(i)][int(j)]
}
