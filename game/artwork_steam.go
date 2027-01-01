//go:build trogon_build_steam

package game

import (
	"os"
	"path/filepath"

	"github.com/trogonengine/harbor/internal/artpack"
)

var artwork *artpack.Library

func prepareArtwork(verify bool) (func(), error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	lib, err := artpack.Open(filepath.Join(filepath.Dir(exe), "assets"))
	if err != nil {
		return nil, err
	}
	if verify {
		if err := lib.Verify(); err != nil {
			lib.Close()
			return nil, err
		}
	}
	artwork = lib
	return func() { lib.Close() }, nil
}
