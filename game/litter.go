package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
)

// The hanging leaf at the bottom of the mango fan lies flat in UV
// space. Take its outline from the same reduced mesh used in the crown.
func leafOutline(m gfx.MeshData) []mgl32.Vec2 {
	var leaf []mgl32.Vec2
	if len(m.LODs) < 2 {
		return nil
	}
	ix := m.LODs[len(m.LODs)-2].Indices
	for i := 0; i < len(ix); i += 3 {
		var tri [3]mgl32.Vec2
		inside := true
		for k, idx := range ix[i : i+3] {
			v := m.Vertices[int(idx)*m.Format.Floats():]
			u, w := v[6], v[7]
			if u < .248 || u > .584 || w < .33 || w > .44 {
				inside = false
				break
			}
			tri[k] = mgl32.Vec2{u, w}
		}
		if inside {
			leaf = append(leaf, tri[:]...)
		}
	}
	return leaf
}

// Match the diagonal used by the shelf triangles. Bilinear height can
// lift small leaves above the rock between the four grid samples.
func (a shelf) faceHeight(x, z float32) float32 {
	u, v := (x-a.x)/a.step, (z-a.z)/a.step
	if u < 0 || v < 0 || u >= float32(a.cols-1) || v >= float32(a.rows-1) {
		return -8
	}
	i, j := int(u), int(v)
	u -= float32(i)
	v -= float32(j)
	row := a.heights[i+j*a.cols:]
	return (1-max(u, v))*row[0] + min(u, v)*row[a.cols+1] + max(0, u-v)*row[1] + max(0, v-u)*row[a.cols]
}

func (a shelf) fallenLeaves(out *gfx.MeshData, leaf []mgl32.Vec2) {
	r := rand.New(rand.NewPCG(159, 821))
	for range 185 {
		z := 11.04 + r.Float32()*5.73
		x := -18.02 - r.Float32()*1.96 - max(0, 12.94-z)*.56
		y := a.faceHeight(x, z)
		if y < .085 || y > 1.1 {
			continue
		}
		axis := groveDir(2 * math.Pi * r.Float64())
		side := vec{-axis[2], 0, axis[0]}
		up := vec{a.faceHeight(x-.07, z) - a.faceHeight(x+.07, z), .14, a.faceHeight(x, z-.07) - a.faceHeight(x, z+.07)}.Normalize()
		if up[1] < .68 {
			continue
		}
		t := axis.Sub(up.Mul(axis.Dot(up))).Normalize()
		length := .094 + .146*r.Float32()
		tint := blend(vec{.91, .55, .21}, vec{3.85, .89, .31}, r.Float32()).Mul(.51 + .93*r.Float32())
		curl := .005 + .022*r.Float32()
		for _, uv := range leaf {
			u, v := (uv[0]-.416)*3, (uv[1]-.385)*3
			p := axis.Mul(length * u).Add(side.Mul(length * v))
			px, pz := x+p[0], z+p[2]
			py := a.faceHeight(px, pz) + .006 + curl*(3*u*u+8*v*v)
			n := up.Add(side.Mul(-2 * v)).Normalize()
			tan := t.Sub(n.Mul(n.Dot(t))).Normalize()
			out.Indices = append(out.Indices, uint32(len(out.Indices)))
			out.Vertices = append(out.Vertices, px, py, pz, n[0], n[1], n[2], uv[0], uv[1], tan[0], tan[1], tan[2], -1, 0, 0, tint[0], tint[1], tint[2], 1)
		}
	}
}

func (s *harbor) loadLitter(r *render.Renderer, fan gfx.MeshData, tex gfx.MaterialTextures) error {
	leaf := leafOutline(fan)
	data := gfx.MeshData{Label: "fallen mango leaves", Format: gfx.MeshPosNormalUVTangentUV1Color}
	for _, a := range s.shelves {
		if !a.acrossBay() && a.step <= .3 {
			a.fallenLeaves(&data, leaf)
		}
	}
	if len(data.Indices) == 0 {
		return nil
	}
	mesh, err := r.CreateMesh(&data)
	if err != nil {
		return err
	}
	mat, err := r.CreateMaterial(&gfx.MaterialDesc{Label: data.Label, DoubleSided: true, Textures: gfx.MaterialTextures{BaseColor: tex.BaseColor, Normal: tex.Normal}, Params: gfx.MaterialParams{BaseColor: white.Vec4(1), NormalScale: .43, Roughness: .84}})
	if err != nil {
		return err
	}
	s.tropical = append(s.tropical, gfx.Instance{Mesh: mesh, Material: mat, Transform: mgl32.Ident4(), Color: white.Vec4(1)})
	return nil
}
