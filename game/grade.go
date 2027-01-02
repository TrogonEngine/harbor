package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// Landing levels follow the five shops on either side. The short flights
// fit between the palm beds and leave level space for the parked vehicles.
const (
	walkRise   = float32(.165)
	highStreet = 16 * walkRise
	walkStart  = walkEnd - walkLength
)

var streetFlights = [...]struct{ start, end float32 }{
	{-12.13, -11.07}, {-6.93, -5.83}, {-1.635, -.47}, {4.395, 5.486},
}

// Start each ramp before the stairs and level it out after the landing.
// Keep the loaded quay flat. The square is horizontal again at the top.
func roadLevel(z float32) float32 {
	var y float32
	for _, flight := range streetFlights {
		y += 4 * walkRise * ease((z-flight.start+1.29)/5.56)
	}
	return y
}

// The middle of the setts is crowned for drainage. A shallow course of
// darker stones sits in each gutter. Both fade out before the square.
func roadY(x, z float32) float32 {
	width := mgl32.Abs(x)
	band := ease((z+14)/3) * ease((10-z)/3)
	return roadLevel(z) + band*(.061*ease(1-width/2.55)-.021*ease(1-mgl32.Abs(width-2.47)/.18))
}

// Use the top face of each stone for rain and the line through the
// centres of the treads for the camera. The shop landings stay level.
func walkLevel(z float32, smooth bool) float32 {
	for i, f := range streetFlights {
		low := float32(i*4) * walkRise
		tread := (f.end - f.start) / 4
		if smooth {
			if z < f.start-tread/2 {
				return low
			}
			if z < f.end-tread/2 {
				return low + walkRise*((z-f.start)/tread+.5)
			}
		} else {
			if z < f.start {
				return low
			}
			if z < f.end {
				return low + walkRise*(1+float32(int((z-f.start)/tread)))
			}
		}
	}
	return highStreet
}

// Vertical offset from the building's local paving plane. Interpolate
// across the kerb over a short stride to avoid a sideways camera jump.
func streetLift(x, z float32, smooth bool) float32 {
	if z <= -14 {
		return 0
	}
	if z >= walkEnd {
		return highStreet
	}
	if !smooth {
		if mgl32.Abs(x) >= curbX-.116 {
			return walkLevel(z, false)
		}
		return roadY(x, z)
	}
	side := ease((mgl32.Abs(x) - curbX + .54) / .9)
	return roadY(x, z)*(1-side) + walkLevel(z, true)*side
}

func pavementHeight(x, z float32) float32 {
	return localPavement(x, z) + streetLift(x, z, true)
}

// One indexed surface replaces the repeated horizontal panels. All
// sections share a continuous metre-based UV field and lighting frame.
func streetSurface() *gfx.MeshData {
	m := &gfx.MeshData{Label: "graded cobblestone street", Format: gfx.MeshPosNormalUVTangent}
	const nx = 80
	const nz = 198
	for j := 0; j <= nz; j++ {
		z := float32(j)*.2 - 19.2
		for i := 0; i <= nx; i++ {
			x := float32(i-nx/2) * .15
			if j > 144 && (i < 12 || i > nx-12) {
				dir := float32(1)
				if i < 12 {
					dir = -1
				}
				x += dir * 4.8 * float32(max(12-i, i-(nx-12))) / 12
			}
			const d = .06
			dx := (roadY(x+d, z) - roadY(x-d, z)) / (2 * d)
			dz := (roadY(x, z+d) - roadY(x, z-d)) / (2 * d)
			n := vec{-dx, 1, -dz}.Normalize()
			t := vec{1, dx, 0}.Normalize()
			m.Vertices = append(m.Vertices, x, roadY(x, z), z, n[0], n[1], n[2], x/2.4+.5, z/2.4, t[0], t[1], t[2], -1)
			if i > 0 && j > 0 {
				a := uint32(j*(nx+1) + i)
				m.Indices = append(m.Indices, a-nx-2, a-1, a, a-nx-2, a, a-nx-1)
			}
		}
	}
	return m
}

// Lift rigid, authored details as a unit so the walls stay plumb and a
// lamp stays in its socket. Transform the light sources at the same time.
func (s *harbor) liftBlock(first, light int, dy float32) {
	for i := first; i < len(s.objects); i++ {
		s.objects[i].Transform[13] += dy
	}
	for i := light; i < len(s.lights); i++ {
		s.lights[i].Position[1] += dy
	}
}

func (s *harbor) streetGutters(sign float32) {
	for j := range 5 {
		z := float32(j)*5.25 - 16.25
		x := sign * (curbX - .23)
		y := roadY(x, z)
		slope := float32(math.Atan(float64((roadY(x, z+.22) - roadY(x, z-.22)) / .44)))
		rot := mgl32.HomogRotate3DX(-slope)
		s.add(s.cube, 0, vec{.006, .006, .006}, vec{x, y + .009, z}, vec{.106, .003, .224}, rot)
		s.add(s.grate, s.zinc, vec{.73, .68, .62}, vec{x, y + .014, z}, white, rot)
	}
}
