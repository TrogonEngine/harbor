package game

import (
	"bytes"
	"strings"
	"testing"

	"github.com/trogonengine/trogon/graphics/render"
)

func TestCullingModes(t *testing.T) {
	for _, tc := range []struct {
		mode                      string
		enhanced, camera, shadows bool
	}{
		{"off", false, false, false},
		{"off", true, false, false},
		{"shadows", true, false, true},
		{"camera", true, true, false},
		{"both", true, true, true},
	} {
		opts := sceneOptions{enhanced: tc.enhanced, reference: !tc.enhanced}
		cfg := opts.graphics("taa", 8, true)
		if err := configureCulling(&cfg, tc.mode); err != nil {
			t.Fatal(err)
		}
		if cfg.GPUShadowCulling != tc.shadows || cfg.AdaptiveInstances != tc.camera ||
			cfg.GPUInstances || cfg.GPUShadowInvalidation || cfg.GPUClusters != tc.enhanced ||
			cfg.ResolutionScale != 1 || cfg.AntiAliasing != render.AATemporal || cfg.ShadowSize != 1280 || !cfg.DynamicGI.Enabled {
			t.Fatalf("unexpected rendering settings for %+v", tc)
		}
	}
	if configureCulling(&render.Config{}, "unknown") == nil {
		t.Fatal("invalid GPU culling mode accepted")
	}
}

func TestCullingReport(t *testing.T) {
	var buf bytes.Buffer
	var p cullingProfile
	p.report(&buf)
	if buf.Len() != 0 {
		t.Fatal("report before first sample")
	}
	p.samples, p.shadowTests = 2, 246
	p.report(&buf)
	if !strings.Contains(buf.String(), "246 candidate-layer pairs") {
		t.Fatalf("missing workload: %s", buf.String())
	}
}
