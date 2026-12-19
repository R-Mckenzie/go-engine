// Command examples runs one engine scene from the repository root.
package main

import (
	"flag"
	"image/png"
	"log"
	"os"
	"runtime"

	"github.com/R-Mckenzie/go-engine/engine"
)

// Keep GLFW on the initial thread for Cocoa.
func init() { runtime.LockOSThread() }

func main() {
	profile := flag.Bool("profile", false, "measure 120 frames and exit")
	snapshot := flag.String("snapshot", "", "save the first fixed tick as PNG and exit")
	watchAssets := flag.Bool("watch-assets", false, "reload shaders, textures and JSON definitions during play")
	inspect := flag.Bool("inspect-light", false, "open the showcase lighting inspector")
	flag.Parse()
	scenes := map[string]func(*engine.Game) engine.Scene{
		"combat": newCombat,
		"showcase": func(game *engine.Game) engine.Scene {
			game.SetIntegerScaling(true)
			return engine.NewScene2D(func(s *engine.Scene2D) error { return showcase(s, *inspect) })
		},
		"lighting": newLighting, "maps": newMap, "animation": newAnimation,
		"emission": newEmission,
	}
	create := scenes[flag.Arg(0)]
	if (*inspect && flag.Arg(0) != "showcase") || (*profile && *snapshot != "") || flag.NArg() != 1 || create == nil {
		log.Fatal("usage: go run ./examples [-watch-assets] [-inspect-light] [-profile | -snapshot file.png] lighting|emission|maps|animation|showcase|combat")
	}
	game := engine.CreateGame(960, 640)
	defer game.Close()
	if *watchAssets {
		game.WatchAssets()
	}
	game.SetScene(create(game))
	if *snapshot != "" {
		img, err := game.RunSnapshot()
		if err != nil {
			log.Fatal(err)
		}
		file, err := os.Create(*snapshot)
		if err != nil {
			log.Fatal(err)
		}
		err = png.Encode(file, img)
		closeErr := file.Close()
		if err != nil {
			log.Fatal(err)
		}
		if closeErr != nil {
			log.Fatal(closeErr)
		}
		return
	}
	if *profile {
		game.RunFrameProfile()
		return
	}
	if err := game.RunE(); err != nil {
		log.Fatal(err)
	}
}
