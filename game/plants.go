package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render/scene/surfaces"
)

// A root holds several sprays. Keep one spring per root and
// individual motion histories for the differently oriented meshes.
type streetPlant struct {
	first, end    int
	radius, limit float32
	bend          surfaces.StemBend
}

func (s *harbor) registerPlant(first int, radius, limit float32) {
	s.stems = append(s.stems, streetPlant{first: first, end: len(s.objects), radius: radius, limit: limit})
	for i := first; i < len(s.objects); i++ {
		s.objects[i].MotionID = uint64(i + 1)
	}
}

// Only player motion loads the stems. Switching to a fixed view or
// drawing several times per tick cannot move a plant.
func (s *harbor) stepPlants() {
	feet := []mgl32.Vec2{{s.x, s.z}}
	for i := range s.stems {
		plant := &s.stems[i]
		tr := &s.objects[plant.first].Transform
		plant.bend.Step(1.0/60, mgl32.Vec2{tr[12], tr[14]}, feet, plant.radius)
	}
}

func (s *harbor) bendPlants(objects []gfx.Instance) {
	for _, plant := range s.stems {
		if plant.bend == (surfaces.StemBend{}) {
			continue
		}
		for i := plant.first; i < plant.end; i++ {
			objects[i].Transform = plant.bend.Transform(s.objects[i].Transform, plant.limit)
		}
	}
}

func (s *harbor) resetPlants() {
	for i := range s.stems {
		s.stems[i].bend = surfaces.StemBend{}
	}
}

// Approach the outer rim, brush past the ferns, then step back.
// Keep the first bed in frame and respect the same clearance as walking.
func fernPose(progress float32) viewpoint {
	angle := .96 - 1.82*ease((progress-.21)/.55)
	r := clearance + .61*(1-ease(progress/.33)+ease((progress-.68)/.24))
	sn, cs := math.Sincos(float64(angle))
	return viewpoint{palmX + r*float32(cs), palmRows[0] + r*float32(sn), angle - math.Pi/2, -1.35 / r}
}
