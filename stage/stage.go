// Package stage describes the authored data shared by Studio, Harbor
// captures and the standalone game. No editor or window is needed to load it.
package stage

import (
	"encoding/json/v2"
	"fmt"
	"math"
	"os"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/gameplay"
	"github.com/trogonengine/trogon/graphics/render/lighting/environment"
)

// A Group binds an authored pivot to a generated shop or palm. Only
// non-identity rotations, scales and graphs need to be serialized.
type Group struct {
	Index    int
	Rotation mgl32.Quat
	Scale    mgl32.Vec3
	Nodes    []gameplay.Node
}

type Stage struct {
	PuddleReflections                      float32
	ShoreRadius                            int
	VRAMMiB                                int
	Ripples, AutoProxies                   bool
	Groups                                 []Group
	Adaptive                               bool
	Weather                                environment.Weather
	Hour                                   float64
	DaySeconds                             int
	Cycle, Cinematic, GI, ReflectBuildings bool
	WaveHeight, Lamps, Vegetation          float32
	ReflectionSize                         int
	Quality                                string
	Camera                                 environment.Track
	Shops                                  [10]mgl32.Vec3
	Palms                                  [10]mgl32.Vec3
	Mooring                                mgl32.Vec3
	Sculpt                                 []Brush
}

// Brush adds a smooth height delta to terrain before erosion. Y is the signed
// change in metres. X and Z are the world-space centre.
type Brush struct {
	Center mgl32.Vec3
	Radius float32
}

func (b Brush) Height(x, z float32) float32 {
	dx, dz := x-b.Center[0], z-b.Center[2]
	u := max(0, 1-(dx*dx+dz*dz)/(b.Radius*b.Radius))
	return b.Center[1] * u * u * (3 - 2*u)
}

const DefaultPuddlePercent = 88

func Default() Stage {
	s := Stage{PuddleReflections: DefaultPuddlePercent / 100.0, ShoreRadius: 3, Weather: environment.Weather{Sky: "cycle", WindSpeed: 7.17, WindAngle: 1.28, FogScale: 1, Exposure: 1}, Hour: 17.25, DaySeconds: 36, WaveHeight: .151, Lamps: 1, Vegetation: .69, ReflectionSize: 1024, Quality: "high", Mooring: mgl32.Vec3{1.68, 0, -33}}
	for side, sign := range []float32{-1, 1} {
		for i, z := range []float32{6.1, .16, -5.22, -10.47, -15.94} {
			x := sign * (2.35 + []float32{3.61, 3.46, 3.85, 3.53, 3.66}[(i+3*side)%5])
			s.Shops[side*5+i] = mgl32.Vec3{x, 0, float32(7 - 5*i)}
			s.Palms[side*5+i] = mgl32.Vec3{sign * 3.39, .103, z}
		}
	}
	for i, pos := range []mgl32.Vec3{{0, 1.54, 10.95}, {-.56, 1.73, 3.88}, {1, 1.62, -4.33}, {0, 2.5, -17.4}} {
		yaw := []float32{0, .67, -.36, 0}[i]
		s.Camera = append(s.Camera, environment.Shot{Seconds: float32(i * 6), Eye: pos, Rotation: mgl32.QuatRotate(-yaw, mgl32.Vec3{0, 1, 0})})
	}
	s.Sculpt = []Brush{{mgl32.Vec3{-29, 0, -60}, 9}, {mgl32.Vec3{35, 0, -69}, 10}}
	return s
}

func (s Stage) Validate() error {
	if !(s.PuddleReflections >= 0 && s.PuddleReflections <= 1) {
		return fmt.Errorf("invalid puddle reflection strength")
	}
	if s.ShoreRadius < 1 || s.ShoreRadius > 6 {
		return fmt.Errorf("invalid shore radius")
	}
	if s.VRAMMiB < 0 || s.VRAMMiB > 65536 {
		return fmt.Errorf("invalid video memory budget")
	}
	if err := s.Weather.Validate(); err != nil {
		return err
	}
	if err := s.Camera.Validate(); err != nil {
		return err
	}
	switch s.Quality {
	case "low", "high", "reference":
	default:
		return fmt.Errorf("invalid quality %q", s.Quality)
	}
	if !(s.Hour >= 0 && s.Hour < 24 && s.DaySeconds >= 1 && s.DaySeconds <= 86400 && s.WaveHeight > 0 && s.WaveHeight <= 1 && s.Lamps >= 0 && s.Lamps <= 5 && s.Vegetation >= 0 && s.Vegetation <= 1 && s.ReflectionSize >= 64 && s.ReflectionSize <= 4096) {
		return fmt.Errorf("invalid stage lighting, clock, ocean or density")
	}
	var used [20]bool
	for _, g := range s.Groups {
		if g.Index < 0 || g.Index >= len(used) || used[g.Index] || !(mgl32.Abs(g.Rotation.Len()-1) < .0001) {
			return fmt.Errorf("invalid or repeated group %d", g.Index)
		}
		used[g.Index] = true
		for _, v := range g.Scale {
			if !(v > 0 && v <= 100) {
				return fmt.Errorf("invalid group scale")
			}
		}
		if err := gameplay.Validate(g.Nodes); err != nil {
			return err
		}
	}
	if len(s.Sculpt) > 128 {
		return fmt.Errorf("too many terrain brushes")
	}
	for i, b := range s.Sculpt {
		if !(b.Center.LenSqr() < 1e6 && b.Radius >= .25 && b.Radius <= 100 && mgl32.Abs(b.Center[1]) <= 25) {
			return fmt.Errorf("invalid brush %d", i+1)
		}
	}
	for i, p := range s.Palms {
		if !(p.LenSqr() <= 1e4 && mgl32.Abs(p[0]) <= 12 && p[1] >= -3 && p[1] <= 10) {
			return fmt.Errorf("invalid palm %d", i+1)
		}
	}
	for i, p := range s.Shops {
		if !(p.LenSqr() <= 1e4 && p[1] >= -5 && p[1] <= 20) {
			return fmt.Errorf("invalid shop %d", i+1)
		}
	}
	if !(math.Abs(float64(s.Mooring[0])) <= 50 && s.Mooring[2] >= -50 && s.Mooring[2] <= -23) {
		return fmt.Errorf("mooring must be in the bay")
	}
	return nil
}

func Read(path string) (*Stage, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s Stage
	if err = json.Unmarshal(data, &s, json.RejectUnknownMembers(true)); err != nil {
		return nil, err
	}
	if err = s.Validate(); err != nil {
		return nil, err
	}
	return &s, nil
}
