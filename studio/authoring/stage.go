// Package authoring connects authored Studio transforms and project pages
// to the same immutable stage consumed by a standalone Harbor player.
package authoring

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"uuid"

	"github.com/go-gl/mathgl/mgl32"
	harborstage "github.com/trogonengine/harbor/stage"
	"github.com/trogonengine/trogon/foundation/core"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/contracts/world"
	"github.com/trogonengine/trogon/foundation/core/gameplay"
	"github.com/trogonengine/trogon/foundation/core/store"
	"github.com/trogonengine/trogon/tools/editor/extension"
	"github.com/trogonengine/trogon/tools/editor/workspace/document"
	"github.com/trogonengine/trogon/tools/editor/workspace/project"
	"github.com/trogonengine/trogon/tools/editor/workspace/project/module"
)

type Plugin struct{ core.BasePlugin }

func (Plugin) ID() string { return "harbor.stage" }
func (Plugin) Build(app *core.App) error {
	for _, p := range Pages() {
		if err := extension.Settings(app).Register(p); err != nil {
			return err
		}
	}
	return nil
}

func choice[T string | int | bool](id, label, unit string, def T, values ...T) module.Field {
	f := module.Field{ID: id, Label: label, Default: def, Unit: unit}
	switch id {
	case "radius", "density", "ripples", "reflection", "buildings", "quality", "adaptive", "proxy", "gi", "puddles":
		f.PerPlatform = true
	}
	for _, v := range values {
		f.Options = append(f.Options, module.Option{Value: v})
	}
	return f
}

func Pages() []module.Page {
	hours := make([]int, 0, 96)
	for i := 0; i < 24*60; i += 15 {
		hours = append(hours, i)
	}
	hour := choice("minute", "Start time", "", 1035, hours...)
	for i, t := range hours {
		hour.Options[i].Label = fmt.Sprintf("%02d:%02d", t/60, t%60)
	}
	return []module.Page{
		{ID: "harbor.sky", Label: "Harbor · Day and weather", ApplyAt: "Play and export", Fields: []module.Field{
			hour,
			choice("cycle", "Run day cycle", "", false, false, true),
			choice("seconds", "Day length", "s", 36, 12, 24, 36, 60, 120, 300, 600, 1800, 3600),
			choice("weather", "Weather", "", "cycle", "cycle", "clear", "overcast", "rain"),
			choice("fog", "Fog density", "%", 100, 0, 25, 50, 75, 100, 125, 150, 200, 300),
			choice("exposure", "Exposure", "%", 100, 50, 65, 80, 90, 100, 110, 120, 140, 160),
			choice("azimuth", "Sun rotation", "°", 0, -180, -135, -90, -45, 0, 45, 90, 135, 180),
			choice("lamps", "Fixture brightness", "%", 100, 0, 25, 50, 75, 100, 125, 150, 200),
		}},
		{ID: "harbor.coast", Label: "Harbor · Coast and wind", ApplyAt: "Play and export", Fields: []module.Field{
			choice("wind", "Wind speed", "cm/s", 717, 0, 150, 300, 500, 717, 900, 1200, 1600),
			choice("angle", "Wind heading", "°", 73, 0, 30, 60, 73, 90, 120, 150, 180, 210, 240, 270, 300, 330),
			choice("waves", "Wave height", "mm", 151, 25, 60, 100, 151, 200, 300, 450),
			choice("radius", "Stream radius", "cells", 3, 1, 2, 3, 4, 5, 6),
			choice("density", "Shore vegetation", "%", 69, 0, 15, 30, 50, 69, 85, 100),
			choice("ripples", "GPU wake ripples (Vulkan)", "", false, false, true),
			choice("reflection", "Planar reflection", "px", 1024, 256, 512, 1024, 1536, 2048),
			choice("buildings", "Reflect street in water", "", false, false, true),
		}},
		{ID: "harbor.shot", Label: "Harbor · Camera and quality", ApplyAt: "Play and export", Fields: []module.Field{
			choice("camera", "Play camera track", "", false, false, true),
			choice("duration", "Time between keys", "s", 6, 1, 2, 3, 4, 6, 8, 10, 15, 20, 30),
			choice("transition", "Middle transition", "", "smooth", "smooth", "cut"),
			choice("quality", "Quality", "", "high", "low", "high", "reference"),
			choice("puddles", "Puddle reflections", "%", harborstage.DefaultPuddlePercent, 0, 25, 50, 75, harborstage.DefaultPuddlePercent, 100),
			choice("adaptive", "Adaptive resolution in standalone player", "", false, false, true),
			choice("proxy", "Automatic bounce geometry", "", false, false, true),
			choice("gi", "Indirect light (Vulkan)", "", false, false, true),
		}},
	}
}

// IDs survive hierarchy reordering and display-name edits.
func slot(n int) uuid.UUID { return uuid.MustParse(fmt.Sprintf("683f778c-8065-49b4-82eb-%012d", n)) }

// Target is a Go OS name. Bind it once so that Play and export both
// resolve the selected platform even when the editor runs on another OS.
type Target string

func (target Target) Snapshot(w *core.World, cfg project.Settings) ([]byte, error) {
	s := harborstage.Default()
	s.VRAMMiB = cfg.Rendering.BudgetMB
	layers := cfg.ModuleLayers(string(target), nil)
	for _, p := range Pages() {
		v, err := p.Resolve(layers...)
		if err != nil {
			return nil, err
		}
		number := func(name string) float32 { return float32(v[name].Value.(int)) }
		switch p.ID {
		case "harbor.sky":
			s.Hour = float64(number("minute")) / 60
			s.Cycle = v["cycle"].Value.(bool)
			s.DaySeconds = v["seconds"].Value.(int)
			s.Weather.Sky = v["weather"].Value.(string)
			s.Weather.FogScale = number("fog") / 100
			s.Weather.Exposure = number("exposure") / 100
			s.Weather.SunAzimuth = number("azimuth") * 0.01745329252
			s.Lamps = number("lamps") / 100
		case "harbor.coast":
			s.Weather.WindSpeed = number("wind") / 100
			s.Weather.WindAngle = number("angle") * 0.01745329252
			s.WaveHeight = number("waves") / 1000
			s.ShoreRadius = v["radius"].Value.(int)
			s.Vegetation = number("density") / 100
			s.Ripples = v["ripples"].Value.(bool)
			s.ReflectionSize = v["reflection"].Value.(int)
			s.ReflectBuildings = v["buildings"].Value.(bool)
		case "harbor.shot":
			s.Cinematic = v["camera"].Value.(bool)
			s.Adaptive = v["adaptive"].Value.(bool)
			s.AutoProxies = v["proxy"].Value.(bool)
			s.GI = v["gi"].Value.(bool)
			s.Quality = v["quality"].Value.(string)
			s.PuddleReflections = number("puddles") / 100
			for i := range s.Camera {
				s.Camera[i].Seconds = float32(i) * number("duration")
			}
			s.Camera[2].Cut = v["transition"].Value == "cut"
		}
	}
	st, ok := world.StoreOf(w)
	if !ok {
		return nil, errors.New("Harbor needs a world store")
	}
	for i := 1; i <= 27; i++ {
		id := slot(i)
		e, ok := st.Lookup(id)
		if !ok || !st.Has(e, world.TransformComponentID) {
			return nil, fmt.Errorf("missing Harbor transform %s", id)
		}
		if st.Has(e, world.ParentComponentID) {
			return nil, fmt.Errorf("Harbor anchor %s must be at scene root", id)
		}
		tr := st.Get(e, world.TransformComponentID).(*world.Transform)
		graph, _ := st.Get(e, gameplay.GraphComponentID).(*gameplay.Graph)
		if i >= 5 && i <= 24 {
			if graph != nil || tr.Rotation != mgl32.QuatIdent() || tr.Scale != (mgl32.Vec3{1, 1, 1}) {
				g := harborstage.Group{Index: i - 5, Rotation: tr.Rotation, Scale: tr.Scale}
				if graph != nil {
					nodes, err := gameplay.Decode(graph.Nodes)
					if err != nil {
						return nil, err
					}
					g.Nodes = nodes
				}
				s.Groups = append(s.Groups, g)
			}
		} else if graph != nil {
			return nil, fmt.Errorf("attach Harbor graphs to a shop or palm, found one on %s", id)
		}
		switch {
		case i <= 4:
			s.Camera[i-1].Eye = tr.Position
			s.Camera[i-1].Rotation = tr.Rotation
		case i <= 14:
			s.Shops[i-5] = tr.Position
		case i <= 24:
			s.Palms[i-15] = tr.Position
		case i == 25:
			s.Mooring = tr.Position
		default:
			b := &s.Sculpt[i-26]
			b.Center = tr.Position
			b.Radius *= tr.Scale[0]
		}
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return json.Marshal(s)
}

type stageLights struct{ core.BasePlugin }

func (stageLights) ID() string                  { return "harbor.lights" }
func (stageLights) Requires() []core.Capability { return []core.Capability{world.Capability} }
func (stageLights) Build(a *core.App) error {
	return world.Register(a, world.Define[gfx.SceneLight](gfx.DefaultSceneLight()))
}

func (target Target) Compile(root, scene, profile string) (out []byte, err error) {
	f, err := project.ReadProfile(root, profile)
	if err != nil {
		return nil, err
	}
	app := core.NewApp(store.NewPlugin(), gameplay.Plugin{}, stageLights{})
	if err = app.Start(); err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, app.Shutdown()) }()
	sc, err := project.Open(app, root, scene, document.Recovery{})
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, sc.Document.Close()) }()
	return target.Snapshot(sc.Document.World(), f.Values)
}
