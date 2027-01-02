package game

import (
	"fmt"
	"slices"
	"time"

	"github.com/trogonengine/trogon/foundation/core"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/contracts/platform"
	"github.com/trogonengine/trogon/graphics/render/lighting/dynamicgi/windfield"
	"github.com/trogonengine/trogon/graphics/render/lighting/environment"
)

const (
	defaultDay = 36 * time.Second
	evening    = 17.25
)

type dayClock struct {
	active, paused bool
	hour           float64
	period         time.Duration
}

func (c *dayClock) advance(dt float64) {
	if c.active && !c.paused {
		c.hour = environment.WrapHour(c.hour + dt*24/c.period.Seconds())
	}
}

func (c *dayClock) input(in *core.InputSnapshot) {
	if c.period == 0 {
		c.period = defaultDay
	}
	pressed := func(key uint16) bool { return in.Pressed(core.DeviceKeyboard, key) }
	switch {
	case pressed(platform.KeyR):
		c.active, c.paused = false, false
	case pressed(platform.KeyT):
		c.active = !c.active
		c.paused = false
		if c.active {
			c.hour = evening
		}
	case pressed(platform.KeyComma) || pressed(platform.KeyPeriod):
		if !c.active {
			c.hour = evening
		}
		c.active, c.paused = true, true
		step := 1.0
		if pressed(platform.KeyComma) {
			step = -1
		}
		c.hour = environment.WrapHour(c.hour + step)
	case c.active && pressed(platform.KeyP):
		c.paused = !c.paused
	default:
		c.advance(1.0 / 60)
	}
}

func (c dayClock) title() string {
	if !c.active {
		return "Harbor   /   WASD walk   ← → turn   ↑ ↓ look   /   T timelapse   /   V view   /   C quay   /   K skiff   /   Y bird   /   U market   /   Z pottery   /   1 gelato   /   2 trees   /   3 chapel   /   4 pots   /   5 plaza   /   6 houses   /   7 bakery walk   /   8 clock   /   9 gallery walk   /   0 island   /   L rays   /   H terrace walk   /   J bakery walk   /   Café → Fruit → Flowers   /   R restart"
	}
	state := "pause"
	if c.paused {
		state = "resume"
	}
	m := int(c.hour*60) % 1440
	return fmt.Sprintf("Harbor   /   %02d:%02d   /   P %s   /   , . change hour   /   T sunset   /   V view   /   C quay   /   K skiff   /   Y bird   /   U market   /   Z pottery   /   1 gelato   /   2 trees   /   3 chapel   /   4 pots   /   5 plaza   /   8 clock   /   9 gallery walk   /   0 island   /   L rays   /   H terrace walk   /   J bakery walk   /   Space weather", m/60, m%60, state)
}

func blend(a, b vec, t float32) vec { return a.Add(b.Sub(a).Mul(t)) }

// Use the shadowed part of the coastal mist near the player. Let the
// daylight model supply the colour and keep the distant headlands clear.
func (s *harbor) sunShafts(p *gfx.FramePacket) {
	fog := &p.Environment.Fog
	if s.noGodRays || !p.Sun.Shadows || fog.Density <= 0 ||
		(s.clock.active && (s.clock.hour <= 6 || s.clock.hour >= 18)) {
		return
	}
	elevation := -p.Sun.Direction[1]
	gain := ease(elevation/.11) * (1 - .69*ease((elevation-.25)/.56))
	if s.stage != nil {
		switch s.stage.Weather.Sky {
		case "rain", "overcast":
			gain *= .16
		case "clear":
			gain *= .86
		}
	}
	if gain <= 0 {
		return
	}
	// Increasing the authored mist should not blow out the sunlit air.
	gain *= min(1, .006/fog.Density)
	fog.SunShafts = vec{1.55, 1.41, 1.26}.Mul(gain)
	fog.SunShaftDistance = 24
	if s.reference {
		fog.Steps = 48
	} else if s.stage == nil || s.stage.Quality != "low" {
		fog.Steps = 36
	}
}

// Use the instance's red channel as the dimmer. Restore the glass
// colour separately so a switched-off bulb still catches daylight.
func dimmer(glow vec, red float32) *gfx.SurfaceGraph {
	g := &gfx.SurfaceGraph{Nodes: []gfx.PixelNode{{Op: "vertex_r"}, {Op: "parameter", Value: red}}, Outputs: map[string]int{"red": 2}}
	for i, k := range []string{"glow.red", "glow.green", "glow.blue"} {
		g.Nodes = append(g.Nodes, gfx.PixelNode{Op: "parameter", Value: glow[i]}, gfx.PixelNode{Op: "multiply", Inputs: []int{1, len(g.Nodes) + 1}})
		g.Outputs[k] = len(g.Nodes)
	}
	return g
}

func (s *harbor) streetFixture(mat gfx.MaterialID) bool {
	return mat != 0 && (mat == s.lamp || mat == s.jade || mat == s.opal || mat == s.frost || mat == s.sanctuary.glass || mat == s.kegLamp.material)
}

func (s *harbor) switchLights(p *gfx.FramePacket, first, lights int, d environment.Daylight) {
	for i := range p.Instances[first:] {
		obj := &p.Instances[first+i]
		if s.streetFixture(obj.Material) {
			level := d.Lamps
			if obj.Material == s.lamp && slices.Contains(s.coveredBulbs, i) {
				level = .38 + .62*d.Lamps // sheltered pendants
			}
			obj.Color[0] *= level
		}
	}
	for i := range p.Lights[lights:] {
		l := &p.Lights[lights+i]
		gain := d.Lamps
		if l.Type == gfx.LightRect || l.Type == gfx.LightSpot && slices.Contains(s.coveredLights, i) {
			gain = .38 + .62*d.Lamps
		}
		if i+1 == s.sanctuary.archLight {
			gain = d.Sun
		}
		// Hold back the display strip as the street lamps come on.
		// The narrow case has pale glaze and also receives the outer light.
		if i+1 == s.ceramics.lamp {
			gain = .38 - .103*d.Lamps
		}
		l.Intensity *= gain
	}
}

// Keep the scene's authoring indices intact. Dark lamps would otherwise
// participate in every indirect ray hit, even in full daylight. In a
// complete lull the vertex shader also ignores the wind clock. Keep the
// simulation clock for waves, the voyage and cloth independent of it.
func finishLighting(p *gfx.FramePacket, first int) {
	active := p.Lights[:first]
	for _, light := range p.Lights[first:] {
		if light.Intensity != 0 {
			active = append(active, light)
		}
	}
	p.Lights = active
	if !windfield.Active(p.Environment.Wind) {
		p.Environment.Wind.Seconds = 0
	}
}
