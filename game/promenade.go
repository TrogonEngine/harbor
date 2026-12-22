package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/core/contracts/gfx"
)

// Metres from the street centreline. The outer passage fits between
// the round beds and the furniture immediately outside the shops.
const (
	startZ    = 10.95
	walkHalf  = 4.33
	setback   = 2.35
	curbX     = 2.7
	palmX     = 3.39
	bedRadius = .535
	clearance = bedRadius + .226
)

var palmRows = [...]float32{6.1, .16, -5.22, -10.47, -15.94}

func pavementHeight(x, z float32) float32 {
	return .103 * ease((mgl32.Abs(x)-curbX+.24)/.28) * ease((z+17.57)/.33)
}

// Slide along the curved rim rather than blocking the entire sidewalk.
func (s *harbor) move(dx, dz float32) {
	x := max(-walkHalf, min(walkHalf, s.x+dx))
	z := max(float32(-17.78), min(float32(11.6), s.z+dz))
	if s.stage != nil || mgl32.Abs(x) > palmX-clearance {
		for i := range 2 * len(palmRows) {
			p := s.palmBase(i)
			cx, cz := p[0], p[2]
			v := mgl32.Vec2{x - cx, z - cz}
			if v.LenSqr() >= clearance*clearance {
				continue
			}
			if v.LenSqr() < 1e-8 {
				v = mgl32.Vec2{1, 0}
				if cx > 0 {
					v[0] = -1
				}
			}
			v = v.Normalize().Mul(clearance)
			x, z = cx+v[0], cz+v[1]
		}
	}
	s.x, s.z = x, z
}

// Model the ridges left by shed fronds on a seven-metre trunk. Only
// the local bark and root flare vary around the vertical centreline.
func palmTrunk() *gfx.MeshData {
	profile := []ring{{.21, 0}, {.207, .109}, {.173, .18}, {.155, .31}}
	for y := .4; y < 6.95; y += .208 + .036*math.Sin(11*y) {
		r := float32(.146 - .005*y + .003*math.Cos(2*y))
		h := float32(y)
		profile = append(profile, ring{r, h - .048}, ring{r + .006, h - .017}, ring{r - .003, h}, ring{r, h + .028})
	}
	profile = append(profile, ring{.117, 7})
	return revolved("palm trunk", 24, len(profile), func(i int, angle float64) ring {
		q := profile[i]
		y := float64(q.height)
		q.radius += float32((.002+.018*math.Exp(-6*y))*math.Cos(6*angle+y) + .002*math.Sin(4*angle-y))
		if i > 0 && i < len(profile)-1 {
			q.height += float32(.013*math.Sin(2*angle+y*4) + .005*math.Sin(5*angle-y*2))
		}
		return q
	})
}

// Cut twelve narrow radial joints into the cap. The lower plinth stays
// continuous behind the recessed strip.
func treeSurround() *gfx.MeshData {
	profile := []ring{{.51, -.01}, {.51, .046}, {.529, .055}, {bedRadius, .128}, {.52, .152},
		{.499, .158}, {.458, .158}, {.446, .143}, {.446, .064}, {.43, .058}}
	return revolved("tree surround", 192, len(profile), func(i int, angle float64) ring {
		q := profile[i]
		if i >= 2 {
			cut := float32(max(0, 1-math.Abs(math.Remainder(angle, math.Pi/6))/.034))
			q.height -= .009 * cut
			q.radius += (.49 - q.radius) * .19 * cut
		}
		return q
	})
}

func (s *harbor) streetPalm(sign, z, height, yaw float32) {
	s.streetPalmAt(sign, vec{sign * palmX, .103, z}, height, yaw)
}
func (s *harbor) streetPalmAt(sign float32, base vec, height, yaw float32) {
	id := mgl32.Ident4()
	// A rounded stone lip shields the recessed light. The small upward
	// cone grazes the bark from the street-facing side of the trunk.
	s.add(s.rim, s.wall, vec{.45, .425, .375}, base, white, id)
	s.add(s.bed, s.bark, vec{.31, .246, .17}, base, white, id)
	s.add(s.strip, s.jade, white, base, white, id)
	// Leave an open sector for the lamp on the street side.
	for i := range 5 {
		a := 2.1 + .96*float64(i)
		sn, cs := math.Sincos(a)
		p := base.Add(vec{-.324 * sign * float32(cs), .085, .324 * float32(sn)})
		k := .225 + .041*float32(math.Sin(a*4+float64(yaw)))
		first := len(s.objects)
		rot := mgl32.HomogRotate3DY(yaw + float32(a))
		s.add(s.fern, s.leaf, white, p, white.Mul(k), rot)
		s.add(s.fern, s.leaf, vec{.86, .93, .77}, p, vec{.88, 1.1, .88}.Mul(k), rot.Mul4(mgl32.HomogRotate3DY(3.06)))
		s.registerPlant(first, .58+k, .98)
	}
	source := base.Add(vec{-.239 * sign, .106, .261})
	s.ball(s.brass, iron, source, vec{.083, .022, .083})
	lens := source.Add(vec{0, .021, 0})
	s.ball(s.jade, white, lens, vec{.061, .011, .061})
	green := vec{.145, 1, .277}
	s.lights = append(s.lights,
		gfx.Light{Type: gfx.LightSpot, Position: lens, Color: green, Intensity: 1.73, Range: 5.85, Radius: .052,
			Direction: vec{.16 * sign, 1, -.154}.Normalize(), Inner: .19, Outer: .79, Shadows: true},
		gfx.Light{Position: base.Add(vec{0, .267, 0}), Color: green, Intensity: .094, Range: 1.18, Radius: .38})
	top := base.Add(vec{0, height, 0})
	rot := mgl32.HomogRotate3DY(yaw)
	width := .97 + .055*(height-6.32)
	s.add(s.trunk, s.bark, white, base, vec{width, height / 7, width}, rot)
	s.add(s.crown, s.leaf, vec{.065, .193, .057}, top, vec{2.68, 2.87, 2.68}.Mul(width), rot)
}
