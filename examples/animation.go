package main

import (
	"log"
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
	"github.com/go-gl/mathgl/mgl32"
)

type animationScene struct {
	run    *engine.Animation
	sprite engine.Sprite
}

func newAnimation(game *engine.Game) engine.Scene {
	sheet, err := game.Assets.Image("res/3 Dude_Monster/Dude_Monster_Run_6.png")
	if err != nil {
		log.Fatal(err)
	}
	// Six 32x32 cells in one row, played at eight frames per second.
	run := engine.NewAnimation(sheet, 8, 6, 1, 32, 32, false)
	run.Play()
	sprite := engine.NewSprite(192, 192, 480, 320, 10, run.Frame(), nil)
	return &animationScene{run: run, sprite: sprite}
}

func (s *animationScene) Update(dt time.Duration) {
	if engine.Input.KeyOnce(engine.KeySpace) {
		if s.run.IsPlaying {
			s.run.Stop()
		} else {
			s.run.Play()
		}
	}
	s.run.Update(dt)
	if s.run.Changed {
		s.sprite.SetTexture(s.run.Frame())
	}
}

func (s *animationScene) Draw() {
	engine.Renderer.BeginScene(engine.Camera2D{}, mgl32.Vec3{1, 1, 1}, 2)
	engine.Renderer.PushItem(s.sprite)
}
