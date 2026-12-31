//go:build !trogon_build_steam

package game

import "embed"

//go:embed art/*.png art/scans/*.jpg art/quay/*.mesh art/quay/*.tex
var artwork embed.FS

func prepareArtwork(bool) (func(), error) { return func() {}, nil }
