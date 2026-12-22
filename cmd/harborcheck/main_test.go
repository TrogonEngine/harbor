package main

import (
	"image"
	"image/color"
	"testing"
)

func TestImageComparison(t *testing.T) {
	a := image.NewNRGBA(image.Rect(0, 0, 4, 1))
	b := image.NewNRGBA(a.Bounds())
	a.SetNRGBA(1, 0, color.NRGBA{R: 255, A: 255})
	if std, mae, part, err := compare(a, b); err != nil || std < 30 || mae != 21.25 || part != .25 {
		t.Fatal(std, mae, part, err)
	}
	if _, mae, part, err := compare(a, a); err != nil || mae != 0 || part != 0 {
		t.Fatal(mae, part, err)
	}
	if _, _, _, err := compare(a, image.NewRGBA(image.Rect(0, 0, 1, 1))); err == nil {
		t.Fatal("size mismatch")
	}
}
