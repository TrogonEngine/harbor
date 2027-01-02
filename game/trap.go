package game

import (
	"math"

	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// All dimensions are in the wrapped parcel's local frame, in metres.
const (
	trapEnd    = .458
	trapRadius = .248
	trapY      = .838
)

// The two skids stop the round pot rolling off the parcel. Bind the
// split cane to four hoops, leaving an open funnel at either end.
func fishTrap() *gfx.MeshData {
	p := detailMesh{&gfx.MeshData{Label: "cane fish trap and marker floats", Format: gfx.MeshPosNormalUVTangentUV1Color}}
	cane := vec{.84, .47, .17}
	twine := vec{.036, .35, .31}
	flax := vec{.92, .78, .51}
	at := func(x, radius float32, angle float64) vec {
		s, c := math.Sincos(angle)
		return vec{x, trapY + radius*float32(c), radius * float32(s)}
	}
	hoop := func(color vec, x, radius, wire float32) {
		var path [40]vec
		for i := range path {
			path[i] = at(x, radius, float64(i)*math.Pi/20)
		}
		p.sweep(color, wire, 8, true, path[:]...)
	}
	for i := range 32 {
		a := float64(i) * math.Pi / 16
		wood := cane.Mul(.65 + .068*float32((i*3)%6))
		p.rod(wood, .015, at(-trapEnd, .221, a), at(0, .232, a), at(trapEnd, .221, a))
	}
	for _, side := range []float32{-1, 1} {
		p.block(cane.Mul(.57), vec{0, .572, .147 * side}, vec{.498, .073, .033}, .009)
		hoop(cane, side*trapEnd, .221, .019)
		hoop(twine, side*.43, .235, .012)
		hoop(twine, side*.16, .243, .012)
		hoop(flax, side*.139, .244, .007)
		hoop(flax, side*.245, .079, .009)
		// Opposite windings form diamond mesh around the small opening.
		for i := range 16 {
			for _, twist := range []float64{-1, 1} {
				var line [6]vec
				for j := range line {
					u := float32(j) / 5
					angle := float64(i)*math.Pi/8 + twist*float64(u)*1.23
					line[j] = at(side*(trapEnd-.213*u), .22-.141*u, angle)
				}
				p.sweep(twine, .0044, 6, false, line[:]...)
			}
		}
	}
	// Suspend two painted floats from the lashings on the street side.
	for i, color := range []vec{{1, .083, .008}, {1, .49, .012}} {
		x := .16 * float32(2*i-1)
		center := vec{x, .609 + .057*float32(i), -.299}
		eye := center.Add(vec{0, .149, 0})
		p.rod(flax, .008, at(x, .249, -1.1), vec{x, .901, -.273}, eye)
		p.hoop(flax, eye, .021, .006, 12, 6)
		p.rod(twine, .022, center, eye.Sub(vec{0, .019, 0}))
		coloredPatch(p.MeshData, 24, 24, func(u, v float32) (vec, vec) {
			a := 2 * math.Pi * float64(u)
			y, r := math.Sincos((float64(v) - .5) * 3.13)
			r *= .094 - .023*y
			pos := center.Add(vec{float32(r * math.Cos(a)), .128 * float32(y), -float32(r * math.Sin(a))})
			paint := color
			if v >= .42 && v <= .56 || v > .65 && v < .72 {
				paint = vec{1, .94, .75}
			}
			return pos, paint
		})
	}
	return p.MeshData
}
