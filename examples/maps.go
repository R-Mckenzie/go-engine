package main

import (
	"log"
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
	"github.com/go-gl/mathgl/mgl32"
)

type mapScene struct {
	hall   engine.Tilemap
	camera engine.Camera2D
	spawn  mgl32.Vec2
}

func newMap(game *engine.Game) engine.Scene {
	hall, err := game.Assets.LoadTilemap("res/test.tmx", "res/atlas.png", "", 1)
	if err != nil {
		log.Fatal(err)
	}
	start, err := hall.Objects.SpawnPoint("start")
	if err != nil {
		log.Fatal(err)
	}
	return &mapScene{hall: hall, spawn: mgl32.Vec2{float32(start.X), float32(start.Y)}}
}

func (s *mapScene) Exit() { s.hall.Close() }

func (s *mapScene) Update(dt time.Duration) {
	s.hall.Update(dt)
	if engine.Input.KeyOnce(engine.KeySpace) {
		if s.camera.Zoom() == 1 {
			s.camera.SetZoom(2)
		} else {
			s.camera.SetZoom(1)
		}
		w, h := s.hall.PixelSize()
		s.camera.Follow(s.spawn, w, h)
	}
}

func (s *mapScene) Draw() {
	engine.Renderer.BeginScene(s.camera, mgl32.Vec3{1, 1, 1}, 2)
	engine.Renderer.PushItem(&s.hall)

	// Project the marker each frame so its font size stays fixed when zooming.
	p := s.camera.WorldToScreen(s.spawn)
	engine.UI.Begin()
	engine.UI.Label("+ start", p.X(), p.Y(), 24, mgl32.Vec4{1, 0.85, 0.25, 1})
	engine.UI.End()
}
