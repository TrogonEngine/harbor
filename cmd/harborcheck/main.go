// Command harborcheck runs a built Harbor player, so results cover the
// exported project, active driver and backend as well as the renderer.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type metrics struct {
	Adapter                                           string
	Width, Height, Frames                             int
	GPUStart, GPUFinal, GPUPeak, HeapStart, HeapFinal uint64
	ShadowPagesPeak, ShadowOverflowPeak               int
	DroppedMips, OverBudget                           uint64
	P50MS, P95MS, P99MS, MaxMS                        float64
}
type result struct {
	View                                 string
	Metrics                              metrics
	Contrast, MeanError, ChangedFraction float64
}
type shot struct {
	name string
	hour string
}

var shots = []shot{{"lane", "17.25"}, {"cafe", "0"}, {"bay", "9"}}

func compare(actual, ref image.Image) (contrast, mae, changed float64, err error) {
	bounds := actual.Bounds()
	if bounds.Empty() || ref != nil && ref.Bounds() != bounds {
		return 0, 0, 0, errors.New("image dimensions differ or empty")
	}
	var sum, squares float64
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := color.NRGBAModel.Convert(actual.At(x, y)).(color.NRGBA)
			lum := .299*float64(c.R) + .587*float64(c.G) + .114*float64(c.B)
			sum += lum
			squares += lum * lum
			if ref != nil {
				b := color.NRGBAModel.Convert(ref.At(x, y)).(color.NRGBA)
				d := (math.Abs(float64(c.R)-float64(b.R)) + math.Abs(float64(c.G)-float64(b.G)) + math.Abs(float64(c.B)-float64(b.B))) / 3
				mae += d
				if d > 16 {
					changed++
				}
			}
		}
	}
	n := float64(bounds.Dx() * bounds.Dy())
	return math.Sqrt(max(0, squares/n-sum*sum/(n*n))), mae / n, changed / n, nil
}

func read(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

func check(player, out, reference string, s shot, width, frames int, seconds time.Duration) (r result, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), seconds)
	defer cancel()
	r.View = s.name
	path := filepath.Join(out, s.name)
	cmd := exec.CommandContext(ctx, player, "-view", s.name, "-hour", s.hour, "-dry", "-calm", "-width", fmt.Sprint(width), "-frames", fmt.Sprint(frames), "-out", path+".png", "-metrics", path+".json")
	cmd.Dir = out
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err = cmd.Run(); err != nil {
		return r, errors.Join(err, ctx.Err())
	}
	b, err := os.ReadFile(path + ".json")
	if err != nil {
		return r, err
	}
	if err = json.Unmarshal(b, &r.Metrics); err != nil {
		return r, err
	}
	if r.Metrics.Adapter == "" || r.Metrics.Frames != frames || r.Metrics.Width != width || r.Metrics.Height != width*9/16 {
		return r, errors.New("invalid capture metrics")
	}
	img, err := read(path + ".png")
	if err != nil {
		return r, err
	}
	if img.Bounds().Size() != image.Pt(width, width*9/16) {
		return r, errors.New("unexpected PNG dimensions")
	}
	var ref image.Image
	if reference != "" {
		ref, err = read(filepath.Join(reference, s.name+".png"))
		if err != nil {
			return r, err
		}
	}
	r.Contrast, r.MeanError, r.ChangedFraction, err = compare(img, ref)
	return r, err
}

func run() error {
	player := flag.String("player", "", "path to an unpacked Harbor executable")
	out := flag.String("out", "", "new capture directory")
	baseline := flag.String("baseline", "", "reference capture directory using the same frames and width")
	width := flag.Int("width", 960, "capture width")
	frames := flag.Int("frames", 24, "frames per shot, increase for long runs")
	timeout := flag.Duration("timeout", 15*time.Minute, "timeout per shot")
	p99 := flag.Float64("p99-ms", 0, "maximum p99 (0 disables)")
	vram := flag.Uint64("vram-mib", 0, "peak recorded GPU memory limit (0 disables)")
	flag.Parse()
	if *out == "" || *player == "" || *frames < 2 || *width < 128 || *width > 7680 || *timeout <= 0 {
		return errors.New("specify -player, a new -out directory, at least 2 frames and a valid width")
	}
	exe, err := filepath.Abs(*player)
	if err != nil {
		return err
	}
	dir, err := filepath.Abs(*out)
	if err != nil {
		return err
	}
	if err = os.Mkdir(dir, 0755); err != nil {
		return err
	}
	var report []result
	var failures error
	for _, s := range shots {
		r, err := check(exe, dir, *baseline, s, *width, *frames, *timeout)
		if err != nil {
			return fmt.Errorf("%s: %w", s.name, err)
		}
		report = append(report, r)
		m := r.Metrics
		if r.Contrast < 6 || r.MeanError > 3 || r.ChangedFraction > .04 || m.OverBudget != 0 || *p99 > 0 && m.P99MS > *p99 || *vram > 0 && m.GPUPeak > *vram<<20 {
			failures = errors.Join(failures, fmt.Errorf("%s failed image or performance limits, see report.json", s.name))
		}
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	return errors.Join(failures, os.WriteFile(filepath.Join(dir, "report.json"), data, 0644))
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
