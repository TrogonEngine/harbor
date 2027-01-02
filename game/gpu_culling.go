package game

import (
	"fmt"
	"io"

	"github.com/trogonengine/trogon/graphics/render"
)

// Camera LOD changes can invalidate the shadow page cache. Allow each
// workload to be measured separately while keeping other GPU passes intact.
func configureCulling(cfg *render.Config, mode string) error {
	switch mode {
	case "off", "camera", "shadows", "both":
		cfg.GPUInstances = false
		cfg.GPUShadowInvalidation = false
		cfg.AdaptiveInstances = mode == "camera" || mode == "both"
		cfg.GPUShadowCulling = mode == "shadows" || mode == "both"
		return nil
	default:
		return fmt.Errorf("invalid -gpu-culling %q, expected shadows, camera, both or off", mode)
	}
}

// Count work encoded by the renderer. No query, fence or GPU readback.
// Candidates are input bounds, not the number of surviving instances.
type cullingProfile struct {
	samples, cameraCandidates, cameraDispatches uint64
	shadowCandidates, layers, shadowTests       uint64
}

func (p *cullingProfile) observe(r *render.Renderer) {
	c, s := r.GPUInstanceStats(), r.GPUShadowStats()
	p.samples++
	p.cameraCandidates += uint64(c.Candidates)
	p.cameraDispatches += uint64(c.Dispatches)
	p.shadowCandidates += uint64(s.Candidates)
	p.layers += uint64(s.Layers)
	p.shadowTests += uint64(s.Candidates) * uint64(s.Layers)
}

func (p *cullingProfile) report(w io.Writer) {
	if p.samples == 0 {
		return
	}
	fmt.Fprintf(w, "GPU culling over %d samples: camera %d candidates, %d dispatches, shadows %d candidates, %d layers, %d candidate-layer pairs\n",
		p.samples, p.cameraCandidates, p.cameraDispatches, p.shadowCandidates, p.layers, p.shadowTests)
}
