package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/core/contracts/gfx"
	"github.com/trogonengine/physics/marine"
	"github.com/trogonengine/render"
	"github.com/trogonengine/render/dynamicgi/windfield"
)

func (s *harbor) startWind(calm bool) {
	s.calm = calm
	s.quiet = 0
	if calm {
		s.quiet = 1
	}
}

func (s *harbor) windInput(toggle bool) {
	if toggle {
		s.calm = !s.calm
	}
	const increment = float32(1.0 / 42)
	if s.calm {
		s.quiet = min(1, s.quiet+increment)
	} else {
		s.quiet = max(0, s.quiet-increment)
	}
}

func (s *harbor) windLoss() float32 {
	if s.stage != nil && s.stage.Weather.WindSpeed == 0 {
		return 1
	}
	phase := float64(s.seconds) * 2 * math.Pi / 9
	lull := ease((float32(math.Sin(phase+.28*math.Sin(phase*1.25))) - .67) / .31)
	quiet := ease(s.quiet)
	return quiet + (1-quiet)*lull*.91
}
func (s *harbor) wind() gfx.Wind {
	w := gfx.Wind{Seconds: s.seconds}
	if s.quiet >= 1 {
		return w
	}
	w.Velocity = mgl32.Vec2{2.1, 6.85}
	w.Gust = .86
	if s.stage != nil {
		w = s.stage.Weather.Wind(s.seconds)
		if w.Velocity.LenSqr() == 0 {
			return w
		}
	}
	// Let the breeze slacken across the water between gusts. A channel
	// opposing the prevailing flow preserves the phase of the wind field
	// even if the player toggles the wind after a long session.
	drop := s.windLoss()
	if drop > 0 {
		w.Tunnels[0] = gfx.WindTunnel{Start: w.Velocity.Mul(-10), End: w.Velocity.Mul(5), Radius: 150, Speed: -drop * w.Velocity.Len()}
	}
	return w
}

// Sample the same gust front as the vertex shader. The broad motion of
// the crown pivots about the trunk tip, while UV-weighted flutter moves
// individual fronds. Neither motion translates the trunk or its roots.
func (s *harbor) swayCrowns(objects []gfx.Instance, w gfx.Wind) {
	if s.crown == 0 {
		return
	}
	field := windfield.Pack(w)
	for i := range objects {
		o := &objects[i]
		if o.Mesh != s.crown {
			continue
		}
		top := o.Transform.Col(3)
		load := windfield.Offset(&field, gfx.WindBend{Sway: 1}, top.Vec3(), 0, 0).Sub(top.Vec3())
		bend := mgl32.HomogRotate3DZ(-.28 * load[0]).Mul4(mgl32.HomogRotate3DX(.28 * load[2]))
		o.Transform = bend.Mul4(o.Transform)
		o.Transform.SetCol(3, top)
	}
}

type mooring struct {
	first, end int
	x, z       float32
}

type boatPose struct {
	velocity mgl32.Vec2
	mooring
	center, along, across vec
	yaw, pressure         float32
}

type fleet [2]boatPose

// The near boat swings at anchor. Farther out a boat crosses the
// channel and comes about at each end of its circuit. Sample wind
// at the moving mast, then use the same pose for wash and buoyancy.
func (s *harbor) fleet(w gfx.Wind) (f fleet) {
	for i, b := range s.boats {
		t := float64(w.Seconds)
		var x, z, yaw float32
		var velocity mgl32.Vec2
		if i == 0 {
			phase := t * (2 * math.Pi / 12)
			swing := float32(math.Sin(phase))
			yaw = .26*float32(math.Sin(phase-.83)) + .059*float32(math.Sin(phase*2))
			x = b.x + 1.08*swing + .12*float32(math.Sin(phase*7/3))
			z = b.z + .24*swing*swing + .17*float32(math.Sin(phase*5/3))
		} else {
			var tangent mgl32.Vec2
			x, z, tangent = s.voyage.advance(w)
			velocity = tangent.Normalize().Mul(s.voyage.drive.Speed)
			yaw = float32(math.Atan2(-float64(tangent[1]), float64(tangent[0])))
		}
		sn, cs := math.Sincos(float64(yaw))
		across := vec{float32(sn), 0, float32(cs)}
		p := vec{x, 2.45, z}
		force := windfield.Position(w, gfx.WindBend{Sway: 1}, p, 0, 0).Sub(p)
		pressure := min(1, max(-1, force.Dot(across)*1.73))
		f[i] = boatPose{velocity, b, vec{x, seaLevel, z}, vec{float32(cs), 0, -float32(sn)}, across, yaw, pressure}
	}
	return f
}

// The pilot follows the safe channel by arc length. Only the rig
// and hull resistance determine speed, including through the turns.
type passage struct {
	phase   float64
	drive   marine.Drive
	tick    int64
	started bool
	rings   [16]render.Wake
	scratch [17]render.Wake
}

const sailingHz = 120
const wakeInterval = sailingHz / 4

func (v *passage) channel() (x, z float32, tangent mgl32.Vec2) {
	sn, cs := math.Sincos(v.phase)
	return -2 + 10.5*float32(sn), -41 + 4.3*float32(cs), mgl32.Vec2{10.5 * float32(cs), -4.3 * float32(sn)}
}

func (v *passage) advance(w gfx.Wind) (float32, float32, mgl32.Vec2) {
	const hz = sailingHz
	tick := int64(math.Round(float64(w.Seconds) * hz))
	if !v.started || tick < v.tick {
		*v = passage{phase: -2.65, started: true, tick: max(0, tick-hz*60)}
	}
	v.tick = max(v.tick, tick-hz*60)
	rig := marine.Rig{Mass: 650, Area: 14.5, LinearDrag: 47, QuadraticDrag: 60}
	for v.tick < tick {
		v.tick++
		x, z, tangent := v.channel()
		w.Seconds = float32(v.tick) / hz
		mast := vec{x, 2.45, z}
		flow := windfield.Position(w, gfx.WindBend{Sway: 1}, mast, 0, 0).Sub(mast)
		rig.Step(&v.drive, 1.0/hz, tangent, mgl32.Vec2{flow[0], flow[2]}.Mul(10/.43), 1)
		v.phase = math.Mod(v.phase+float64(v.drive.Speed/tangent.Len())/hz, 2*math.Pi)
		if v.tick%wakeInterval == 0 {
			// Leave a pressure pulse where the stern was. Sample on
			// the physics clock even when rendering skips a frame.
			x, z, tangent := v.channel()
			stern := mgl32.Vec2{x, z}.Sub(tangent.Normalize().Mul(1.96))
			slot := (v.tick / wakeInterval) % int64(len(v.rings))
			v.rings[slot] = render.Wake{Position: stern, Amplitude: .014 * v.drive.Speed, Radius: .83}
		}
	}
	return v.channel()
}

func (b boatPose) sternWake() render.Wake {
	stern := b.center.Sub(b.along.Mul(1.67))
	return render.Wake{Position: mgl32.Vec2{stern[0], stern[2]}, Velocity: b.velocity, Amplitude: .029 * b.velocity.Len(), Radius: .69, Age: .42}
}

// Keep the short wedge attached to the stern. Older disturbances expand
// in world space for four seconds, independent of subsequent turns or lulls.
// The caller consumes the slice synchronously during Ocean.Append.
func (v *passage) wakes(stern render.Wake) []render.Wake {
	out := v.scratch[:0]
	if stern.Velocity.Len() > .1 {
		out = append(out, stern)
	}
	n := int64(len(v.rings))
	latest := v.tick / wakeInterval
	for i := range n {
		pulse := v.rings[(latest+n-i)%n]
		if pulse.Amplitude == 0 {
			continue
		}
		pulse.Age = float32(v.tick%wakeInterval+i*wakeInterval) / sailingHz
		pulse.Amplitude *= ease(pulse.Age/.24) * ease((4-pulse.Age)/.5)
		if pulse.Amplitude > 0 {
			out = append(out, pulse)
		}
	}
	return out
}

// The keel's radius at the resting waterline is 86% of its widest
// ring. Convert the ellipse's implicit distance into metres along
// its gradient for an even wash along the bow and sides.
func (f *fleet) waterline(x, z float32) float32 {
	d := float32(3)
	for i := range f {
		b := &f[i]
		const a, c = 2.43 * .86, .77 * .86
		dx, dz := x-b.center[0], z-b.center[2]
		if mgl32.Abs(dx) > a+3 || mgl32.Abs(dz) > a+3 {
			continue
		}
		u, v := (dx*b.along[0]+dz*b.along[2])/a, (dx*b.across[0]+dz*b.across[2])/c
		g := mgl32.Vec2{u / a, v / c}.Len()
		d = min(d, (u*u+v*v-1)/(2*max(.1, g)))
	}
	return d
}

// Fit the hull to the surface at both ends of the keel and across the
// beam, then add a small leeward heel from the load on the sail.
func (b boatPose) float(objects []gfx.Instance, height func(float32, float32) (float32, bool)) mgl32.Mat4 {
	sample := func(axis vec, d float32) (float32, bool) {
		p := b.center.Add(axis.Mul(d))
		return height(p[0], p[2])
	}
	stern, sternOK := sample(b.along, -1.74)
	bow, bowOK := sample(b.along, 1.74)
	port, portOK := sample(b.across, -.57)
	starboard, starboardOK := sample(b.across, .57)
	y, pitch, roll := float32(seaLevel), float32(0), float32(0)
	if sternOK && bowOK && portOK && starboardOK {
		y = (stern + bow + port + starboard) * .25
		pitch, roll = (stern-bow)/3.48, (port-starboard)/1.14
	}
	up := vec{pitch, 1, roll + .079*b.pressure}.Normalize()
	tilt := mgl32.QuatBetweenVectors(vec{0, 1, 0}, up).Mat4()
	pose := mgl32.Translate3D(b.center[0], y, b.center[2]).Mul4(mgl32.HomogRotate3DY(b.yaw)).Mul4(tilt).Mul4(mgl32.Translate3D(-b.x, -seaLevel, -b.z))
	for i := b.first; i < b.end; i++ {
		objects[i].Transform = pose.Mul4(objects[i].Transform)
	}
	return pose
}

func (b boatPose) lightCabin(p *gfx.FramePacket, base int, glass gfx.MaterialID, level float32, pose mgl32.Mat4) {
	for i := base + b.first; i < base+b.end; i++ {
		o := &p.Instances[i]
		if o.Material == glass {
			o.Color[0] = level
		}
	}
	for _, side := range []float32{-1, 1} {
		center := pose.Mul4x1(mgl32.Vec4{b.x - .45, .42, b.z + .78*side, 1}).Vec3()
		p.Lights = append(p.Lights, gfx.Light{Position: center, Color: filament, Intensity: .59, Range: 2.5, Radius: .38})
	}
}

func lighthouse(y float32) vec { return vec{16.8, y, -56.2} }

func (s *harbor) beacon(p *gfx.FramePacket) {
	sn, cs := math.Sincos(float64(s.seconds)*2*math.Pi/8 - .84)
	dir := vec{float32(sn), -.082, float32(cs)}.Normalize()
	p.Lights = append(p.Lights, gfx.Light{Type: gfx.LightSpot, Position: lighthouse(4.15).Add(dir.Mul(.56)), Direction: dir, Color: vec{1, .807, .54}, Inner: .052, Outer: .113, Intensity: 156, Range: 49, Radius: .23, Volumetric: .82})
}

// Feed one pressure pair per eighth-second crossing, including when the
// surface is redrawn at a higher frequency than fixed simulation ticks.
func (s *harbor) waterImpacts(b boatPose) []render.WaterImpact {
	if !s.gpuRipples {
		return nil
	}
	pulse := int64(math.Floor(float64(s.seconds) * 8))
	if pulse <= s.lastPulse {
		return nil
	}
	s.lastPulse = pulse
	strength := min(.026, b.velocity.Len()*.012)
	if strength < .001 {
		return nil
	}
	for i, side := range [2]float32{-1, 1} {
		p := b.center.Sub(b.along.Mul(1.24)).Add(b.across.Mul(side * .69))
		s.waveHits[i] = render.WaterImpact{Position: mgl32.Vec2{p[0], p[2]}, Radius: .62, Height: strength}
	}
	return s.waveHits[:]
}
