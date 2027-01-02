package game

import (
	"fmt"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/contracts/world"
	"github.com/trogonengine/trogon/foundation/core/gameplay"
)

// Generated groups keep stable ranges because population precedes streaming.
// Pivots are in world space. Never accumulate changes in source mesh matrices.
type placement struct {
	first, last, light, endLight int
	pivot                        vec
	local                        world.Transform
	lamp                         gfx.SceneLight
	state                        gameplay.State
	pulse, bound                 bool
	model                        mgl32.Mat4
}

func (s *harbor) beginGroup(i int) {
	s.groups[i] = placement{first: len(s.objects), light: len(s.lights)}
}
func (s *harbor) endGroup(i int) {
	s.groups[i].last, s.groups[i].endLight = len(s.objects), len(s.lights)
}
func (s *harbor) bindGroups() {
	if s.stage == nil {
		return
	}
	for _, q := range s.stage.Groups {
		g := &s.groups[q.Index]
		if q.Index < 10 {
			g.pivot = s.stage.Shops[q.Index]
		} else {
			g.pivot = s.stage.Palms[q.Index-10]
		}
		g.pivot[1] += walkLevel(g.pivot[2], false)
		g.local = world.Transform{Position: g.pivot, Rotation: q.Rotation, Scale: q.Scale}
		g.lamp.Intensity = 1
		g.bound = true
		if len(q.Nodes) > 0 {
			for i := g.first; i < g.last; i++ {
				s.objects[i].MotionID = uint64(i + 1)
			}
		}
		g.update()
	}
}
func (g *placement) update() {
	p, k, a := g.local.Position, g.local.Scale, g.pivot
	g.model = mgl32.Translate3D(p[0], p[1], p[2]).Mul4(g.local.Rotation.Mat4()).Mul4(mgl32.Scale3D(k[0], k[1], k[2])).Mul4(mgl32.Translate3D(-a[0], -a[1], -a[2]))
}
func (s *harbor) groupPoint(i int, p vec) vec {
	if !s.groups[i].bound {
		return p
	}
	return s.groups[i].model.Mul4x1(p.Vec4(1)).Vec3()
}
func (s *harbor) pulseGroup() {
	if s.lit >= 1 && s.lit <= 3 {
		s.groups[[3]int{1, 7, 3}[s.lit-1]].pulse = true
	}
}
func (s *harbor) stepGroups(hit bool) {
	if s.stage == nil || len(s.stage.Groups) == 0 {
		return
	}
	if hit {
		s.pulseGroup()
	}
	s.graphTick++
	for _, q := range s.stage.Groups {
		g := &s.groups[q.Index]
		if len(q.Nodes) == 0 || !g.bound {
			continue
		}
		if err := g.state.Step(q.Nodes, s.graphTick, &g.local, &g.lamp, g.pulse); err != nil {
			s.frameErr = fmt.Errorf("Harbor group %d: %w", q.Index, err)
			return
		}
		g.pulse = false
		g.update()
	}
}
func (s *harbor) drawGroups(instances []gfx.Instance, lights []gfx.Light) {
	if s.stage == nil {
		return
	}
	for _, q := range s.stage.Groups {
		g := &s.groups[q.Index]
		if !g.bound {
			continue
		}
		for i := g.first; i < g.last; i++ {
			o := &instances[i]
			o.Transform = g.model.Mul4(o.Transform)
			if s.streetFixture(o.Material) {
				o.Color[0] *= g.lamp.Intensity
			}
		}
		for i := g.light; i < g.endLight; i++ {
			l := &lights[i]
			l.Position = s.groupPoint(q.Index, l.Position)
			l.Direction = g.local.Rotation.Rotate(l.Direction)
			l.Intensity *= g.lamp.Intensity
		}
	}
}
