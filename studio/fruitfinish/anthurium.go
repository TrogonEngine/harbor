package main

import (
	"fmt"
	"github.com/go-gl/mathgl/mgl64"
	"math"
)

// The scan has four nearly horizontal spathes. Open each one around
// the joint with its stem. Follow the spadix through the UV seams and
// let the tilt fall away smoothly on the last few cm of stalk.
func openAnthurium(m *mesh) error {
	groups := connectedParts(*m, func(p point) bool { return p[1] > .36 })
	for _, bud := range []struct {
		joint       vec
		angle, turn float64
		pieces      int
	}{
		{vec{-.041, .55, 0}, .86, -.13, 2},
		{vec{-.106, .45, .014}, .68, -.28, 2},
		{vec{.087, .421, .10}, .65, .18, 2},
		{vec{.117, .506, 0}, .43, .14, 1},
	} {
		found := 0
		for _, part := range groups {
			dist := math.Inf(1)
			for _, i := range part {
				dist = min(dist, vector(m.positions[i]).Sub(bud.joint).Len())
			}
			if dist > .021 {
				continue
			}
			found++
			for _, i := range part {
				d := vector(m.positions[i]).Sub(bud.joint)
				w := min(1., max(0., (d[1]+.047)/.044))
				// Three spathes are separate meshes. Turn the entire
				// blade, including its downward-curled tip, as a unit.
				if bud.pieces == 2 && len(part) > 100 {
					w = 1
				}
				w = w * w * (3 - 2*w)
				r := mgl64.Rotate3DY(bud.turn * w).Mul3(mgl64.Rotate3DX(bud.angle * w))
				m.positions[i] = pointFrom(bud.joint.Add(r.Mul3x1(d.Mul(1 + .115*w))))
				m.normals[i] = pointFrom(r.Mul3x1(vector(m.normals[i])).Normalize())
			}
		}
		if found != bud.pieces {
			return fmt.Errorf("unexpected anthurium joint at %v: %d parts", bud.joint, found)
		}
	}
	return nil
}
