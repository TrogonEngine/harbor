// Package game implements the Harbor simulation and renderer.
package game

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"time"

	harborstage "github.com/trogonengine/harbor/stage"
	"github.com/trogonengine/trogon/core"
	"github.com/trogonengine/trogon/core/contracts/gfx"
	"github.com/trogonengine/trogon/core/contracts/platform"
	"github.com/trogonengine/trogon/render"
	"github.com/trogonengine/trogon/render/environment"
	"github.com/trogonengine/trogon/render/wgpu"
	"github.com/trogonengine/trogon/render/window"
)

func (*harbor) ID() string { return "harbor" }
func (*harbor) Requires() []core.Capability {
	return []core.Capability{gfx.CapRenderer, platform.CapWindow}
}
func (s *harbor) Init(app *core.App) error {
	app.MustResource[*gfx.Packets]().AddChangeSource(func(t core.FrameTime) bool { return t.Delta > 0 })
	r := app.MustResource[gfx.Renderer]().(*render.Renderer)
	if err := s.build(r); err != nil {
		return err
	}
	format := app.MustResource[gfx.Device]().(gfx.SurfaceDevice).SurfaceFormat()
	if err := r.PrewarmBuiltins(format); err != nil {
		return err
	}
	if err := r.PrewarmMaterials(); err != nil {
		return err
	}
	// Drivers can compile at the first draw. Exercise the actual scene
	// while loading, before presenting a window or starting the clock.
	// Changing from offscreen to the live target resets temporal history.
	w, h := app.MustResource[platform.Window]().FramebufferSize()
	if w > 0 && h > 0 && r.Caps().Backend == gfx.BackendVulkan {
		var p gfx.FramePacket
		if err := s.frame(&p, uint32(w), uint32(h), gfx.TargetOffscreen); err != nil {
			return err
		}
		return r.PrewarmFrame(&p)
	}
	return nil
}
func (s *harbor) Shutdown(*core.App) error {
	s.coastDetail.close()
	if s.ocean != nil {
		return s.ocean.Close()
	}
	return nil
}
func (s *harbor) Build(app *core.App) error {
	if err := app.AddSystem(core.FixedUpdate, core.System{Name: "harbor.walk", ReadsRes: core.Types(core.T[*core.InputSnapshot]()), Run: func(ctx *core.SystemCtx) {
		in := ctx.MustResource[*core.InputSnapshot]()
		s.walk(in)
		if in.Pressed(core.DeviceKeyboard, platform.KeyEscape) {
			app.RequestQuit()
		}
	}}); err != nil {
		return err
	}
	return app.AddSystem(core.PostUpdate, core.System{Name: "harbor.extract", Before: []string{render.SystemPublish}, WritesRes: core.Types(core.T[platform.Window](), core.T[gfx.Renderer](), core.T[*gfx.Packets]()), Run: func(ctx *core.SystemCtx) {

		pk := ctx.MustResource[*gfx.Packets]()
		win := ctx.MustResource[platform.Window]()
		s.updateTitle(win)
		w, h := win.FramebufferSize()
		if s.duration > 0 && s.present != nil {
			s.observePresent(s.present())
		}
		if pk.Extract(ctx.Time()) && w > 0 && h > 0 {
			// Preview the interval between fixed ticks. A fractional pose
			// must not commit a stern pulse before the next wind input.
			clock, seconds, voyage, camera := s.clock, s.seconds, s.voyage, s.camera
			fraction := ctx.Time().Alpha / 60
			s.seconds += fraction
			s.clock.advance(float64(fraction))
			if s.auto.pose != nil {
				s.camera = s.auto.sample(ctx.Time().Alpha)
			}
			err := s.frame(pk.Back(), uint32(w), uint32(h), gfx.TargetSurface)
			s.clock, s.seconds, s.voyage, s.camera = clock, seconds, voyage, camera
			if err != nil {
				s.frameErr = err
				app.RequestQuit()
				return
			}
			s.frames++
			if s.frames == 1 && s.duration > 0 {
				time.AfterFunc(s.duration, app.RequestQuit)
			}
		}
	}})
}

// During the 36-second day the clock advances 40 minutes per second.
// Throttle desktop title notifications independently of the simulation.
// A paused clock or a return to sunset must be reflected immediately.
func (s *harbor) updateTitle(win platform.Window) {
	if s.clock.active && !s.clock.paused && s.seconds < s.nextTitle {
		return
	}
	s.nextTitle = s.seconds + .2
	title := s.clock.title()
	if s.auto.pose != nil {
		title = "Auto walk   /   WASD take control   /   " + title
	}
	if s.followWake {
		title += "   /   B return"
	} else {
		title += "   /   B follow boat"
	}
	if s.calm {
		title += "   /   G resume wind"
	} else {
		title += "   /   G calm"
	}
	if title != s.title {
		win.SetTitle(title)
		s.title = title
	}
}

func (s *harbor) walk(in *core.InputSnapshot) {
	s.seconds += 1.0 / 60
	s.clock.input(in)
	if in.Pressed(core.DeviceKeyboard, platform.KeyL) {
		s.noGodRays = !s.noGodRays
	}
	if in.Pressed(core.DeviceKeyboard, platform.KeyV) || in.Pressed(core.DeviceKeyboard, platform.KeyB) {
		s.cinematic = false
	}
	s.windInput(in.Pressed(core.DeviceKeyboard, platform.KeyG))
	key := func(k uint16) float32 {
		if in.Down(core.DeviceKeyboard, k) {
			return 1
		}
		return 0
	}
	turn := key(platform.KeyRight) - key(platform.KeyLeft)
	s.yaw += turn * .026
	look := key(platform.KeyUp) - key(platform.KeyDown)
	if look != 0 {
		pitch := math.Atan(float64(s.tilt)) + .026*float64(look)
		s.tilt = float32(math.Tan(max(-1.32, min(1.32, pitch))))
	}
	dx, dz := key(platform.KeyD)-key(platform.KeyA), key(platform.KeyS)-key(platform.KeyW)
	if turn != 0 || look != 0 || dx != 0 || dz != 0 || in.Pressed(core.DeviceKeyboard, platform.KeyR) {
		s.auto = autoWalk{}
		s.camera = viewpoint{}
		s.cinematic = false
		s.followWake = false
	} else if in.Pressed(core.DeviceKeyboard, platform.KeyV) {
		s.auto = autoWalk{}
		s.nextView()
	} else if in.Pressed(core.DeviceKeyboard, platform.KeyB) {
		s.auto = autoWalk{}
		s.followWake = !s.followWake
	} else if in.Pressed(core.DeviceKeyboard, platform.KeyK) {
		s.auto = autoWalk{}
		if s.camera == viewpoints["skiff"] && !s.followWake && !s.cinematic {
			s.camera = viewpoint{}
		} else {
			s.camera = viewpoints["skiff"]
		}
		s.followWake, s.cinematic = false, false
	} else if in.Pressed(core.DeviceKeyboard, platform.KeyH) {
		s.beginWalk(routes["ascent"])
	} else if in.Pressed(core.DeviceKeyboard, platform.KeyJ) {
		s.beginWalk(routes["delivery"])
	}
	if dx != 0 && dz != 0 {
		dx *= math.Sqrt2 / 2
		dz *= math.Sqrt2 / 2
	}
	if s.auto.pose != nil {
		s.auto.tick++
		s.place(s.auto.sample(0))
		if s.auto.tick == s.auto.ticks {
			s.auto = autoWalk{}
		}
	} else {
		sn, cs := math.Sincos(float64(s.yaw))
		s.move(.054*(dx*float32(cs)-dz*float32(sn)), .054*(dx*float32(sn)+dz*float32(cs)))
		if dx != 0 || dz != 0 {
			s.steps += .135
		}
	}
	if in.Pressed(core.DeviceKeyboard, platform.KeySpace) {
		s.dry = !s.dry
	}
	if in.Pressed(core.DeviceKeyboard, platform.KeyR) {
		s.z = startZ
		s.x = 0
		s.lit = 0
		s.steps = 0
		s.yaw = 0
		s.tilt = 0
		s.resetPlants()
		s.dry = false
		s.calm = false
	}
	s.stepPlants()
	// Integrate every wind change even if no frame is drawn this tick.
	s.voyage.advance(s.wind())
	hit := s.relight()
	s.stepGroups(hit)
	if hit {
		fmt.Fprintf(os.Stderr, "Shops %d / 3\n", s.lit)
	}
}

func (s *harbor) relight() bool {
	if s.lit >= len(stations) || s.station(s.lit).Sub(vec{s.x, 1, s.z}).Len() >= 1.54 {
		return false
	}
	s.stops[s.lit].switched = s.seconds
	s.lit++
	return true
}

func ease(t float32) float32 {
	t = max(0, min(1, t))
	return t * t * (3 - 2*t)
}

// Walk the same zigzag as the player. Turn towards each shop before
// reaching it and end with a clear view of the boats.
func marketPose(progress float32) viewpoint {
	z := startZ - (startZ+16.1)*progress
	frequency := math.Pi / float64(stations[0][2]-stations[1][2])
	// Look across the pavement while approaching a shop, then straighten
	// out as the path opens onto the quay.
	phase := frequency * float64(stations[0][2]-z)
	fade := ease((z+12.2)/4.3) * ease((startZ-z)/4.4)
	return viewpoint{
		x: -2.46 * float32(math.Cos(phase)) * fade, z: z,
		yaw:  -.96 * float32(math.Cos(phase+.26)) * fade,
		tilt: -.109 * float32(math.Pow(math.Cos(phase), 4)) * fade,
	}
}

type sceneOptions struct {
	metrics                       string
	captureFPS                    int
	noGodRays                     bool
	stage                         *harborstage.Stage
	cinematic                     bool
	view, shadowView              string
	dry, calm, reference, painted bool
	clock                         dayClock
}

// Keep gameplay at 60 Hz between recorded frames, including plant
// contacts and events crossed by a moving camera. Frame zero is at t=0.
func (s *harbor) captureFrame(i, frames int, options sceneOptions) {
	step := 1
	if options.captureFPS > 0 {
		step = 60 / options.captureFPS
	}
	for tick := max(0, (i-1)*step+1); tick <= i*step; tick++ {
		s.seconds = float32(tick) / 60
		progress := float64(tick) / (float64(frames) * float64(step))
		clock := options.clock
		if clock.active && !clock.paused {
			s.clock.hour = environment.WrapHour(clock.hour + 24*progress)
		}
		t := float32(progress)
		switch options.view {
		case "lane", "market", "ferns", "ascent", "delivery":
			if options.view != "lane" || !clock.active {
				s.place(routes[options.view].pose(t))
			}
			if options.view == "market" && s.relight() {
				s.pulseGroup()
			}
		case "quay":
			if !clock.active {
				s.camera.z = viewpoints["quay"].z - 3.8*(t*t*(3-2*t))
			}
		}
		s.stepGroups(false)
		s.stepPlants()
	}
}

func (a sceneOptions) scene() *harbor {
	s := &harbor{noGodRays: a.noGodRays, stage: a.stage, cinematic: a.cinematic, z: startZ, dry: a.dry, reference: a.reference, painted: a.painted, clock: a.clock, shadowView: a.shadowView}
	s.startWind(a.calm)
	return s
}

func capture(output io.Writer, path string, width, frames int, options sceneOptions, profile bool, cfg render.Config) (err error) {
	stream := path == "-"
	if !stream {
		if err = os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
	}
	dev, err := wgpu.Open(wgpu.Config{Backend: gfx.Backend(os.Getenv("GOD3_GFX_BACKEND"))})
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, dev.Close()) }()
	r, err := render.New(dev, cfg)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	s := options.scene()
	if err := s.selectView(options.view); err != nil {
		return err
	}
	if err = s.build(r); err != nil {
		return err
	}
	defer func() { err = errors.Join(err, s.ocean.Close()) }()
	defer s.coastDetail.close()
	if err = r.PrewarmBuiltins(); err != nil {
		return err
	}

	if err = r.PrewarmMaterials(); err != nil {
		return err
	}
	w, h := uint32(width), uint32(width*9/16)
	var p gfx.FramePacket
	img := image.NewNRGBA(image.Rect(0, 0, int(w), int(h)))
	start := time.Now()
	var stats captureProfile
	var monitor measurements
	var startCaptures uint64
	var startWait time.Duration
	var serial uint64
	for i := range frames {
		begin := time.Now()
		p.Reset()
		s.captureFrame(i, frames, options)
		if err = s.frame(&p, w, h, gfx.TargetOffscreen); err != nil {
			return err
		}
		extract := time.Since(begin)
		var passes []render.PassSample
		deadline := time.Now().Add(2 * time.Minute)
		// A still needs one full subpixel cycle at the requested pose.
		// Reuse the packet so the clock and cloth do not advance.
		warm := 0
		if !stream && frames == 1 && (cfg.AntiAliasing == render.AATemporal || cfg.AntiAliasing == render.AATemporal4x) {
			warm = 8
		}
		for {
			serial++
			p.Frame = serial
			if profile && i > 0 {
				passes, err = r.ProfileFrame(&p)
			} else {
				err = r.Render(&p)
			}
			if err != nil {
				return err
			}
			if warm == 0 && (stream || i == 0 || i == frames-1) {
				readStart := time.Now()
				if err = r.ReadView(0, img.Pix); err != nil {
					return err
				}
				if !stream && i > 0 {
					stats.readback += time.Since(readStart)
				}
			}
			// Populate the initial indirect-light grid before recording it.
			// Later frames follow the same probe budget as the live game.
			remaining, _ := r.GIProgress()
			if !r.Settled(0).Incomplete && (i != 0 || remaining == 0) {
				if warm > 0 {
					warm--
					continue
				}
				break
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("pipelines or initial lighting did not settle")
			}
			time.Sleep(time.Millisecond)
		}
		if options.metrics != "" {
			monitor.observe(r.Stats(), r.VirtualShadowStats())
		}
		if stream {
			// Only settled RGBA frames may enter the encoder. Avoid printing
			// benchmark statistics mixed with pixels or timing its backpressure.
			if _, err = output.Write(img.Pix); err != nil {
				return err
			}
		} else if i == 0 {
			startCaptures = r.Stats().ProbeCaptures
			_, _, startWait = dev.ProfileCounters()
			start = time.Now()
		} else {
			maps := r.ShadowCacheStats()
			stats.maps.Rendered += maps.Rendered
			stats.maps.Reused += maps.Reused
			stats.intervals = append(stats.intervals, time.Since(begin))
			if profile {
				stats.record(extract, passes)
			}
		}
	}
	if stream {
		return nil
	}
	elapsed := time.Since(start)
	if options.metrics != "" {
		monitor.Width, monitor.Height = int(w), int(h)
		capabilities := r.Caps()
		monitor.Adapter = capabilities.String()
		monitor.ShoreCells = s.coastDetail.stats.Resident
		monitor.GI = r.GIWork()
		if err = monitor.write(options.metrics, stats.intervals); err != nil {
			return err
		}
	}
	// Keep PNG compression outside frame timings. Multi-frame captures
	// show the final reconstruction, including motion and settled lighting.
	file, e := os.Create(path)
	if e != nil {
		return e
	}
	if err = errors.Join(png.Encode(file, img), file.Close()); err != nil {
		return err
	}
	caps := dev.Caps()
	fmt.Printf("%v  %dx%d  %d instances\n", caps.String(), w, h, len(p.Instances))
	fmt.Printf("Shore cells %d resident, %d pending\n", s.coastDetail.stats.Resident, s.coastDetail.stats.Pending)
	if cfg.DynamicGI.Enabled {
		remaining, active := r.GIProgress()
		fmt.Printf("Automatic GI active=%t proxies=%d remaining=%d\n", active, len(p.GIProxies), remaining)
	}
	if frames > 1 {
		_, _, waited := dev.ProfileCounters()
		fmt.Printf("Filtered cubes %d  shadow pages drawn %d  reused %d  CPU waiting for GPU %.2f ms/frame\n", r.Stats().ProbeCaptures-startCaptures, stats.maps.Rendered, stats.maps.Reused, float64(waited-startWait)/1e6/float64(frames-1))
	}
	stats.report(os.Stdout)
	if frames > 1 && !profile {
		fmt.Printf("%d offscreen frames after warmup, including final readback: %.2f ms/frame, %.1f FPS\n", frames-1, 1000*elapsed.Seconds()/float64(frames-1), float64(frames-1)/elapsed.Seconds())
	}
	return nil
}
func graphicsConfig(aa string, af int, reference, gi bool) render.Config {
	cfg := render.Config{AntiAliasing: render.AntiAliasing(aa), MaterialAnisotropy: uint16(af), ResolutionScale: 1, SampleCoverage: true, ShadowSize: 1280, Cascades: 4, VirtualShadows: true, LocalShadowLayers: 13, ProbeSize: 256}
	if aa == "" {
		cfg.AntiAliasing = render.AATemporal
		if reference {
			cfg.AntiAliasing = "msaa4x"
		}
	}
	if !reference {
		cfg.Preset = "Default"
		cfg.ProbeSize = 128
		cfg.WindShadowFrames = 2
		cfg.TemporalAtmosphere = true
	}
	if gi {
		cfg.DynamicGI = render.GIConfig{Enabled: true, Quality: "low", Rays: 32, Bounces: 2, ProbeBudget: 32}
		if !reference {
			cfg.DynamicGI.Rays, cfg.DynamicGI.ProbeBudget = 24, 16
			cfg.DynamicGI.BurstProbeBudget = 32
		}
	}
	return cfg
}

// Run starts the interactive player or a capture on the main OS thread.
func Run() error {
	metrics := flag.String("metrics", "", "write a new JSON frame-time and memory report alongside a PNG capture")
	adaptive := flag.Bool("adaptive", false, "adapt live scene resolution to the GPU frame budget")
	stagePath := flag.String("stage", "", "saved Harbor stage (default assets/harbor.stage.json beside the executable)")
	checkStage := flag.Bool("check-stage", false, "validate the packaged scene and exit without a GPU")
	out := flag.String("out", "", "write a PNG, or use - to stream RGBA frames on stdout")
	godRays := flag.Bool("god-rays", true, "scatter sunlight through shadowed mist")
	captureFPS := flag.Int("capture-fps", 60, "offscreen sampling rate (10, 12, 15, 20, 30 or 60 Hz)")
	width := flag.Int("width", 1920, "render width")
	frames := flag.Int("frames", 1, "offscreen frames including first capture")
	pace := flag.Bool("swapchain-pacing", true, "pace continuous rendering through surface acquisition")
	vsync := flag.Bool("vsync", false, "wait for display refresh when rendering to a window")
	capFPS := flag.Int("fps", 60, "surface frame rate cap (0 uncapped)")
	duration := flag.Duration("duration", 0, "close after this much time in the scene")
	autowalk := flag.Bool("autowalk", false, "walk the lane, market, ferns, ascent or delivery route once in the window")
	calm := flag.Bool("calm", false, "start with no local wind on sails and trees")
	dry := flag.Bool("dry", false, "start without rain or standing water")
	view := flag.String("view", "lane", "capture lane, timelapse, market, cafe, counter, bakery, shopfront, bread, fruit, florist, balcony, palms, planter, mosaic, garden, ferns, quay, bay, rig, wake, canopy, inland, square, terrace, ascent, waterfront, bicycle, delivery, sign, signback, skiff or rays")
	shadowView := flag.String("shadow-view", "all", "debug lighting: all, raw, sun, sun-contact, local, ao or none")
	painted := flag.Bool("painted", false, "use the original painted lane, timber and procedural rock materials")
	reference := flag.Bool("reference", false, "full-rate 256px reflection probes, full-resolution atmosphere and MSAA 4x")
	aa := flag.String("aa", "", "override anti-aliasing (taa, msaa4x, fxaa, spatial, off)")
	af := flag.Int("af", 8, "material anisotropic filtering, 1 to 16")
	lapse := flag.Bool("timelapse", false, "cycle through one day, keeping the chosen camera")
	period := flag.Duration("day-duration", defaultDay, "length of an interactive 24-hour cycle")
	hour := flag.Float64("hour", -1, "freeze at a local hour [0,24), or start the timelapse there")
	gi := flag.Bool("gi", false, "enable Vulkan dynamic indirect lighting")
	profile := flag.Bool("profile", false, "report CPU and GPU time by render pass for a multi-frame PNG capture")
	flag.Parse()
	stage, err := loadStage(*stagePath)
	if err != nil {
		return err
	}
	if *checkStage {
		if stage == nil {
			return fmt.Errorf("no stage specified or packaged")
		}
		fmt.Printf("Valid Harbor stage with %d shops, %d palms, %d camera keys, weather %s, hour %.2f\n", len(stage.Shops), len(stage.Palms), len(stage.Camera), stage.Weather.Sky, stage.Hour)
		return nil
	}
	explicit := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { explicit[f.Name] = true })
	cinematic := false
	if stage != nil {
		opts := stagedOptions(stage)
		if !explicit["hour"] {
			*hour = opts.clock.hour
		}
		if !explicit["timelapse"] && !explicit["hour"] {
			*lapse = stage.Cycle
		}
		if !explicit["day-duration"] {
			*period = opts.clock.period
		}
		if !explicit["gi"] {
			*gi = stage.GI
		}
		if !explicit["reference"] {
			*reference = opts.reference
		}
		cinematic = opts.cinematic && !explicit["view"] && !*autowalk
	}
	if *autowalk && *out != "" {
		return fmt.Errorf("-autowalk is for a live window, captures already follow the selected route")
	}
	if *metrics != "" && (*out == "" || *out == "-" || filepath.Clean(*metrics) == filepath.Clean(*out)) {
		return fmt.Errorf("-metrics needs a separate PNG output")
	}
	if *profile && (*frames < 2 || *out == "" || *out == "-") {
		return fmt.Errorf("-profile needs a PNG output and at least two frames")
	}
	if *capFPS < 0 || *capFPS > 1000 {
		return fmt.Errorf("invalid frame rate")
	}
	if *captureFPS < 10 || 60%*captureFPS != 0 || (explicit["capture-fps"] && *out == "") {
		return fmt.Errorf("-capture-fps requires -out and a rate of 10, 12, 15, 20, 30 or 60")
	}
	if *period <= 0 || !(*hour == -1 || *hour >= 0 && *hour < 24) {
		return fmt.Errorf("expected a positive day duration and hour in [0, 24)")
	}
	playing := *lapse || *view == "timelapse"
	clock := dayClock{active: playing || *hour >= 0, paused: !playing, period: *period, hour: *hour}
	if clock.hour < 0 {
		clock.hour = 5
	}
	if *af < 1 || *af > 16 {
		return fmt.Errorf("invalid anisotropy level")
	}
	if *width < 128 || *width > 7680 || *frames < 1 {
		return fmt.Errorf("invalid dimensions or frame count")
	}
	opts := sceneOptions{noGodRays: !*godRays, metrics: *metrics, captureFPS: *captureFPS, stage: stage, cinematic: cinematic, view: *view, shadowView: *shadowView, dry: *dry, calm: *calm, reference: *reference, painted: *painted, clock: clock}
	cfg := opts.graphics(*aa, *af, *gi)
	if stage != nil && !explicit["adaptive"] && *out == "" && !*gi && !*reference && *capFPS > 0 {
		*adaptive = stage.Adaptive
	}
	if *adaptive {
		if *out != "" || *reference || *gi || *capFPS <= 0 {
			return fmt.Errorf("-adaptive needs a capped window without GI or reference rendering")
		}
		cfg.AdaptiveFrameBudget = time.Second / time.Duration(*capFPS)
	}
	switch *shadowView {
	case "all", "sun", "sun-contact", "local", "ao", "none":
	case "raw":
		cfg.Preset = ""
	default:
		return fmt.Errorf("invalid shadow view %q", *shadowView)
	}

	if *out != "" {
		return capture(os.Stdout, *out, *width, *frames, opts, *profile, cfg)
	}
	win := window.New(window.Config{SwapchainPacing: *pace, NoVSync: !*vsync, MaxFPS: *capFPS, Title: clock.title(), Width: *width, Height: *width * 9 / 16})
	s := opts.scene()
	s.present = win.Stats
	s.duration, s.title = *duration, clock.title()
	if err := s.selectView(*view); err != nil {
		return err
	}
	if *autowalk {
		if err := s.startWalk(*view); err != nil {
			return err
		}
	}
	draw := render.NewPlugin(cfg)
	app := core.NewApp(win, wgpu.NewPlugin(wgpu.Config{}), draw, s)
	if err := errors.Join(win.Drive(context.Background(), app), draw.Err(), s.frameErr); err != nil {
		return err
	}
	if *duration > 0 {
		if s.frames == 0 {
			return fmt.Errorf("no frames submitted")
		}
		stats := win.Stats()
		s.observePresent(stats)
		fmt.Printf("Surface %dx%d submitted %d presents %d VSync %t\n", stats.SurfaceW, stats.SurfaceH, s.frames, stats.Presents, *vsync)
		s.surface.presentReport(os.Stdout)
	}
	return nil
}
