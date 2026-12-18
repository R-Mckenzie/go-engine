// Command examples runs one engine scene from the repository root.
package main

import (
	"flag"
	"log"
	"runtime"

	"github.com/R-Mckenzie/go-engine/engine"
)

// Keep GLFW on the initial thread for Cocoa.
func init() { runtime.LockOSThread() }

func main() {
	profile := flag.Bool("profile", false, "measure 120 frames and exit")
	flag.Parse()
	scenes := map[string]func(*engine.Game) engine.Scene{
		"lighting": newLighting, "maps": newMap, "animation": newAnimation,
	}
	create := scenes[flag.Arg(0)]
	if flag.NArg() != 1 || create == nil {
		log.Fatal("usage: go run ./examples [-profile] lighting|maps|animation")
	}
	game := engine.CreateGame(960, 640)
	game.SetScene(create(game))
	if *profile {
		game.RunFrameProfile()
		return
	}
	game.Run()
}
