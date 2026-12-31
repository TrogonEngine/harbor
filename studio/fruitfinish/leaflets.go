package main

import (
	"image"
	"math"
)

// Rasterise a frond in its original UV islands before fanning it out.
// The two faces share a pattern in object space. Preserve the rib along
// the upper edge and open uneven slits towards the hanging leaf tips.
func cutLeaflets(m mesh, atlas *image.NRGBA, hub, tip vec, indices []int) {
	dir := vec{tip[0], tip[1], 0}.Normalize()
	across := vec{-dir[1], dir[0], 0}
	if across[1] < 0 {
		across = across.Mul(-1)
	}
	type coord struct{ u, v float64 }
	type texel struct {
		x, y, bin int
		u, v      float64
	}
	var pixels []texel
	pos := map[uint32]coord{}
	for _, i := range indices {
		p := vector(m.positions[i]).Sub(hub)
		pos[uint32(i)] = coord{p.Dot(dir), p.Dot(across)}
	}
	const bins = 96
	var lo, hi [bins]float64
	for i := range bins {
		lo[i], hi[i] = 10, -10
	}
	size := float64(atlas.Bounds().Dx())
	for i := 0; i < len(m.indices); i += 3 {
		a, b, c := m.indices[i], m.indices[i+1], m.indices[i+2]
		pa, ok := pos[a]
		if !ok {
			continue
		}
		pb, ok := pos[b]
		if !ok {
			continue
		}
		pc, ok := pos[c]
		if !ok {
			continue
		}
		pixel := func(k uint32) (float64, float64) { return float64(m.tex[k][0]) * size, float64(m.tex[k][1]) * size }
		ax, ay := pixel(a)
		bx, by := pixel(b)
		cx, cy := pixel(c)
		denom := (bx-ax)*(cy-ay) - (by-ay)*(cx-ax)
		if math.Abs(denom) < .001 {
			continue
		}
		for y := int(min(ay, by, cy)); y <= int(max(ay, by, cy)); y++ {
			for x := int(min(ax, bx, cx)); x <= int(max(ax, bx, cx)); x++ {
				dx, dy := float64(x)+.5-ax, float64(y)+.5-ay
				p, q := (dx*(cy-ay)-dy*(cx-ax))/denom, (dy*(bx-ax)-dx*(by-ay))/denom
				if p < 0 || q < 0 || p+q > 1 {
					continue
				}
				u := pa.u*(1-p-q) + pb.u*p + pc.u*q
				v := pa.v*(1-p-q) + pb.v*p + pc.v*q
				j := min(bins-1, max(0, int(u/tip.Len()*bins)))
				lo[j], hi[j] = min(lo[j], v), max(hi[j], v)
				pixels = append(pixels, texel{x, y, j, u, v})
			}
		}
	}
	for _, p := range pixels {
		span := hi[p.bin] - lo[p.bin]
		if span < .015 {
			continue
		}
		down := (hi[p.bin] - p.v) / span
		t := p.u / tip.Len()
		u := p.u - (.36+.40*t)*(.26*down*span+.74*(.1-p.v))
		phase := 32*u + .84*math.Sin(11*u) + .31*math.Cos(34*u)
		seed := int(math.Floor(phase))
		split := grain(seed, 32)
		edge := math.Abs(phase - float64(seed) - .5)
		shade := .62 + .53*grain(seed, 7) + .24*edge
		c := atlas.NRGBAAt(p.x, p.y)
		if down > .09 && t < .98 {
			if edge > .50-(.08+.17*down+.18*split)*ramp((down-.11)*3.6) || down > .78+.22*grain(seed, 9) {
				c.A = 0
			}
			c.R = byte(min(255, float64(c.R)*shade))
			c.G = byte(min(255, float64(c.G)*shade))
			c.B = byte(min(255, float64(c.B)*shade))
			atlas.SetNRGBA(p.x, p.y, c)
		}
	}
}
