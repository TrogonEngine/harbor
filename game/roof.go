package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

const roofPitch = .45 // metres of rise per metre of run

// Both ends need limewash. Differences in height also expose the gables
// between neighbouring houses when looking up the lane.
func shopGables() *gfx.MeshData {
	m := &gfx.MeshData{Label: "limewashed gables", Format: gfx.MeshPosNormalUVTangent}
	for _, sign := range []float32{-1, 1} {
		z := sign * 2.498
		m.Vertices = append(m.Vertices,
			-2*sign, 0, z, 0, 0, sign, 0, 1, sign, 0, 0, -1,
			2*sign, 0, z, 0, 0, sign, 1, 1, sign, 0, 0, -1,
			0, 2*roofPitch, z, 0, 0, sign, .5, 0, sign, 0, 0, -1)
	}
	m.Indices = []uint32{0, 1, 2, 3, 4, 5}
	return m
}

func ridgeTiles() *gfx.MeshData {
	// Overlapping clay collars along the crest, turned about the Z axis
	// when the mesh is placed. Cap the ends visible above the cornice.
	profile := []ring{{.001, -2.55}, {.086, -2.55}}
	for i := range 15 {
		z := float32(i)*.34 - 2.55
		profile = append(profile, ring{.104, z + .008}, ring{.104, z + .035},
			ring{.096, z + .044}, ring{.088, z + .337})
	}
	profile = append(profile, ring{.001, 2.55})
	return turned("clay ridge tiles", 16, profile...)
}

// The origin sits at the middle of the wall plate. The gables and
// ridge scale with the building, the tile thickness stays constant.
func (s *harbor) tiledRoof(origin vec, halfWidth, halfDepth float32, wall vec, closeUp bool) {
	const thickness = float32(.055)
	run := halfWidth + .4
	slope := float32(math.Sqrt(1 + roofPitch*roofPitch))
	angle := float32(math.Atan(roofPitch))
	s.add(s.gables, s.wall, wall, origin, vec{halfWidth / 2, halfWidth / 2, halfDepth / 2.5}, mgl32.Ident4())
	ridge := origin.Add(vec{0, halfWidth*roofPitch + 2*thickness*slope, 0})
	s.add(s.ridge, s.clay, white, ridge, vec{1, (halfDepth + .05) / 2.55, 1}, mgl32.HomogRotate3DX(math.Pi/2))
	for _, k := range []float32{-1, 1} {
		rotation := mgl32.HomogRotate3DZ(-k * angle)
		center := origin.Add(vec{k * run / 2, (halfWidth-run/2)*roofPitch + thickness*slope, 0})
		s.add(s.cube, s.roof, white, center, vec{run*slope/2 + .022, thickness, halfDepth + .04}, rotation)
		if !closeUp {
			// On the background ridge only the continuous tile bed is visible.
			continue
		}
		tip := center.Add(rotation.Mat3().Mul3x1(vec{k * (run*slope/2 + .022), thickness, 0}))
		if k < 0 {
			rotation = rotation.Mul4(mgl32.HomogRotate3DY(math.Pi))
		}
		s.add(s.eave, s.clay, white, tip, vec{1, 1, (halfDepth + .04) / 2.5}, rotation)
	}
}

// One strip of tapered clay tile ends for a complete eave. Each end has a
// rounded lip and a dark underside visible from the street. Scale only the
// length along the eave so that the thickness is constant on every roof.
func eaveTiles() *gfx.MeshData {
	m := &gfx.MeshData{Label: "barrel tile eaves", Format: gfx.MeshPosNormalUVTangentUV1Color}
	const count, segments = 26, 6
	// Each face is a ruled surface. Two rings suffice along the length.
	// Halve the arc samples once the lost sagitta is less than a pixel.
	lod := gfx.MeshLOD{Error: .091 * (1 - float32(math.Cos(math.Pi/segments)))}
	for i := range count {
		center := (float32(i)+.5)*5/count - 2.5
		c := vec{1, .89, .77}.Mul(.78 + .047*float32((i*13)%9))
		for j := range 3 {
			first := uint32(len(m.Vertices) / m.Format.Floats())
			coloredPatch(m, segments, 1, func(u, v float32) (vec, vec) {
				a := math.Pi * (float64(u) - .5)
				s, t := math.Sincos(a)
				// In local coordinates the upper roof plane is y = 0.
				x, r, color := -.29+.39*v, .076+.015*v, c
				switch j {
				case 1:
					x, r, color = .10, .091-.017*v, c.Mul(1.17-.25*v)
				case 2:
					x, r, color = .10-.39*v, .074-.015*v, c.Mul(.46)
				}
				return vec{x, -.009 + r*float32(t), center + r*float32(s)}, color
			})

			for a := first; a < first+segments; a += 2 {
				b := a + segments + 1
				lod.Indices = append(lod.Indices, a, a+2, b+2, a, b+2, b)
			}
		}
	}
	m.LODs = []gfx.MeshLOD{lod}
	return m
}
