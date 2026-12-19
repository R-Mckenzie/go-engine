package main

import (
	"image"
	"os"
	"testing"
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
)

type combatReplay struct {
	*engine.Scene2D
	t     *testing.T
	key   int
	stage string
}

func (r *combatReplay) Update(time.Duration) {
	if r.stage == "idle" {
		return
	}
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
	if r.stage == "impact" {
		return
	}
	r.key = engine.KeyP
	r.Scene2D.Update(0)
	if r.stage == "day" {
		r.key = engine.KeyT
	} else {
		r.key = 0
	}
	r.Scene2D.Update(200 * time.Millisecond)
	if r.stage == "day" {
		r.key = 0
		r.Scene2D.Update(800 * time.Millisecond)
		if r.Environment != engine.Neutral() {
			r.t.Error("lighting transition did not finish")
		}
	}
}

func TestCombatGPU(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL and audio")
	}
	snapshot := func(stage string) *image.RGBA {
		game := engine.CreateGameFS(960, 640, os.DirFS(".."))
		r := &combatReplay{t: t, stage: stage}
		r.Scene2D = combatScene(game, func(k int) bool { return k == r.key })
		game.SetScene(r)
		img, err := game.RunSnapshot()
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	idle, impact, done, day := snapshot("idle"), snapshot("impact"), snapshot("done"), snapshot("day")
	// Sample logical pixels, including on high-DPI displays.
	sample := func(img *image.RGBA, x, y int) int {
		p := img.RGBAAt(x*img.Rect.Dx()/960, y*img.Rect.Dy()/640)
		return int(p.R) + int(p.G) + int(p.B)
	}
	var flash, brighter int
	for y := 260; y < 380; y++ {
		for x := 340; x < 460; x++ {
			if sample(idle, x, y) != sample(done, x, y) {
				t.Fatal("attack did not return to idle frame zero")
			}
			if sample(impact, x+156, y) > sample(done, x+156, y)+75 {
				flash++
			}
			if sample(day, x-300, y) > sample(done, x-300, y)+20 {
				brighter++
			}
		}
	}
	if flash < 100 || brighter < 100 {
		t.Fatalf("visible pixels: flash %d, daylight %d", flash, brighter)
	}
}
