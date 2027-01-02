package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// The track grid stays attached to the beach, even when the camera goes
// up the hill. A frame can be skipped, so repeat recent contacts with
// stable serials. The renderer applies each press only once.
type sandTracks struct {
	history []gfx.TrailStamp
	serial  uint64
	reset   uint32
	travel  float32
	left    bool
}

func (t *sandTracks) press(stamp gfx.TrailStamp) {
	t.serial++
	stamp.Serial = t.serial
	if len(t.history) == 128 {
		copy(t.history, t.history[64:])
		t.history = t.history[:64]
	}
	t.history = append(t.history, stamp)
}

func (s *harbor) printFoot(x, z, heading, pressure float32) {
	if mgl32.Abs(x) < 6.48 || mgl32.Abs(x) > 18.55 || z > -16.38 {
		return
	}
	h := s.seabed(x, z)
	if h < seaLevel+.04 || h > .72 {
		return
	}
	at := vec{x, h, z}
	// The damp band holds a crisp edge. Loose upper sand sinks
	// farther beneath the heel and slumps into a wider bank.
	soft := ease((h - seaLevel - .11) / .56)
	s.prints.press(gfx.TrailStamp{
		Shape: gfx.TrailFoot, From: at, To: at, Heading: heading,
		Half: mgl32.Vec2{.066, .148}, Depth: pressure * (.020 + .018*soft),
		Rim: pressure * (.006 + .008*soft), Wall: 1.58 - .79*soft,
	})
}

// Trace the short, curved groove from hauling the boat ashore. The
// keel goes deeper as the hull emerges. The last press is under it.
func (s *harbor) haulMarks() {
	s.prints = sandTracks{reset: s.prints.reset + 1}
	var prev vec
	for j := 0; j <= 12; j++ {
		u := float32(j) / 12
		x := -8.54 - 4.93*u
		z := -21.26 + 1.8*u - .53*u*u
		next := vec{x, s.seabed(x, z), z}
		if j > 0 {
			s.prints.press(gfx.TrailStamp{Shape: gfx.TrailRound, From: prev, To: next,
				Half: mgl32.Vec2{.22 + .22*u, 0}, Depth: .013 + .061*u, Rim: .008 + .026*u, Wall: .72})
		}
		prev = next
	}
	// Staggered steps up the bank beside the bow.
	for j := 0; j < 7; j++ {
		u := float32(j) / 6
		across := float32(j%2)*.19 - .095
		s.printFoot(-9.12-2.63*u+across, -20.84+2.42*u+.28*u*u+across, 2.29+.18*u, .74)
	}
}

// Integrate distance on fixed ticks, never on interpolated camera poses.
// A teleport, a change of view or standing still must leave no line.
func (s *harbor) walkSand(x0, z0 float32) {
	if len(s.shelves) == 0 {
		return
	}
	t := &s.prints
	dx, dz := s.x-x0, s.z-z0
	d := float32(math.Hypot(float64(dx), float64(dz)))
	if d > .42 || mgl32.Abs(s.x) < 6.48 || s.z > beachBack+.025 {
		t.travel = 0
		return
	}
	if d < .00001 {
		return
	}
	t.travel += d
	if t.travel < .594 {
		return
	}
	t.travel -= .594
	dx, dz = dx/d, dz/d
	side := float32(1)
	if t.left {
		side = -1
	}
	t.left = !t.left
	x := s.x - t.travel*dx - .096*side*dz
	z := s.z - t.travel*dz + .096*side*dx
	heading := float32(math.Atan2(float64(-dx), float64(-dz))) - .103*side
	s.printFoot(x, z, heading, 1)
}

func (s *harbor) layTracks(p *gfx.FramePacket) {
	if s.softBeach == 0 {
		return
	}
	p.Trails = gfx.TrailField{Center: vec{0, 0, -19}, Size: 39, Seconds: float64(s.seconds), Reset: s.prints.reset}
	p.TrailStamps = append(p.TrailStamps, s.prints.history...)
}

// Walk away from the palms with the camera looking back over the
// impressions, then pause for a second before returning control.
func footprintPose(t float32) viewpoint {
	u := min(1, t*8/7)
	return viewpoint{x: -17.91 + 8.33*u, z: -18.44 + .27*ease(u), yaw: -1.62, tilt: -1.24 + .36*ease(u)}
}
