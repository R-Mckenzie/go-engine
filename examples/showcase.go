package main

import (
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
	"github.com/R-Mckenzie/go-engine/engine/lightinspect"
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
	s.Track(hero, 90*time.Millisecond)

	move := engine.DefaultMoveActions()
	s.OnUpdate = func(dt time.Duration) { hero.Walk(move.Direction(), dt) }

	s.Environment = engine.Dusk()
	lamp := s.Light(engine.Lantern()).AttachTo(hero).Offset(12, -8)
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
