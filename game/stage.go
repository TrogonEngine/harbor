package game

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/go-gl/mathgl/mgl32"
	harborstage "github.com/trogonengine/harbor/stage"
	"github.com/trogonengine/trogon/graphics/render"
)

// A packaged copy is independent of the process's working directory.
func loadStage(path string) (*harborstage.Stage, error) {
	if path != "" {
		return harborstage.Read(path)
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	s, err := harborstage.Read(filepath.Join(filepath.Dir(exe), "assets", "harbor.stage.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return s, err
}

func stagedOptions(s *harborstage.Stage) sceneOptions {
	return sceneOptions{enhanced: s.Quality != "low", stage: s, view: "lane", cinematic: s.Cinematic, reference: s.Quality == "reference", clock: dayClock{active: true, paused: !s.Cycle, hour: s.Hour, period: time.Duration(s.DaySeconds) * time.Second}}
}

func (s sceneOptions) graphics(aa string, af int, gi bool) render.Config {
	cfg := graphicsConfig(aa, af, s.reference, gi)
	cfg.TransparentShadows = s.enhanced
	cfg.GPUClusters = s.enhanced && !s.reference
	if gi && s.enhanced && !s.reference {
		// The open bay has a bright upper hemisphere. Retain quadratic
		// terms for the shaded sides of boats, planters and the gull.
		// Sixteen cells along the waterfront-to-chapel axis retain
		// the original quay sampling density over the longer span.
		cfg.DynamicGI.Quality = "high"
		cfg.DynamicGI.Quadratic = true
		cfg.DynamicGI.AdaptiveRays = true
		cfg.DynamicGI.Sweeps = 8
		// Group rigid hull refits while keeping all 16 probe visits per frame.
		// A lighting burst still goes through immediately.
		cfg.DynamicGI.ProxyBatchFrames = 4
	}
	if s.stage != nil {
		cfg.VRAMBudget = uint64(s.stage.VRAMMiB) << 20
	}
	if s.stage != nil && gi && !s.reference {
		cfg.DynamicGI.AutoProxies = s.stage.AutoProxies || len(s.stage.Groups) > 0
	}
	if s.stage != nil && s.stage.Quality == "low" && !s.reference {
		cfg.ProbeSize = 64
		cfg.ShadowSize = 768
		cfg.MaterialAnisotropy = uint16(min(af, 4))
	}
	return cfg
}

func (s *harbor) oceanConfig() render.OceanConfig {
	c := render.OceanConfig{ShoreBreak: true, ShoreSeed: s.seaSeed, Workers: 6, Grid: 136, Radius: 180, Amplitude: .151, WindAngle: 1.28, ReflectionSize: 1024}
	if s.enhanced {
		c.Grid, c.ReflectionSize = 176, 1536
	}
	if a := s.stage; a != nil {
		c.Amplitude = a.WaveHeight
		c.WindAngle = a.Weather.WindAngle
		c.ReflectionSize = uint32(a.ReflectionSize)
		if a.Quality == "low" && !s.reference {
			c.Grid = 84
			c.ReflectionSize = min(c.ReflectionSize, 512)
		}
	}
	return c
}

func (s *harbor) station(i int) vec {
	if s.stage == nil {
		return stations[i]
	}
	k := [3]int{1, 7, 3}[i]
	p := s.stage.Shops[k]
	p[0] += [3]float32{2.31, -2.46, 2.38}[i]
	p[1] += 1
	p[2] += [3]float32{.8, .5, .2}[i]
	return s.groupPoint(k, p)
}

func (s *harbor) palmBase(i int) vec {
	if s.stage != nil {
		return s.groupPoint(10+i, s.stage.Palms[i])
	}
	x := float32(palmX)
	if i < len(palmRows) {
		x = -x
	}
	return vec{x, .103, palmRows[i%len(palmRows)]}
}

func (s *harbor) cameraView(eye, forward vec) (vec, mgl32.Mat4) {
	if s.cinematic && s.stage != nil {
		shot := s.stage.Camera.Sample(s.seconds)
		shot.Eye[1] += streetLift(shot.Eye[0], shot.Eye[2], true)
		return shot.Eye, shot.View()
	}
	return eye, mgl32.LookAtV(eye, eye.Add(forward), vec{0, 1, 0})
}
