package main

import (
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
	"github.com/go-gl/mathgl/mgl32"
)

type emissionScene struct {
	flame    *engine.Animation
	glow     engine.Texture
	blackout bool
	noBloom  bool
}

func newEmission(game *engine.Game) engine.Scene {
	sheet, err := game.Assets.Image("res/torch.png")
	if err != nil {
		panic(err)
	}
	glow, err := game.Assets.Texture("res/torch_e.png")
	if err != nil {
		panic(err)
	}
	flame := engine.NewAnimation(sheet, 9, 6, 1, 16, 24, false)
	flame.Play()
	return &emissionScene{flame: flame, glow: glow}
}

func (s *emissionScene) Update(dt time.Duration) {
	s.flame.Update(dt)
	if engine.Input.KeyOnce(engine.KeyB) {
		s.noBloom = !s.noBloom
	}
	if engine.Input.KeyOnce(engine.KeySpace) {
		s.blackout = !s.blackout
	}
}

func (s *emissionScene) Draw() {
	ambient := mgl32.Vec3{0.32, 0.36, 0.48}
	hint := "Space   Turn ambient light off"
	if s.blackout {
		ambient = mgl32.Vec3{}
		hint = "Space   Turn ambient light on"
	}
	engine.Renderer.BeginScene(engine.Camera2D{}, ambient, 1)
	engine.Renderer.SetBloom(32, 1.25)
	if s.noBloom {
		engine.Renderer.SetBloom(0, 0)
		hint += "      B   Enable bloom"
	} else {
		hint += "      B   Disable bloom"
	}
	ink := mgl32.Vec4{0.86, 0.9, 1, 1}
	engine.UI.Begin()
	engine.UI.CenterLabel("Emission strength", 480, 72, 36, ink)
	for i, strength := range []float32{0, 0.4, 1} {
		x := float32(200 + 280*i)
		torch := engine.NewSprite(192, 288, x, 290, 10, s.flame.Frame(), nil)
		// The same frame coordinates sample both sheets. Only the flame emits.
		torch.SetEmission(&s.glow, strength)
		engine.Renderer.PushItem(torch)
		engine.UI.CenterLabel([]string{"Off", "40%", "100%"}[i], x, 462, 28, ink)
	}
	engine.UI.CenterLabel(hint, 480, 564, 24, ink)
	engine.UI.End()
}
