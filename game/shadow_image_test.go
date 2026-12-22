package game

import (
	"fmt"
	"math"
	"os"
	"testing"
)

const shadowWarmup = 24

// Watch for individual bright flashes as well as average flicker. A single
// palm leaflet crossing the light can affect very few pixels of the wall.
type shadowPatch struct {
	frames                 int
	previous               [55 * 63]float64
	grain, contrast, delta float64
	flashes                int
}

func (p *shadowPatch) Write(data []byte) (int, error) {
	if len(data) != 1920*1080*4 {
		return 0, fmt.Errorf("unexpected RGBA frame size %d", len(data))
	}
	p.frames++
	if p.frames <= shadowWarmup {
		return len(data), nil
	}
	at := func(x, y int) float64 {
		i := 4 * (1920*y + x)
		return .299*float64(data[i]) + .587*float64(data[i+1]) + .114*float64(data[i+2])
	}
	var sum, squares, residual float64
	var k int
	for y := 215; y < 278; y++ {
		for x := 1545; x < 1600; x++ {
			v := at(x, y)
			d := v - .25*(at(x+1, y)+at(x-1, y)+at(x, y+1)+at(x, y-1))
			residual += d * d
			sum += v
			squares += v * v
			if p.frames > shadowWarmup+1 {
				change := math.Abs(v - p.previous[k])
				p.delta += change
				if change > 8 {
					p.flashes++
				}
			}
			p.previous[k] = v
			k++
		}
	}
	n := float64(k)
	p.grain += residual / n
	if p.frames == 40 {
		p.contrast = math.Sqrt(squares/n - (sum/n)*(sum/n))
	}
	return len(data), nil
}

func TestVulkanHarborShadowNoise(t *testing.T) {
	if os.Getenv("GOD3_GFX_BACKEND") != "vulkan" {
		t.Skip("requires Vulkan")
	}
	type measurement struct {
		grain, contrast, delta, flashRate float64
	}
	sample := func(mode string, hour float64) measurement {
		t.Helper()
		opt := sceneOptions{view: "cafe", shadowView: mode, calm: true, dry: true, clock: dayClock{active: true, paused: true, hour: hour, period: defaultDay}}
		cfg := graphicsConfig("", 8, false, false)
		if mode == "raw" {
			cfg.Preset = ""
		}
		var patch shadowPatch
		if err := capture(&patch, "-", 1920, 80, opt, false, cfg); err != nil {
			t.Fatal(err)
		}
		if patch.frames != 80 {
			t.Fatalf("captured %d frames", patch.frames)
		}
		observed := patch.frames - shadowWarmup
		changes := float64((observed - 1) * len(patch.previous))
		m := measurement{
			grain: math.Sqrt(patch.grain / float64(observed)), contrast: patch.contrast,
			delta: patch.delta / changes, flashRate: float64(patch.flashes) / changes,
		}
		t.Logf("%02.0fh %s: wall RMS %.3f, contrast %.2f, mean frame delta %.3f, changes over 8: %.4f%%",
			hour, mode, m.grain, m.contrast, m.delta, 100*m.flashRate)
		return m
	}
	raw := sample("raw", 10)
	morning := sample("all", 10)
	if raw.contrast < 25 || morning.contrast < .9*raw.contrast || morning.grain > raw.grain*.75 {
		t.Error("grain or contrast regression")
	}
	// The afternoon sun puts a different set of blockers across the
	// same patch. Both views should retain texture without sparkling.
	afternoon := sample("all", 15)
	for _, m := range []measurement{morning, afternoon} {
		if m.contrast < 15 || m.delta > .55 || m.flashRate > .002 {
			t.Errorf("shadow lost detail or flickered: %+v", m)
		}
	}
}
