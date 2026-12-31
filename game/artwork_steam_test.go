//go:build trogon_build_steam

package game

import (
	"bytes"
	"io/fs"
	"os"
	"testing"

	"github.com/trogonengine/harbor/internal/artpack"
)

// Run the ordinary scene and material tests against real packs as well.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "harbor-test-packs-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	if err := artpack.Write(os.DirFS("."), dir); err != nil {
		panic(err)
	}
	artwork, err = artpack.Open(dir)
	if err != nil {
		panic(err)
	}
	defer artwork.Close()
	m.Run()
}

func TestSteamArtwork(t *testing.T) {
	src := os.DirFS(".")
	for _, pattern := range []string{"art/*.png", "art/scans/*.jpg", "art/quay/*.tex", "art/quay/*.mesh"} {
		names, err := fs.Glob(src, pattern)
		if err != nil || len(names) == 0 {
			t.Fatalf("%s: %v", pattern, err)
		}
		for _, name := range names {
			want, err := fs.ReadFile(src, name)
			if err != nil {
				t.Fatal(err)
			}
			got, err := artwork.ReadFile(name)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("%s changed in the Steam build: %v", name, err)
			}
		}
		t.Logf("%s: %d byte-identical files", pattern, len(names))
	}
}
