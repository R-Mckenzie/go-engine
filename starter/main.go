// Lantern Garden is a small, self-contained Scene2D game.
package main

import (
	"embed"
	"flag"
	"log"
	"runtime"
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
	"github.com/R-Mckenzie/go-engine/internal/lightinspect"
)

//go:embed res
var files embed.FS

func init() { runtime.LockOSThread() }

func main() {
	inspect := flag.Bool("inspect-light", false, "edit the lantern and export Go settings")
	watch := flag.Bool("watch-assets", false, "preview edits from the project directory")
	flag.Parse()

	game := engine.CreateGameFS(960, 640, files)
	game.SetIntegerScaling(true)
	if *watch {
		game.WatchAssets()
	}
	game.SetScene(engine.NewScene2D(func(s *engine.Scene2D) error {
		return garden(s, *inspect)
	}))
	if err := game.RunE(); err != nil {
		log.Fatal(err)
	}
}

func garden(s *engine.Scene2D, inspect bool) error {
	if err := s.LoadMap("res/garden.tmx"); err != nil {
		return err
	}
	s.Camera.SetZoom(4)
	hero, err := s.LoadCharacter("res/traveller.json")
	if err != nil {
		return err
	}
	hero.At(80, 76)

	move := engine.MoveActions{Left: "left", Right: "right", Up: "up", Down: "down"}
	engine.Input.Bind(move.Left, engine.KeyA, engine.KeyLeft)
	engine.Input.Bind(move.Right, engine.KeyD, engine.KeyRight)
	engine.Input.Bind(move.Up, engine.KeyW, engine.KeyUp)
	engine.Input.Bind(move.Down, engine.KeyS, engine.KeyDown)
	s.OnUpdate = func(dt time.Duration) { hero.Walk(move.Direction(), dt) }

	lamp := lighting(s, hero)
	if inspect {
		lightinspect.Open(s, lamp)
	}
	return nil
}

// Replace the statements above return with the inspector's G output.
func lighting(s *engine.Scene2D, hero *engine.Character) *engine.ManagedLight {
	s.Environment = engine.Dusk()
	lamp := s.Light(engine.Lantern())
	lamp.Radius = 85
	lamp.AttachTo(hero.Sprite)
	lamp.Offset(8, -3)
	return lamp
}
