package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render/scene/surfaces"
)

const (
	walkWidth    = float32(3.7)
	walkLength   = float32(29.9)
	walkEnd      = walkLength/2 - 2.5
	walkSections = 12
	waveLength   = walkLength / walkSections
	mortarY      = float32(.095)
)

// The basalt and limestone band follows the clear path between the tree
// beds and the shop displays. Warp shared boundaries, not individual tiles,
// so the mortar stays narrow even on the steep part of each wave.
func mosaicWalk(variant int) (*gfx.MeshData, error) {
	rng := rand.New(rand.NewPCG(2401, uint64(variant+1)))
	vary := func() float32 { return rng.Float32()*2 - 1 }
	var stones []surfaces.Paver
	const bandStart, bandWidth = 1.136, 1.056
	const courses, pieces = 16, 36
	lay := func(corners [4]mgl32.Vec2, color vec, bevel float32) {
		stones = append(stones, surfaces.Paver{
			Corners: corners, Color: color, Rise: .0075 + .0016*vary(),
			Bevel: bevel * (1 + .19*vary()), UVOffset: mgl32.Vec2{vary(), vary()},
		})
	}
	var grid [courses + 1][pieces + 1]mgl32.Vec2
	for i := range grid {
		f := float32(i) / courses
		for j := range grid[i] {
			t := float32(j) / pieces
			if j != 0 && j != pieces {
				t += (.15*vary() + .16*float32(2*(i%2)-1)) / pieces
			}
			x := bandStart + bandWidth*f
			// Two straight rows on each side contain the curved field.
			if i > 1 && i < courses-1 {
				weight := min(1, float32(min(i-1, courses-1-i))/5)
				x += .161 * weight * float32(math.Sin(2*math.Pi*float64(t)))
				if j != 0 && j != pieces {
					x += .005 * vary()
				}
			}
			grid[i][j] = mgl32.Vec2{x, (t - .5) * waveLength}
		}
	}
	for i := range courses {
		for j := range pieces {
			c := vec{.78, .746, .65}.Mul(1 + .23*vary())
			if i == 0 || i == courses-1 || i >= 6 && i <= 9 {
				c = vec{.094, .107, .122}.Mul(1 + .36*vary())
			}
			q := [4]mgl32.Vec2{grid[i][j], grid[i][j+1], grid[i+1][j+1], grid[i+1][j]}
			center := q[0].Add(q[1]).Add(q[2]).Add(q[3]).Mul(.25)
			for k, p := range q {
				q[k] = p.Add(center.Sub(p).Mul(.05 + .019*vary()))
			}
			lay(q, c, .0037)
		}
	}
	// Running bond in larger flags on either side. Stagger the cross
	// joints and split the end flags to keep each section self contained.
	flags := func(left, right float32, rows int) {
		dx := (right - left) / float32(rows)
		for row := range rows {
			x := left + float32(row)*dx
			z := -waveLength / 2
			for j := 0; z < waveLength/2; j++ {
				step := .53 + .094*vary()
				if j == 0 && row%2 == 1 {
					step *= .54
				}
				end := z + step
				if end > waveLength/2-.205 {
					end = waveLength / 2
				}
				a, b := x+.0025, x+dx-.0025
				c, d := z+.0025, end-.0025
				tint := vec{.374, .383, .389}.Mul(.96 + .23*vary())
				if row%2 == 0 {
					tint[0] *= 1.084
				}
				lay([4]mgl32.Vec2{{a, c}, {a, d}, {b, d}, {b, c}}, tint, .009)
				z = end
			}
		}
	}
	flags(0, bandStart, 3)
	flags(bandStart+bandWidth, walkWidth, 4)
	return surfaces.Paving("wave mosaic and flagstones", stones)
}

func (s *harbor) paveWalk(side int, sign float32) {
	start := sign * (curbX + .116)
	rot := mgl32.Ident4()
	if sign < 0 {
		rot = mgl32.HomogRotate3DY(math.Pi)
	}
	// Stone plinths close the downhill faces under the projecting kerbs.
	bed := func(a, b, y float32) {
		base := float32(-.075)
		top := y + mortarY
		s.box(s.slate, timber, vec{sign * 4.51, (top + base) * .5, (a + b) * .5}, vec{1.902, (top - base) * .5, (b - a) * .5})
		count := int(math.Ceil(float64((b - a) / .77)))
		width := (b - a) / float32(count)
		for j := range count {
			z := a + (float32(j)+.5)*width
			tint := vec{.32, .35, .37}.Mul(.94 + .134*coastNoise(z*3, sign))
			s.add(s.kerb, s.wall, tint, vec{sign * curbX, y + .048, z}, vec{1, 1, (width - .008) / .74}, mgl32.Ident4())
		}
	}
	from := walkStart
	for i := 0; i <= len(streetFlights); i++ {
		to := walkEnd
		if i < len(streetFlights) {
			to = streetFlights[i].start
		}
		rise := float32(i*4) * walkRise
		bed(from, to, rise)
		count := 2
		if i == len(streetFlights) {
			count = 3
		}
		width := (to - from) / float32(count)
		for j := range count {
			z := from + (float32(j)+.5)*width
			mesh := s.walkway[(i+j+side)%len(s.walkway)]
			s.add(mesh, s.limestone, white, vec{start, rise + mortarY, z}, vec{1, 1, width / waveLength}, rot)
		}
		if i == len(streetFlights) {
			break
		}
		f := streetFlights[i]
		dz := (f.end - f.start) / 4
		for j := range 4 {
			a := to + float32(j)*dz
			y := rise + float32(j+1)*walkRise
			bed(a, a+dz, y)
			s.box(s.dressed, cream, vec{sign * 4.615, y + .081, a + dz/2 - .011}, vec{1.80, .022, dz/2 + .01})
		}
		from = f.end
	}
	s.streetGutters(sign)
}
