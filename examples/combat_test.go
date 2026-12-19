package main

import (
	"os"
	"testing"
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
)

type combatReplay struct {
	*engine.Scene2D
	t   *testing.T
	key int
}

func (r *combatReplay) Update(time.Duration) {
	r.key = engine.KeySpace
	r.Scene2D.Update(199 * time.Millisecond)
	if r.HitStop != 0 {
		r.t.Error("early impact")
	}
	r.key = 0
	r.Scene2D.Update(time.Millisecond)
	if r.HitStop == 0 || r.Shake.View(r.Camera) == r.Camera {
		r.t.Error("missing impact")
	}
	r.key = engine.KeyP
	r.Scene2D.Update(time.Second)
	if !r.Paused || r.HitStop == 0 {
		r.t.Error("pause during hit stop failed")
	}
	r.key = engine.KeyM
	r.Scene2D.Update(time.Second)
	if r.HitStop != 0 || r.Shake.View(r.Camera) != r.Camera {
		r.t.Error("motion toggle failed while paused")
	}
}

func TestCombatGPU(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL and audio")
	}
	game := engine.CreateGameFS(960, 640, os.DirFS(".."))
	r := &combatReplay{t: t}
	r.Scene2D = combatScene(game, func(k int) bool { return k == r.key })
	game.SetScene(r)
	if _, err := game.RunSnapshot(); err != nil {
		t.Fatal(err)
	}
}
