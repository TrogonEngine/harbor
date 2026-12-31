package main

import "testing"

func TestThicknessAndVeins(t *testing.T) {
	const w = 9
	pixels := make([]byte, w*w*4)
	for i := range w * w {
		copy(pixels[i*4:], []byte{38, 119, 35, 255})
	}
	const vein = 4 * (4*w + 4)
	copy(pixels[vein:], []byte{108, 210, 79, 255})
	copy(pixels[:], []byte{225, 24, 15, 255})
	out := lamina(pixels, w, w)
	if out[vein+2] <= out[vein+6] || out[1] != 255 || out[2] != 255 || out[vein+5] >= 255 {
		t.Error("lost veins, thin green tissue or opaque spathe")
	}
	for i := range w * w {
		if out[i*4] != 255 || out[i*4+3] != 255 {
			t.Fatal("mask affects ambient visibility or opacity")
		}
	}
}
