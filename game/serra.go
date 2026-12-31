package game

import "math"

// The high ground is a second layer over the original coastal shelf.
// Its lobes stop inland so the lighthouse, moorings and tide line retain
// their surveyed elevations. Width and depth are the two basal radii.
var villageSpurs = [...]summit{
	{-41, 17, 15, 17, .33, 12.4},
	{-35, 32, 19, 22, .57, 14.8},
	{-26, 45, 17, 18, .28, 19.2},
	{-16, 57, 13, 15, -.29, 26.4},
	{-4, 58, 11, 14, -.3, 5.4},
	{12, 58, 13, 18, -.47, 6.5},
	{24, 46, 17, 19, -.62, 14.2},
	{36, 34, 18, 21, -.1, 10.6},
	{38, 18, 15, 14, .42, 15.8},
	{44, 10, 10, 12, .08, 8.2},
}
var baySpurs = [...]summit{
	{-42, -57, 15, 9, .38, 8.2},
	{-33, -61, 16, 11, -.34, 8.3},
	{-23, -54, 9, 6, .29, 4.8},
	{23, -69, 11, 8, .2, 5.1},
	{37, -70, 11, 10, .24, 14.3},
	{47, -71, 14, 9, .2, 8.7},
}

// Rounded shoulders, a steeper seaward face and longitudinal fractures.
// Blend intersecting spurs with a short saddle instead of adding their
// full heights where they meet.
func highGround(x, z, h float32) float32 {
	if h < .05 {
		return h
	}
	if z < -87 || z > 80 {
		// A quieter, folded skyline beyond the near islands.
		return h + ease((h-1)/7)*h*(.56+.26*coastNoise(x*.067, z*.05))
	}
	peaks := villageSpurs[:]
	if z < 0 {
		peaks = baySpurs[:]
	}
	u := x + 1.32*coastNoise(x*.112+3, z*.12) + .42*coastNoise(x*.27, z*.31)
	v := z + 1.69*coastNoise(x*.096, z*.13-7) + .32*coastNoise(z*.41, x*.28)
	var rise float32
	for _, p := range peaks {
		dx := (u - p.x) / p.width
		dz := (v - p.z - (u-p.x)*p.skew) / p.depth
		q := 1 - dx*dx - dz*dz
		if q <= 0 {
			continue
		}
		a := p.height * q * (1.61 - .61*q)
		join := max(0, 1-float32(math.Abs(float64(rise-a)))/3)
		rise = max(rise, a) + .71*join*join*min(1, min(rise, a))
	}
	if rise == 0 {
		return h
	}
	// Cut runoff channels down the face, broken by horizontal granite ribs.
	seam := coastNoise(u*.274+v*.089, v*.068) + .21*coastNoise(x*.62, z*.15)
	gully := ease(1 - 4*float32(math.Abs(float64(seam))))
	cut := 1 + .096*coastNoise(u*.18, v*.16) + .034*coastNoise(x*.45, z*.34) - .103*gully
	weight := ease((h - .05) / 4.91)
	if z > 0 {
		// Keep the flower beds and the low approach to the chapel intact.
		weight *= max(ease((float32(math.Abs(float64(x)))-25)/8), ease((z-39)/12))
	}
	return h + weight*rise*cut
}

// Hillside lanes climb from the back of the church to the last row of
// houses. Retain a flat bench below each row, then reunite with the ridge.
func villageBank(x, z, h float32) float32 {
	if z <= 30 || z >= 57 || x < -26 || x > 26 {
		return h
	}
	ax := float32(math.Abs(float64(x)))
	mask := ease((z-30)/3) * ease((26-ax)/5) * ease((57-z)/10)
	bench := terraceY - .12 + 2.02*ease((z-31)/2.47) + 3.46*ease((z-39.4)/3.05)
	bench += 1.88*ease((ax-9)/7) + .21*coastNoise(x*.45, z*.23)
	return h + (bench-h)*mask
}
