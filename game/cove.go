package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
)

// A sheltered beach below the market, between two unequal headlands.
// Return the approximate Z of the tide line for a given easting. Keep
// the centre open for the rowing boat and pull both beaches out past it.
func beachLine(x float32) float32 {
	a := mgl32.Abs(x)
	head := ease((a - 14) / 21)
	if x > 0 {
		head = .74 * ease((a-11)/17)
	}
	coves := 1.06*coastNoise(.122*x, 4.23) + .36*coastNoise(.38*x, 1.5) + .13*coastNoise(1.18*x, 7)
	line := -19.14 - ease((a-4.95)/5.9)*(2.12+coves) - 5.58*head
	turn := float32(36)
	if x > 0 {
		turn = 29
	}
	return line + 37*ease((a-turn)/(60-turn))
}

// A single continuous mass under the street, gardens, beach and hills.
// One gently curved profile runs beneath both the boats and the beach.
// Apply before erosion, so waves, plant roots and the visible mesh agree.
func coveHeight(x, z, old float32) float32 {
	a := mgl32.Abs(x)
	if a >= 60 || z > 43 {
		return old
	}
	d := z - beachLine(x)
	outside := ease((a - 5.1) / 3.2)
	if d < 0 {
		// One continuous bed. A wide, shallow depression leaves enough
		// draft at the moorings without carving a slot across the sand.
		r := -d
		u := r / (1 + .13*coastNoise(.13*x, 2.5))
		drop := max(0, u-8)
		depth := .084*u + .0026*u*u + .021*drop*drop
		basin := 1 - ease(mgl32.Abs(x+1.25*coastNoise(.12*x, .16*z))/11.35)
		depth += .041 * r * basin
		ripple := float32(math.Sin(float64(u*1.25 + coastNoise(.3*x, .21*z))))
		depth += ease(u/1.4) * (.035*coastNoise(x*.42, z*.68) + .017*coastNoise(x*.94, z*.94) + .031*ripple)
		depth += ease((a-39)/12) * .8 * r
		return max(old, seaLevel-depth)
	}
	noise := .23*coastNoise(x*.34, z*.32) + .094*coastNoise(x*.91, z*.72) + .035*coastNoise(x*2.1, z*2.4)
	profile := seaLevel + .136*d + .45*noise*ease(d/4)
	// Shallow bars left by swash. Vary the crest spacing and break
	// them up across the face, fading to zero below the waterline.
	if d < 7 && a > 6 {
		u := d + .23*coastNoise(.82*x, 1.28*z) + .31*coastNoise(.45*x, .2*z)
		crest := float32(math.Sin(float64(u*6.2 + .54*u*u*.16 + .68*coastNoise(1.19*x, .83*z))))
		amplitude := .018 + .014*coastNoise(.54*x, .65*z)
		profile += ease(d/.72) * ease((7-d)/2) * ease((a-6)/2) * (amplitude*crest + .036*coastNoise(1.79*x, 2.24*z))
	}
	// The back gardens climb towards the old ridge, with a pair of
	// lower shoulders facing the bay. Leave the mango grove undisturbed.
	rise := ease((d - 4.35) / 13.6)
	bank := .42 + rise*(2.37+1.82*coastNoise(x*.092, z*.082)+.62*coastNoise(.21*x, .14*z))
	for _, p := range [...]summit{{-33, -9, 16, 15, -.23, 4.23}, {-17, -5, 8, 11, .38, 1.26}, {32, -6, 18, 14, .17, 3.74}, {22, -13, 9, 9, -.37, 1.74}} {
		u, v := (x-p.x)/p.width, (z-p.z-(x-p.x)*p.skew)/p.depth
		q := max(0, 1-u*u-v*v)
		bank += q * q * p.height
	}
	bank += noise * 1.26
	back := ease((d - 3.3) / 5.9)
	y := profile + (bank-profile)*back
	// The paving is laid into the bank. Its outer edge disappears
	// into sand in front of the end houses instead of projecting at sea.
	street := roadLevel(z) - .14
	street = min(street, seaLevel+.48*d)
	outer := ease((a - 7.45) / 6.1)
	shoulder := street + .27 + .43*noise
	garden := shoulder + (max(y, street)-shoulder)*outer
	garden = min(garden, profile+.32*ease((d-2)/2.7)+5*rise)
	y = street + (garden-street)*outside
	// Blend back into the eroded natural hills and the existing terraces.
	w := ease((60-a)/8) * ease((43-z)/11)
	// A lower bench connects the gardens to the foot of the wooded
	// slope, including where the old inlet used to cut behind the houses.
	bench := ease((z-2.2)/8) * ease((a-12)/4.5)
	y += (max(.08, .38+noise) - y) * bench
	if x < 0 && z > 9 && z < 21 {
		y += (-.13 - y) * ease((z-9)/3) * ease((21-z)/3) * ease((x+18.2)/.64) * ease((-14-x)/2)
	}
	if a < 10.75 && z < -12 {
		apron := ease((z+17.4)/1.22) * ease((-12-z)/1.05) * ease((10.75-a)/.53)
		y -= apron * max(0, y-.018)
	}
	return max(old, y-(1-w)*(y+8))
}

func beachExposure(y float32) float32 {
	depth := max(0, seaLevel-y)
	return (.455 + .545*ease((y-seaLevel)/.54)) / (1 + .65*depth)
}

// Finer and brighter than the exposed rock. Grade from wet sand through
// the dry upper beach to soil and isolated pockets of grass.
func beachColor(x, y, z, up, grain, patch float32, soil vec) vec {
	if z >= -7 || z < -52 || y > 1.18 {
		return soil
	}
	wet := ease((y + .31 + .065*grain + .047*patch) / .46)
	edge := .31 + .31*coastNoise(.24*x, z*.28) + .14*patch + .09*grain
	sand := blend(vec{.437, .395, .348}, vec{.754, .708, .629}, wet)
	// The receding swash sorts the dark and pale grains into ribbons.
	swash := z - beachLine(x) + .32*coastNoise(x*.68, 1.2) + .095*grain
	seam := ease(1 - mgl32.Abs(swash-2.19)/.38)
	shell := ease(1 - mgl32.Abs(swash-2.6)/.27)
	// The wet grains darken continuously under the swash. The bed loses
	// red light first, without an abrupt change on the waterline.
	water := ease((seaLevel + .17 - y) / .38)
	sand = blend(sand, vec{.364, .361, .333}, water)
	sand = sand.Mul(.99 + .068*grain + .139*patch - .23*seam + .151*shell)
	coverage := ease((edge+.36-y)/.48) * ease((up-.61)/.29) * ease((-7-z)/4)
	return blend(soil, sand, coverage)
}

// Reserve the built strip and the strand. The corners of the houses
// need more clearance for crowns than for low scrub.
func gardenSite(x, z, y, clearance float32) bool {
	a := mgl32.Abs(x)
	if z < -16.1 && a < 19 || z < -7 && y < .34+.19*coastNoise(x*.26, z*.38) {
		return false
	}
	if z < 18 && a < 10.7+clearance {
		return false
	}
	return z < 9.2 || z > 18 || a > 16.7
}

// Low shelves of rock sit on the two sides of the bay.
// Strike varies between groups but the broken faces of adjacent pieces
// stay roughly parallel. The taller fragments lie nearly flat in the bed.
func (s *harbor) beachRocks() {
	if len(s.shelves) == 0 {
		return
	}
	for _, p := range [...]vec{{-40, 1.36, 3.7}, {-34, .4, 3.18}, {-29, 2.82, 2.01}, {29, .08, 3.87}, {35.4, 1.08, 2.41}} {
		x, z, k := p[0], beachLine(p[0])+p[1], p[2]
		s.add(s.granite.mesh, s.granite.mat, white.Mul(.72), vec{x, s.seabed(x, z) - .08*k, z}, vec{k, k * .8, k}, mgl32.HomogRotate3DY(x).Mul4(s.granite.unit))
	}
	s.inshoreRocks(func(piece beachProp, pos, tint vec, model mgl32.Mat4) {
		s.add(piece.mesh, piece.mat, tint, pos, white, model)
	})
}

// Replay the same deterministic placements when building the wave bed.
func (s *harbor) inshoreRocks(place func(piece beachProp, pos, tint vec, model mgl32.Mat4)) {
	r := rand.New(rand.NewPCG(751, 87))
	shapes := rand.New(rand.NewPCG(1854, 31))
	for _, g := range [...]struct{ x, distance, length, yaw float32 }{
		{-25, 2.04, 2.88, .73}, {-21.65, 4.53, 2.75, .45}, {-19.42, 5.48, 1.74, -.64},
		{-19.87, 4.16, 1.26, -.51}, {-16.58, 7.49, 2.9, .14}, {-12.39, 8.42, 1.83, -.8}, {-10.12, 7.03, .95, -.8},
		{10.38, 8.66, 2.68, .62}, {13.08, 4.72, 2.84, .42}, {12.22, 5.48, 1.19, -.4},
		{15.64, 6.19, 2.38, .41}, {16.84, 7.54, 1.39, .28}, {19.55, 4.65, 1.97, 1.25},
		{21.91, 4.14, 3.21, -.83}, {23.2, 2.12, 2.16, -.53}, {26.61, 8.16, 3.7, .3},
	} {
		sn, cs := math.Sincos(float64(g.yaw))
		// A common strike, with irregular fractures, tilt and smaller
		// spalls. Keep each group asymmetric when seen from above.
		parts := []vec{{0, 0, 1}, {-.19, .24, .64}, {.45, -.14, .48}, {-.62, .03, .31}, {.27, .37, .25}}
		count := 3 + shapes.IntN(6)
		for range count {
			parts = append(parts, vec{1.44 * (shapes.Float32() - .5), 1.12 * (shapes.Float32() - .5), .065 + .156*shapes.Float32()})
		}
		for i, p := range parts {
			p[1] += .34 * (shapes.Float32() - .5)
			if i > 0 {
				p[0] += .31 * (shapes.Float32() - .5)
				p[2] *= .71 + .62*shapes.Float32()
			}
			dx := (p[0] + .13*(r.Float32()-.5)) * g.length
			dz := (p[1] + .08*(r.Float32()-.5)) * g.length
			x := g.x + float32(cs)*dx + float32(sn)*dz
			z := beachLine(g.x) - g.distance - float32(sn)*dx + float32(cs)*dz
			ground := s.seabed(x, z)
			if ground > seaLevel+.06 || ground < seaLevel-1.64 || mgl32.Abs(x) < 7.55 {
				continue
			}
			k := p[2] * g.length
			piece, thick := s.ledge, float32(.85)
			if i == 1 || i == 3 || (i == 0 && (g.yaw < 0 || g.x == 15.64)) || (i >= 5 && shapes.Float32() > .48) {
				piece, thick = s.reef, .39
			}
			yaw := g.yaw + .46*(r.Float32()-.5)
			if r.Float32() < .5 {
				yaw += math.Pi
			}
			if i > 1 {
				yaw += 1.14 * (shapes.Float32() - .5)
			}
			rot := mgl32.HomogRotate3DY(yaw).Mul4(mgl32.HomogRotate3DX(.43 * (r.Float32() - .5))).Mul4(mgl32.HomogRotate3DZ(.31 * (shapes.Float32() - .5)))
			scale := mgl32.Scale3D(k, k*thick*(.85+.28*r.Float32()), k*(1.04+1.17*r.Float32()))
			tint := vec{.88, .91, .82}.Mul(.79 + .32*r.Float32())
			place(piece, vec{x, ground - (.084+.065*shapes.Float32())*k, z}, tint, rot.Mul4(scale).Mul4(piece.unit))
		}
	}
}

// Follow the sand between the high-water mark and the first houses.
// At the corner, slide along the wall without snapping back into the lane.
const (
	beachBack = -16.68
	beachEnd  = 18.2
)

func beachMove(x, z, dx, dz float32) (float32, float32) {
	width := float32(walkHalf)
	if z <= beachBack || mgl32.Abs(x) > walkHalf {
		width = beachEnd
	}
	x = max(-width, min(width, x+dx))
	top := terraceEnd
	if mgl32.Abs(x) > walkHalf {
		top = beachBack
	}
	line := float32(-17.78)
	if a := mgl32.Abs(x); a > 7 {
		line -= 1.42 * ease((a-7)/6)
		top -= .63 * ease((a-10)/5)
	}
	// Leave a shoulder's width behind the high side of the canoe.
	if x < -9 {
		line = max(line, -19.2+.56*ease((x+17)/1.6)*ease((-9-x)/2.4))
	}
	return x, max(line, min(top, z+dz))
}

func (s *harbor) beachFloor(x, z float32) float32 {
	paving := localPavement(x, z)
	if len(s.shelves) == 0 {
		return paving
	}
	sand := s.seabed(x, z)
	return paving + (sand-paving)*ease((mgl32.Abs(x)-5.72)/.65)
}

// Start on the western beach, look out across the sails and turn up
// the street. Leave the player at the market, facing the chapel.
func orlaPose(t float32) viewpoint {
	x := -17.85 + 17.84*(.48*t+.52*ease(t))
	return viewpoint{x: x, z: -17.73 - .72*ease((-x-10)/6),
		yaw:  1.28 - .56*ease(t/.54) + 2.42*ease((t-.53)/.47),
		tilt: .021 - .102*ease(t/.45) + .227*ease((t-.62)/.38)}
}
