package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/core/contracts/gfx"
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
func (s *harbor) tiledRoof(origin vec, halfWidth, halfDepth float32, wall vec) {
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
	}
}

func (s *harbor) shopRoof(at facade, h float32, wall, accent vec, i int) {
	s.tiledRoof(at(-2, h, 0), 2, 2.5, wall)
	// A framed attic vent on each exposed end of the block.
	if i == 0 || i == 4 {
		z, rot := float32(1), mgl32.Ident4()
		if i == 4 {
			z, rot = -1, mgl32.HomogRotate3DY(math.Pi)
		}
		s.box(s.wall, cream, at(-2, h+.34, z*2.502), vec{.364, .219, .042})
		s.box(s.slate, timber, at(-2, h+.34, z*2.546), vec{.301, .161, .012})
		s.add(s.shutter, s.patina, accent, at(-2, h+.34, z*2.56), vec{1.61, .181, .6}, rot)
	}
}
