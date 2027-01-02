package main

import (
	"os"
	"path/filepath"

	"github.com/trogonengine/trogon/content/assets/bake"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
)

// Estimate relative thickness and vein density from the pigment map.
// Red is reserved for ambient occlusion. Pale, narrow ridges in a
// green patch absorb more transmitted light than the blade around them.
// Broad variegated stripes are pigment, not a network of thick veins.
func lamina(src []byte, w, h int) []byte {
	dst := make([]byte, len(src))
	unit := func(x float32) float32 { return min(1, max(0, x)) }
	luma := func(x, y int) float32 {
		j := 4 * (min(h-1, max(0, y))*w + min(w-1, max(0, x)))
		return (float32(src[j]) + 2*float32(src[j+1]) + float32(src[j+2])) / 4
	}
	stride := max(1, w/512)
	for i := range w * h {
		x, y := i%w, i/w
		j := 4 * i
		r, g, b := float32(src[j]), float32(src[j+1]), float32(src[j+2])
		blade := unit((g-r+7)/23) * unit((g-b+4)/24)
		// A ridge must be lighter than both sides, not just one outline.
		level := luma(x, y)
		side := min(max(luma(x-stride, y), luma(x+stride, y)), max(luma(x, y-stride), luma(x, y+stride)))
		vein := unit((level - side - 5) / 44)
		thickness := .18 + .38*unit((165-g)/130)
		dst[j], dst[j+3] = 255, 255
		dst[j+1] = byte(255*(1-blade*(1-thickness)) + .5)
		dst[j+2] = byte(255*(1-blade*(1-.83*vein)) + .5)
	}
	return dst
}

func (m model) leafMask(data []byte, out string) error {
	pix, w, h, err := embeddedColor(data)
	if err != nil {
		return err
	}
	name := m.name + "-leaf"
	settings := bake.TextureSettings{MaxSize: m.size, Compression: "bc7", ColorSpace: "linear"}
	tex, _, err := bake.BakeTexture(name, lamina(pix, w, h), w, h, settings, assets.DefaultLimits())
	if err != nil {
		return err
	}
	id := assets.DeriveGUID(assets.GUID{}, assets.KindTexture, "harbor/quay/"+name)
	return os.WriteFile(filepath.Join(out, name+".tex"), assets.EncodeTexture(id, tex), 0644)
}
