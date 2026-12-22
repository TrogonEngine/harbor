// Command harbor opens the rainy market or captures a specified view.
package main

import (
	"fmt"
	"os"
	"runtime"

	"github.com/trogonengine/harbor/game"
)

func main() {
	runtime.LockOSThread()
	if err := game.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
