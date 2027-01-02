package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/qmuntal/gltf"
	"github.com/qmuntal/gltf/modeler"
	"github.com/trogonengine/trogon/content/assets/bake"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
)

func embeddedColor(data []byte) ([]byte, int, int, error) {
	var d gltf.Document
	if err := gltf.NewDecoder(bytes.NewReader(data)).Decode(&d); err != nil {
		return nil, 0, 0, err
	}
	if len(d.Images) == 0 || d.Images[0].BufferView == nil {
		return nil, 0, 0, fmt.Errorf("expected embedded colour map")
	}
	src, err := modeler.ReadBufferView(&d, d.BufferViews[*d.Images[0].BufferView])
	if err != nil {
		return nil, 0, 0, err
	}
	return bake.DecodeImage(src, assets.DefaultLimits())
}

// Pink and gold ipês share one mesh. Replace only the yellow of the
// trumpet clusters, preserving the green shoots and the grey-brown trunk.
func (m model) treeMaps(data []byte, out string) error {
	lim := assets.DefaultLimits()
	pix, w, h, err := embeddedColor(data)
	if err != nil {
		return err
	}
	save := func(name string) error {
		tex, _, err := bake.BakeTexture(name, pix, w, h, bake.TextureSettings{MaxSize: m.size, Compression: "bc7"}, lim)
		if err != nil {
			return err
		}
		id := assets.DeriveGUID(assets.GUID{}, assets.KindTexture, "harbor/quay/"+name)
		return os.WriteFile(filepath.Join(out, name+".tex"), assets.EncodeTexture(id, tex), 0644)
	}
	if m.name != "florada" {
		if err := save(m.name + "-color"); err != nil || m.name != "ipe" {
			return err
		}
	}
	for i := 0; i < len(pix); i += 4 {
		r, g, b := float32(pix[i]), float32(pix[i+1]), float32(pix[i+2])
		// Feather the selection on the antialiased outlines of dark petals.
		weight := min(1, max(0, (min(r, g)-b-13)/33)) * min(1, max(0, (r-g+12)/17))
		pix[i] = byte(min(255, r+weight*12))
		pix[i+1] = byte(g + weight*(.51*g+.48*b-g))
		pix[i+2] = byte(b + weight*(.63*r+.34*b-b))
	}
	return save(m.name + "-rosa-color")
}
