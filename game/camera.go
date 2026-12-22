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
	"lane":   {func(t float32) viewpoint { return viewpoint{z: startZ - (startZ+10)*t} }, 12 * 60},
	"market": {marketPose, 18 * 60},
	"ferns":  {fernPose, 6 * 60},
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
		return fmt.Errorf("-autowalk requires -view lane, market or ferns")
	}
	s.auto = autoWalk{walkRoute: path}
	s.place(path.pose(0))
	return nil
}

var viewpoints = map[string]viewpoint{
	"cafe":    {x: .43 - setback, z: 4.91, yaw: -1.04},
	"counter": {-3.69, 3.12, -.985, -.334},
	"fruit":   {2.362, -.814, 1.044, -.073},
	"florist": {-3.58, -6.55, -1.19, -.225},
	"balcony": {1.016, 1.784, .94, .44},
	"bread":   {4.12, 3.61, 1.16, -.174},
	"bakery":  {x: setback - .32, z: 4.91, yaw: 1.06},
	"palms":   {.4, 9.53, .69, -.16},
	"planter": {2.18, 7.67, .65, -.48},
	"quay":    {z: -11.4},
	"bay":     {x: -.52, z: -17.74, tilt: -.037},
	"rig":     {8.9, -25, -.875, .129},
	"canopy":  {-.84, 10.64, .42, .769},
}

func (s *harbor) selectView(name string) error {
	s.followWake = name == "wake"
	switch name {
	case "ferns":
		s.camera = viewpoint{}
		s.place(fernPose(0))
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
	switch s.camera {
	case viewpoint{}:
		s.camera = viewpoints["quay"]
	case viewpoints["quay"]:
		s.camera = viewpoints["bay"]
	case viewpoints["bay"]:
		s.camera = viewpoints["rig"]
	case viewpoints["rig"]:
		s.camera = viewpoints["canopy"]
	default:
		s.camera = viewpoint{}
	}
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
