package game

import (
	"fmt"
	"math"
	"os"
	"testing"
)

// Probe the high-contrast lettering in the real, fixed 1080p lane view.
// Collect only luminance statistics. No golden image or extra readback.
type lettering struct {
	frames                int
	previous              []float64
	maxDelta, minContrast float64
	maxPixelChange        float64
}

func (l *lettering) Write(data []byte) (int, error) {
	if len(data) != 1920*1080*4 {
		return 0, fmt.Errorf("bad RGBA frame size")
	}
	l.frames++
	if l.frames <= 24 {
		return len(data), nil
	}
	var sum, squares, delta float64
	var k int
	for y := 363; y < 405; y++ {
		for x := 1449; x < 1548; x++ {
			i := (y*1920 + x) * 4
			v := .299*float64(data[i]) + .587*float64(data[i+1]) + .114*float64(data[i+2])
			if k == len(l.previous) {
				l.previous = append(l.previous, v)
			}
			change := math.Abs(l.previous[k] - v)
			delta += change
			l.maxPixelChange = max(l.maxPixelChange, change)
			l.previous[k] = v
			sum += v
			squares += v * v
			k++
		}
	}
	n := float64(k)
	l.maxDelta = max(l.maxDelta, delta/n)
	l.minContrast = min(l.minContrast, math.Sqrt(squares/n-(sum/n)*(sum/n)))
	return len(data), nil
}

func TestVulkanPadariaStability(t *testing.T) {
	if os.Getenv("GOD3_GFX_BACKEND") != "vulkan" {
		t.Skip("requires Vulkan")
	}
	l := lettering{minContrast: 255}
	c := dayClock{active: true, paused: true, hour: 17.25, period: defaultDay}
	if err := capture(&l, "-", 1920, 48, sceneOptions{view: "lane", dry: true, clock: c}, false, graphicsConfig("", 8, false, false)); err != nil {
		t.Fatal(err)
	}
	t.Logf("Padaria: maximum mean frame difference %.3f, maximum pixel change %.2f, minimum contrast %.2f", l.maxDelta, l.maxPixelChange, l.minContrast)
	// A single letter can flash without noticeably changing the mean.
	if l.frames != 48 || l.maxDelta > 1.25 || l.maxPixelChange > 20 || l.minContrast < 25 {
		t.Fatal("unstable or blurred lettering")
	}
}
