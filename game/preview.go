package game

import (
	"errors"
	"image"
	"os"

	harborstage "github.com/trogonengine/harbor/stage"
	"github.com/trogonengine/trogon/foundation/core"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/contracts/platform"
	"github.com/trogonengine/trogon/graphics/render"
	"github.com/trogonengine/trogon/graphics/render/backend/wgpu"
)

// Preview renders an authored stage into frames borrowed from the host.
// The host owns the input loop and starts and shuts down the app.
func Preview(stagePath string, serve func(*core.App, func(*image.RGBA) error) error) (err error) {
	stage, err := harborstage.Read(stagePath)
	if err != nil {
		return err
	}
	opts := stagedOptions(stage)
	dev, err := wgpu.Open(wgpu.Config{Backend: gfx.Backend(os.Getenv("GOD3_GFX_BACKEND"))})
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, dev.Close()) }()
	cfg := opts.graphics("", 8, stage.GI)
	// Studio draws only the offscreen view. Compile its required pipelines
	// on demand, avoiding warmup of the standalone game's other variants.
	cfg.NoBackgroundPrewarm = true
	r, err := render.New(dev, cfg)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	s := opts.scene()
	if err = s.build(r); err != nil {
		return err
	}
	defer func() { err = errors.Join(err, s.Shutdown(nil)) }()
	app := core.NewApp()
	if err = app.AddSystem(core.FixedUpdate, core.System{Name: "harbor.walk", ReadsRes: core.Types(core.T[*core.InputSnapshot]()), Run: func(ctx *core.SystemCtx) {
		in := ctx.MustResource[*core.InputSnapshot]()
		s.walk(in)
		if in.Pressed(core.DeviceKeyboard, platform.KeyEscape) {
			app.RequestQuit()
		}
	}}); err != nil {
		return err
	}
	var p gfx.FramePacket
	var frame uint64
	return serve(app, func(img *image.RGBA) error {
		p.Reset()
		if err := s.frame(&p, uint32(img.Rect.Dx()), uint32(img.Rect.Dy()), gfx.TargetOffscreen); err != nil {
			return err
		}
		// Warm both history states while the host is still in its startup
		// phase. A partially compiled scene must never be shown as ready.
		starting := frame == 0
		for {
			frame++
			p.Frame = frame
			if err := r.Render(&p); err != nil {
				return err
			}
			if err := r.ReadView(0, img.Pix); err != nil {
				return err
			}
			if !starting || (frame >= 2 && !r.Settled(0).Incomplete) {
				return nil
			}
		}
	})
}
