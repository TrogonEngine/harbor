package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

const (
	flightPeriod = 12
	liftOff      = 1.2
	touchDown    = 10.8
	birdSpan     = .82
)

// Position of the breast in world metres, followed by velocity in m/s.
// The route runs west of the anchored yacht and inside the outer channel.
// Approach the boat from astern and cross the gunwale with feet down.
var flightPath = [...]struct {
	t            float32
	at, velocity vec
}{
	{liftOff, vec{-2.74, .185, skiffZ + .29}, vec{-.36, 2.15, 1.12}},
	{1.93, vec{-4.21, 1.56, skiffZ + .77}, vec{-3.66, 1.42, -.47}},
	{3.36, vec{-11.21, 2.68, skiffZ - 1.93}, vec{-4.51, -.55, -3.86}},
	{4.94, vec{-13.18, 1.18, skiffZ - 9.61}, vec{2.58, -.89, -4.22}},
	{6.43, vec{-6.96, .53, skiffZ - 11.74}, vec{4.37, .40, 2.05}},
	{7.91, vec{-3.84, 1.83, skiffZ - 7.07}, vec{.70, .81, 3.89}},
	{9.58, vec{-2.59, 1.28, skiffZ - 1.37}, vec{.19, -.82, 2.20}},
	{touchDown, vec{-2.74, .185, skiffZ + .29}, vec{-.10, -.54, .14}},
}

// Cubic Hermite segments keep velocity continuous across the waypoints.
// Derive facing and bank from the same curve that the camera tracks.
func birdTrack(t float32) (pos, velocity vec) {
	for i := 1; i < len(flightPath); i++ {
		a, b := flightPath[i-1], flightPath[i]
		if t > b.t && i < len(flightPath)-1 {
			continue
		}
		dt := b.t - a.t
		u := max(0, min(1, (t-a.t)/dt))
		d := b.at.Sub(a.at)
		pos = a.at.Add(d.Mul(ease(u))).Add(a.velocity.Mul(dt * u * (1 - u) * (1 - u))).Sub(b.velocity.Mul(dt * u * u * (1 - u)))
		velocity = d.Mul(6 * u * (1 - u) / dt).Add(a.velocity.Mul((1 - u) * (1 - 3*u))).Add(b.velocity.Mul(u * (3*u - 2)))
		return
	}
	panic("empty flight path")
}

func flightPhase(seconds float32) float32 {
	return float32(math.Mod(float64(seconds), flightPeriod))
}

func airborne(t float32) float32 {
	return ease((t-liftOff)/.52) * ease((touchDown-t)/.69)
}

// The camera travels beside the flight path, without inheriting wingbeats
// or roll. At either end the composition includes the seat and the bag.
func flightCamera(seconds float32) (vec, vec) {
	t := flightPhase(seconds)
	point, _ := birdTrack(t)
	u := airborne(t)
	orbit := .97 * float32(math.Sin(float64(t-liftOff)*math.Pi*2/(touchDown-liftOff)))
	sn, cs := math.Sincos(float64(orbit))
	distance := 1.51 - .29*u
	offset := vec{distance*float32(sn)*u - .08, .34 + .085*u, distance * float32(cs)}
	return point.Add(offset), offset.Mul(-1)
}

// The bird leaves and rejoins the actual wave-driven seat, not a
// fixed copy of it. Once aloft no hull movement reaches its pose.
func flyBird(p *gfx.FramePacket, o *gfx.Instance, seconds float32) {
	t := flightPhase(seconds)
	u := airborne(t)
	pulse := float32(math.Cos(float64(t-liftOff) * 2 * math.Pi * 3.75))
	glide := ease((t-3.35)/.65)*ease((6.05-t)/.54) + ease((t-7.43)/.55)*ease((9.33-t)/.53)
	effort := 1 - .955*glide
	if t > liftOff && t < touchDown {
		center, v := birdTrack(t)
		_, prev := birdTrack(t - .25)
		_, next := birdTrack(t + .25)
		accel := next.Sub(prev).Mul(2)
		yaw := float32(math.Atan2(float64(v[0]), float64(v[2])))
		pitch := 1.31 - float32(math.Atan2(float64(v[1]), float64(max(3, v.Len()))))
		bank := float32(math.Atan(float64((v[0]*accel[2] - v[2]*accel[0]) / (9.81 * max(v.Len(), 1)))))
		bank = max(-.7, min(.7, bank))
		orient := mgl32.HomogRotate3DY(yaw).Mul4(mgl32.HomogRotate3DZ(bank)).Mul4(mgl32.HomogRotate3DX(pitch))
		scale := o.Transform.Col(0).Vec3().Len()
		root := vec{0, .39, .046}
		seat := o.Transform.Mul4x1(root.Vec4(1)).Vec3()
		rest := o.Transform.Mat3().Mul(1 / scale).Mat4()
		rotation := mgl32.QuatSlerp(mgl32.Mat4ToQuat(rest), mgl32.Mat4ToQuat(orient), u).Mat4()
		// Preserve takeoff velocity while fading the wave displacement.
		origin := flightPath[0].at
		center = center.Add(seat.Sub(origin).Mul(1 - u))
		center[1] -= .023 * u * effort * pulse
		o.Transform = mgl32.Translate3D(center[0], center[1], center[2]).Mul4(rotation).Mul4(mgl32.Scale3D(scale, scale, scale)).Mul4(mgl32.Translate3D(-root[0], -root[1], -root[2]))
	}
	var joints []mgl32.Mat4
	o.Palette, joints = p.AddPalette(birdJointCount)
	poseBird(joints, t, u, effort, pulse)
}
