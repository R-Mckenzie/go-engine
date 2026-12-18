package engine

import (
	"testing"
	"time"
)

type probe struct {
	update func(time.Duration)
	draw   func()
}

func (p probe) Update(dt time.Duration) { p.update(dt) }
func (p probe) Draw()                   { p.draw() }

func TestWorldChangesBetweenPasses(t *testing.T) {
	var w World
	var trace string
	var second *EntityHandle
	first := w.Spawn(probe{
		update: func(dt time.Duration) {
			if dt != targetDelta {
				t.Fatal("wrong time step")
			}
			trace += "a"
			second.Remove()
			second.Remove()
			w.Spawn(probe{draw: func() { trace += "C" }})
			w.Spawn(probe{}).Remove()
			if w.Len() != 2 {
				t.Fatal("membership changed during update")
			}
		},
		draw: func() { trace += "A"; w.Spawn(probe{draw: func() { trace += "D" }}); second.Remove() },
	})
	second = w.Spawn(probe{update: func(time.Duration) { trace += "b" }})
	w.Update(targetDelta)
	w.Draw()
	first.Remove()
	w.Draw()
	if trace != "abACCD" || w.Len() != 2 {
		t.Fatalf("visits %q, count %d", trace, w.Len())
	}
}

type lifecycleScene struct {
	World
	enter, exit func()
}

func (s *lifecycleScene) Enter() { s.enter() }
func (s *lifecycleScene) Exit()  { s.exit() }

func TestSceneLifecycle(t *testing.T) {
	old := Input
	defer func() { Input = old }()
	Input = initInput()
	var g Game
	var trace string
	a := &lifecycleScene{enter: func() { trace += "A" }, exit: func() { trace += "a" }}
	b := &lifecycleScene{enter: func() {
		if Input.clicked || Input.KeyOnce(KeyE) || Input.focused != nil {
			t.Fatal("input leaked across scenes")
		}
		trace += "B"
	}, exit: func() { trace += "b" }}
	g.SetScene(a)
	g.applyScene()
	Input.clicked = true
	Input.keysOnce[KeyE] = true
	Input.focused = new(string)
	g.SetScene(a)
	g.SetScene(b)
	if trace != "A" {
		t.Fatal("switched during callback")
	}
	g.applyScene()
	g.exitScene()
	if trace != "AaBb" {
		t.Fatalf("hook order %q", trace)
	}
}
