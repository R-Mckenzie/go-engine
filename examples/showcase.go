package main

import (
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
	"github.com/R-Mckenzie/go-engine/internal/lightinspect"
)

func showcase(s *engine.Scene2D, inspect bool) error {
	if err := s.LoadMap("res/test.tmx"); err != nil {
		return err
	}
	start, err := s.Map.Objects.SpawnPoint("start")
	if err != nil {
		return err
	}
	hero, err := s.LoadCharacter("res/hero.json")
	if err != nil {
		return err
	}
	hero.At(start.X, start.Y)
	s.Camera.SetZoom(2)
	s.Camera.PixelSnap = true
	s.Track(hero.Sprite, 90*time.Millisecond)

	move := engine.MoveActions{Left: "left", Right: "right", Up: "up", Down: "down"}
	engine.Input.Bind(move.Left, engine.KeyA, engine.KeyLeft, engine.PadLeft)
	engine.Input.Bind(move.Right, engine.KeyD, engine.KeyRight, engine.PadRight)
	engine.Input.Bind(move.Up, engine.KeyW, engine.KeyUp, engine.PadUp)
	engine.Input.Bind(move.Down, engine.KeyS, engine.KeyDown, engine.PadDown)
	s.OnUpdate = func(dt time.Duration) { hero.Walk(move.Direction(), dt) }

	s.Environment = engine.Dusk()
	lamp := s.Light(engine.Lantern())
	lamp.AttachTo(hero.Sprite)
	lamp.Offset(12, -8)
	if inspect {
		lightinspect.Open(s, lamp)
		return nil
	}
	s.OnInput = func() {
		if engine.Input.KeyOnce(engine.KeySpace) {
			if s.Environment == engine.Neutral() {
				s.Environment = engine.Dusk()
			} else {
				s.Environment = engine.Neutral()
			}
		}
	}
	return nil
}
