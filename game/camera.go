package game

import (
	"fmt"
	"math"
)

// A fixed camera never moves the player through a shop trigger.
type viewpoint struct{ x, z, yaw, tilt float32 }

// Captures and the live player share the same path. Simulation ticks
// move the player. A fractional sample moves only the camera.
type walkRoute struct {
	pose  func(float32) viewpoint
	ticks int
}

var routes = map[string]walkRoute{
	"lane":     {func(t float32) viewpoint { return viewpoint{z: startZ - (startZ+10)*t} }, 12 * 60},
	"market":   {marketPose, 18 * 60},
	"ferns":    {fernPose, 6 * 60},
	"ascent":   {ascentPose, 14 * 60},
	"delivery": {deliveryPose, 10 * 60},
}

// Approach the bakery sign, lower the gaze toward the frame and carry
// on around the front wheel. Six seconds in, pass the bicycle preset
// without stopping or changing the angular velocity at the join.
func deliveryPose(t float32) viewpoint {
	side := viewpoints["bicycle"]
	const start = .51
	approach := ease(t / .6)
	angle := start + (side.yaw-start)*ease(t)/ease(.6)
	sn, cs := math.Sincos(float64(angle))
	radius := bikeX - side.x + 3.54*(1-approach)
	return viewpoint{
		x: bikeX - radius*float32(sn), z: bikeZ + radius*float32(cs), yaw: angle,
		tilt: (.61*(1-approach) + side.tilt*(bikeX-side.x)*approach) / radius,
	}
}

// Approach the square, dip toward the steps, then turn back to the bay.
// Both the walk and a capture use the same continuous pose. Leave height
// to pavementHeight so taking the controls mid-flight never moves the eye.
func ascentPose(t float32) viewpoint {
	advance := ease(t / .72)
	turn := ease((t - .72) / .265)
	left := ease(t/.29) - ease((t-.29)/.34)
	lookDown := ease(t/.33) - ease((t-.37)/.25)
	v := viewpoints["square"]
	end := viewpoints["terrace"]
	v.x = -.83*left + .54*ease((t-.39)/.31)*(1-turn)
	v.z += (end.z - v.z) * advance
	v.yaw = (v.yaw - .154*left - .045*advance) * (1 - turn)
	v.tilt = (v.tilt-.29*lookDown-.157*advance)*(1-turn) + end.tilt*turn
	return v
}

type autoWalk struct {
	walkRoute
	tick int
}

func (a autoWalk) sample(alpha float32) viewpoint {
	return a.pose((float32(a.tick) + alpha) / float32(a.ticks))
}

func (s *harbor) place(v viewpoint) {
	s.x, s.z, s.yaw, s.tilt = v.x, v.z, v.yaw, v.tilt
}

func (s *harbor) startWalk(view string) error {
	path, ok := routes[view]
	if !ok {
		return fmt.Errorf("-autowalk requires -view lane, market, ferns, ascent or delivery")
	}
	s.beginWalk(path)
	return nil
}

func (s *harbor) beginWalk(path walkRoute) {
	s.followWake, s.cinematic = false, false
	s.camera, s.steps = viewpoint{}, 0
	s.auto = autoWalk{walkRoute: path}
	s.place(path.pose(0))
}

var viewpoints = map[string]viewpoint{
	"cafe":       {x: .43 - setback, z: 4.91, yaw: -1.04},
	"counter":    {-3.69, 3.12, -.985, -.334},
	"fruit":      {2.362, -.814, 1.044, -.073},
	"florist":    {-3.58, -6.55, -1.19, -.225},
	"balcony":    {1.016, 1.784, .94, .44},
	"bread":      {4.12, 3.61, 1.16, -.174},
	"bakery":     {x: setback - .32, z: 4.91, yaw: 1.06},
	"shopfront":  {x: 3.42, z: 2.24, yaw: 1.305, tilt: -.093},
	"palms":      {.4, 9.53, .69, -.16},
	"planter":    {2.18, 7.67, .65, -.48},
	"mosaic":     {4.29, 8.23, -.076, -.56},
	"garden":     {4.19, 6.28, .555, -.395},
	"skiff":      {x: -1.06, z: -17.65, yaw: -.369, tilt: -.427},
	"rays":       {x: -1.15, z: 10.8, yaw: .12, tilt: .12},
	"quay":       {z: -11.4},
	"bay":        {x: -.52, z: -17.74, tilt: -.037},
	"rig":        {8.9, -25, -.875, .129},
	"canopy":     {-.84, 10.64, .42, .769},
	"inland":     {z: -1.5, yaw: math.Pi},
	"square":     {z: startZ, yaw: math.Pi, tilt: .244},
	"terrace":    {z: 22.38, tilt: -.046},
	"sign":       {x: 2.4, z: 3.46, yaw: .849, tilt: .436},
	"signback":   {x: 4.16, z: -1.09, yaw: 2.865, tilt: .524},
	"bicycle":    {x: 1.27, z: 3.52, yaw: math.Pi / 2, tilt: -.36},
	"waterfront": {z: -27.6, yaw: math.Pi},
}

func (s *harbor) selectView(name string) error {
	s.followWake = name == "wake"
	switch name {
	case "ferns", "ascent", "delivery":
		s.camera = viewpoint{}
		s.place(routes[name].pose(0))
	case "lane", "market", "timelapse", "wake":
		s.camera = viewpoint{}
	default:
		v, ok := viewpoints[name]
		if !ok {
			return fmt.Errorf("unknown view %q", name)
		}
		s.camera = v
	}
	return nil
}

func (s *harbor) nextView() {
	s.followWake = false
	previous := viewpoint{}
	for _, name := range [...]string{"quay", "bay", "rig", "canopy", "inland", "square", "terrace", "waterfront", "bicycle", "sign"} {
		if s.camera == previous {
			s.camera = viewpoints[name]
			return
		}
		previous = viewpoints[name]
	}
	s.camera = viewpoint{}
}

func (b boatPose) wakeCamera() (eye, forward vec) {
	// Follow the horizontal course without inheriting hull pitch and roll.
	eye = b.center.Sub(b.along.Mul(8.75)).Add(b.across.Mul(7.3)).Add(vec{0, 8.7, 0})
	return eye, b.center.Sub(b.along.Mul(1.15)).Add(vec{0, 1.75, 0}).Sub(eye)
}

func (s *harbor) cameraPose() (eye, forward vec) {
	v := s.camera
	bob := float32(0)
	if v == (viewpoint{}) {
		v = viewpoint{s.x, s.z, s.yaw, s.tilt}
		bob = .03 * float32(math.Sin(float64(s.steps)))
	}
	sn, cs := math.Sincos(float64(v.yaw))
	return vec{v.x, 1.54 + pavementHeight(v.x, v.z) + bob, v.z}, vec{float32(sn), v.tilt, -float32(cs)}
}
