package engine_test

import (
	"log"
	"runtime"
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
)

func ExampleOpen() {
	runtime.LockOSThread()

	game, err := engine.Open(engine.Config{
		Width:          960,
		Height:         640,
		Title:          "My Game",
		IntegerScaling: true,
	})
	if err != nil {
		log.Fatal(err)
	}
	game.SetScene(engine.NewScene2D(func(s *engine.Scene2D) error {
		s.OnHUD = func() {
			engine.UI.CenterLabelIn(s.Screen(), "Hello, world!", 32, engine.HexAlpha(0xf7f1db, 1))
		}
		return nil
	}))
	if err := game.RunE(); err != nil {
		log.Fatal(err)
	}
}

func ExampleNewScene2D() {
	scene := engine.NewScene2D(func(s *engine.Scene2D) error {
		if err := s.LoadMap("res/garden.tmx"); err != nil {
			return err
		}
		hero, err := s.LoadCharacter("res/traveller.json")
		if err != nil {
			return err
		}
		hero.At(80, 76)
		s.Camera.SetZoom(4)
		s.Track(hero, 90*time.Millisecond)

		move := engine.DefaultMoveActions()
		s.OnUpdate = func(dt time.Duration) {
			hero.Walk(move.Direction(), dt)
		}
		return nil
	})
	_ = scene
}

func ExampleScene2D_Light() {
	scene := engine.NewScene2D(func(s *engine.Scene2D) error {
		s.Environment = engine.Dusk()
		lamp := s.Light(engine.Lantern())
		lamp.Radius = 120
		lamp.At(160, 120)
		return nil
	})
	_ = scene
}
