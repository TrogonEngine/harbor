// Command preview draws the Harbor stage over Studio's frame transport.
package main

import (
	"fmt"
	"image"
	"os"
	"runtime"

	"github.com/trogonengine/core"
	"github.com/trogonengine/editor/preview"
	"github.com/trogonengine/harbor/game"
)

func main() {
	runtime.LockOSThread()
	err := game.Preview(os.Getenv("TROGON_SNAPSHOT"), func(app *core.App, draw func(*image.RGBA) error) error {
		return preview.Run(app, draw)
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
