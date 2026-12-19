package main

import (
	"log"
	"math"
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
	"github.com/go-gl/mathgl/mgl32"
)

type lightingScene struct {
	floor engine.Tilemap
	angle float64
}

func newLighting(game *engine.Game) engine.Scene {
	floor, err := game.Assets.LoadTilemap("res/test.tmx", "res/atlas.png", "res/atlas_n.png", 1)
	if err != nil {
		log.Fatal(err)
	}
	return &lightingScene{floor: floor}
}

func (s *lightingScene) Exit() { s.floor.Close() }

func (s *lightingScene) Update(dt time.Duration) {
	s.angle += dt.Seconds()
	s.floor.Update(dt)
}

func (s *lightingScene) Draw() {
	engine.Renderer.BeginScene(engine.Camera2D{}, mgl32.Vec3{0.06, 0.07, 0.12}, 2)
	engine.Renderer.PushItem(&s.floor)

	// Sweep a warm light over the normal map. Hold Space to see ambient light alone.
	if !engine.Input.KeyDown(engine.KeySpace) {
		x := 480 + 260*float32(math.Cos(s.angle))
		y := 320 + 170*float32(math.Sin(s.angle))
		engine.Renderer.PushLight(engine.NewLight(x, y, 70, 1, 0.65, 0.32, 1, 0.5, 0.2, 4))
	}
}
