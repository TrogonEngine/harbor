package game

import "math"

// The high ground is a second layer over the original coastal shelf.
// Its lobes stop inland so the lighthouse, moorings and tide line retain
// their surveyed elevations. Width and depth are the two basal radii.
var villageSpurs = [...]summit{
	{-38, 23, 26, 22, .32, 4.4},
	{-26, 41, 28, 29, .35, 7.35},
	{-17, 55, 28, 26, -.32, 16.3},
	{5, 58, 23, 23, .23, 6.4},
	{28, 47, 26, 27, -.46, 9.3},
	{37, 21, 22, 25, .33, 6.5},
}
var baySpurs = [...]summit{
	{-38, -59, 24, 16, .12, 4.9},
	{-23, -58, 14, 12, -.27, 3.8},
	{32, -70, 22, 19, .15, 7.9},
	{48, -70, 20, 15, -.24, 6.5},
}

// Interlocking, wooded ridges. The squared falloff joins the original
// shelf with zero slope, including along the sheltered side of the bay.
func highGround(x, z, h float32) float32 {
	if h < .05 {
		return h
	}
	if z < -87 || z > 80 {
		return h + ease((h-1)/7)*h*(.32+.13*coastNoise(x*.038, z*.041))
	}
	peaks := villageSpurs[:]
	if z < 0 {
		peaks = baySpurs[:]
	}
	u := x + 1.64*coastNoise(x*.072+3, z*.082)
	v := z + 1.48*coastNoise(x*.069, z*.087-7)
	var sum float32
	for _, p := range peaks {
		dx := (u - p.x) / p.width
		dz := (v - p.z - (u-p.x)*p.skew) / p.depth
		q := max(0, 1-dx*dx-dz*dz)
		a := p.height * q * q
		sum += a * a
	}
	if sum == 0 {
		return h
	}
	// Taper the extra height across the whole coastal slope. The narrow
	// toe of the old cliffs is still visible between the trees by the sea.
	cover := ease((h - .05) / 9)
	lift := float32(math.Sqrt(float64(sum)))
	return h + lift*cover*(1+.068*coastNoise(u*.13, v*.12))
}

// Hillside lanes climb from the back of the church to the last row of
// houses. Retain a flat bench below each row, then reunite with the ridge.
func villageBank(x, z, h float32) float32 {
	if z <= 30 || z >= 60 || x < -26 || x > 26 {
		return h
	}
	ax := float32(math.Abs(float64(x)))
	mask := ease((z-30)/3) * ease((26-ax)/5) * ease((60-z)/14)
	bench := highStreet + terraceY - .12 + 2.02*ease((z-31)/2.47) + 3.46*ease((z-39.4)/3.05)
	bench += 1.88*ease((ax-9)/7) + .21*coastNoise(x*.45, z*.23)
	return h + (bench-h)*mask
}
