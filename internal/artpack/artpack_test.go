package artpack

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/trogonengine/trogon/content/assets/pak"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
)

func fixture(t *testing.T) fstest.MapFS {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	var atlas, scan bytes.Buffer
	if err := png.Encode(&atlas, img); err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(&scan, img, nil); err != nil {
		t.Fatal(err)
	}
	src := fstest.MapFS{
		"art/shops.png":       {Data: atlas.Bytes()},
		"art/scans/stone.jpg": {Data: scan.Bytes()},
		"art/quay/README.md":  {Data: []byte("source notes")},
	}
	for _, model := range []string{"ipe", "creel", "maca", "gull", "galo", "ring"} {
		name := "art/quay/" + model + "-color.tex"
		id := assets.DeriveGUID(assets.GUID{}, assets.KindTexture, name)
		tex := &assets.Texture{Name: model, Format: assets.TexBC7SRGB, Width: 4, Height: 4,
			Mips: [][]byte{make([]byte, 16), make([]byte, 16), make([]byte, 16)}}
		src[name] = &fstest.MapFile{Data: assets.EncodeTexture(id, tex)}
	}
	return src
}

func read(t *testing.T, dir, group string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, group+".pak"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestIndependentPacks(t *testing.T) {
	src := fixture(t)
	a, b, c := t.TempDir(), t.TempDir(), t.TempDir()
	for _, dir := range []string{a, b} {
		if err := Write(src, dir); err != nil {
			t.Fatal(err)
		}
	}
	lib, err := Open(a)
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	if err := lib.Verify(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"art/quay/README.md", "../art/shops.png", "art/SHOPS.png"} {
		if _, err := lib.Open(name); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	const name = "art/quay/gull-color.tex"
	got, err := lib.ReadFile(name)
	if err != nil || !bytes.Equal(got, src[name].Data) {
		t.Fatal("BC7 bytes changed", err)
	}
	id, tex, err := assets.DecodeTexture(got, assets.DefaultLimits())
	if err != nil {
		t.Fatal(err)
	}
	tex.Mips[0][0]++
	src[name].Data = assets.EncodeTexture(id, tex)
	if err := Write(src, c); err != nil {
		t.Fatal(err)
	}
	for _, group := range features {
		first := read(t, a, group)
		if !bytes.Equal(first, read(t, b, group)) {
			t.Fatalf("unstable %s.pak", group)
		}
		if changed := !bytes.Equal(first, read(t, c, group)); changed != (group == "quay") {
			t.Fatalf("unexpected update to %s.pak: changed=%v", group, changed)
		}
	}
}

func TestPackFailure(t *testing.T) {
	src := fixture(t)
	dir := t.TempDir()
	if err := Write(src, dir); err != nil {
		t.Fatal(err)
	}
	data := read(t, dir, "quay")
	const name = "art/quay/gull-color.tex"
	pos := bytes.Index(data, src[name].Data)
	if pos < 0 {
		t.Fatal("missing native texture in quay.pak")
	}
	data[pos] ^= 1
	if err := os.WriteFile(filepath.Join(dir, "quay.pak"), data, 0644); err != nil {
		t.Fatal(err)
	}
	lib, err := Open(dir)
	if err != nil {
		t.Fatal("mount should only read indexes", err)
	}
	if _, err := lib.ReadFile("art/quay/ring-color.tex"); err != nil {
		t.Fatal(err)
	}
	if err := lib.Verify(); !errors.Is(err, pak.ErrFormat) {
		t.Fatalf("corrupt entry: %v", err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "coast.pak")); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("incomplete install: %v", err)
	}
	src[name].Data = []byte("bad texture")
	if err := Write(src, t.TempDir()); err == nil {
		t.Fatal("packed a corrupt texture")
	}
}
