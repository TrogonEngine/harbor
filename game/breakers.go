package game

import (
	_ "embed"
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
)

//go:embed spray.wgsl
var sprayShader string

const sprayName = "harbor.reef_spray"

var sprayLook = gfx.ParticleLook{Shader: gfx.ParticleShaderOf(sprayName), Light: .67, Scatter: .82, Round: .12}

// A solid blocks all four of its faces. The solver stores just the two
// positive faces per cell, so an edge is shared with its neighbour.
func (s *harbor) breakwaters(origin mgl32.Vec2, step float32, n int, cells []render.WaterCell) {
	a := &s.reefBed
	if a.cols == 0 {
		return
	}
	for j := 1; j < a.rows-1; j++ {
		for i := 1; i < a.cols-1; i++ {
			k := j*a.cols + i
			if a.heights[k] <= 0 {
				continue
			}
			x, z := a.x+float32(i)*a.step, a.z+float32(j)*a.step
			top := s.seabed(x, z) + a.heights[k]
			if top < seaLevel+.012 {
				continue
			}
			ix, iz := int((x-origin[0])/step+.5), int((z-origin[1])/step+.5)
			if ix < 1 || iz < 1 || ix >= n-1 || iz >= n-1 {
				continue
			}
			p := iz*n + ix
			cells[p].Depth = 0
			cells[p].Bed = max(cells[p].Bed, top)
			cells[p].Blocked = [2]bool{true, true}
			cells[p-1].Blocked[0] = true
			cells[p-n].Blocked[1] = true
		}
	}
}

type breakerLip struct {
	at, normal             vec
	last, triggered, delay float32
	armed, valid           bool
}
type waterSheet struct {
	foot, velocity                         vec
	start, duration, width, strength, seed float32
}
type reefSurf struct {
	lips []breakerLip
	jets []waterSheet
	time float32
}

const probeOffset = .51
const maxSheets = 128

// Sample exposed rims in the original 12.5 cm rock raster. Sample each
// incoming crest just outside the blocked cell, on the seaward side.
func (s *harbor) locateBreakers() {
	a := &s.reefBed
	s.surf = reefSurf{}
	top := func(i, j int) float32 {
		return s.seabed(a.x+float32(i)*a.step, a.z+float32(j)*a.step) + a.heights[j*a.cols+i]
	}
	for j := 3; j < a.rows-3; j++ {
		for i := 3; i < a.cols-3; i++ {
			if a.heights[j*a.cols+i] <= 0 || top(i, j) < seaLevel+.024 {
				continue
			}
			if top(i, j-1) > seaLevel || top(i, j-2) > seaLevel-.042 || top(i, j-3) > seaLevel-.034 {
				continue
			}
			x, z := a.x+float32(i)*a.step, a.z+float32(j)*a.step
			at := vec{x, seaLevel, z - a.step*.71}
			adjacent := false
			for k := len(s.surf.lips) - 1; k >= 0; k-- {
				delta := at.Sub(s.surf.lips[k].at)
				if delta[2] > .235 {
					break
				}
				if delta.LenSqr() < .235*.235 {
					adjacent = true
					break
				}
			}
			if adjacent {
				continue
			}
			nx := max(float32(-.8), min(float32(.8), (top(i-1, j)-top(i+1, j))*2.5))
			normal := vec{nx, 0, -1}.Normalize()
			probe := at.Add(normal.Mul(probeOffset))
			// Delay impact by the remaining travel time at the local
			// shallow-water wave speed. The sensor is upstream.
			depth := max(.18, seaLevel-s.waveBed(probe[0], probe[2]))
			delay := probeOffset / float32(math.Sqrt(float64(9.81*depth)))
			s.surf.lips = append(s.surf.lips, breakerLip{at: at, normal: normal, armed: true, delay: delay})
		}
	}
}

// Only a rising wave can lift a sheet. Each rim re-arms in the trough.
// Use the game clock so a paused scene also freezes the spray.
func (surf *reefSurf) advance(now float32, eye vec, height func(float32, float32) (float32, bool)) {
	dt := now - surf.time
	surf.time = now
	if dt == 0 {
		return
	}
	if dt < 0 || dt > .25 {
		surf.jets = surf.jets[:0]
	}
	alive := surf.jets[:0]
	for _, d := range surf.jets {
		t := now - d.start
		if t < d.duration {
			alive = append(alive, d)
		}
	}
	surf.jets = alive
	for i := range surf.lips {
		lip := &surf.lips[i]
		if lip.at.Sub(eye).LenSqr() > 18*18 {
			lip.valid = false
			continue
		}
		sample := lip.at.Add(lip.normal.Mul(probeOffset))
		level, ok := height(sample[0], sample[2])
		if !ok {
			lip.valid = false
			continue
		}
		lift := level - seaLevel
		prev, valid := lip.last, lip.valid
		lip.last, lip.valid = lift, true
		if !valid || dt < 0 || dt > .25 {
			lip.armed = true
			continue
		}
		if lift < .001 {
			lip.armed = true
		}
		if !lip.armed || lift < .025 || lift-prev < .055*dt || now-lip.triggered < .41 {
			continue
		}
		lip.armed, lip.triggered = false, now
		velocity := (lift - prev) / dt
		strength := ease((velocity + .63*lift - .05) / .39)
		if strength <= 0 {
			continue
		}
		rng := rand.New(rand.NewPCG(uint64(i+1), uint64(now*13)+7))
		across := vec{-lip.normal[2], 0, lip.normal[0]}
		// Split the sheet into oblique lobes. The base stays in
		// contact with the wave instead of detaching into white beads.
		count := min(maxSheets-len(surf.jets), 2+int(4*strength))
		for range count {
			jump := float32(math.Sqrt(2 * 9.81 * float64(.034+.32*strength)))
			velocity := lip.normal.Mul(.09 + .56*rng.Float32()).Add(across.Mul(1.34 * (rng.Float32() - .5)))
			velocity[1] = jump * (.65 + .38*rng.Float32())
			foot := lip.at.Add(across.Mul(.248 * (rng.Float32() - .5))).Add(lip.normal.Mul(.065 * rng.Float32()))
			foot[1] += min(.07, lift*.65)
			surf.jets = append(surf.jets, waterSheet{
				foot: foot, velocity: velocity, start: now + lip.delay + .102*rng.Float32(), duration: 2 * velocity[1] / 9.81,
				width: .066 + .104*rng.Float32(), strength: strength, seed: rng.Float32(),
			})
		}
	}
}

func (s *harbor) spray(p *gfx.FramePacket, eye vec) {
	if len(s.surf.lips) == 0 {
		return
	}
	s.surf.advance(s.seconds, eye, s.ocean.HeightAt)
	if len(s.surf.jets) == 0 {
		return
	}
	first := len(p.Billboards)
	for _, jet := range s.surf.jets {
		t := s.seconds - jet.start
		if t <= 0 || t >= jet.duration {
			continue
		}
		age := t / jet.duration
		// Ballistic rise and fall of the leading edge. The base lifts
		// a little as the crest runs up the face, then drains.
		axis := jet.velocity.Mul(t)
		axis[1] -= 4.905 * t * t
		span := axis.Len()
		if span < .014 {
			continue
		}
		pos := jet.foot.Add(axis.Mul(.49))
		pos[1] += .045 * jet.strength * (1 - ease(age))
		alpha := (.32 + .57*jet.strength) * ease(age/.16) * (1 - ease((age-.32)/.65))
		if alpha < .008 {
			continue
		}
		p.Billboards = append(p.Billboards, gfx.Billboard{
			Position: pos, Center: pos, Up: axis.Mul(1 / span), HalfSize: mgl32.Vec2{jet.width * (.74 + age), span * .68},
			Color: mgl32.Vec4{.82, .98, 1.02, alpha}, Look: uint32(len(p.Looks) + 1), Layer: 1,
			Age: age, Seconds: t, Seed: jet.seed,
		})
	}
	if len(p.Billboards) > first {
		p.Looks = append(p.Looks, sprayLook)
	}
}
