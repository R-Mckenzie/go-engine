package engine

import (
	"testing"
	"time"
)

func TestSpriteEffects(t *testing.T) {
	s := NewScene2D(nil)
	m := s.spawnSprite(Sprite{})
	m.FadeTo(0, time.Second)
	m.Flash(time.Second)
	m.Emit(20)
	s.Update(time.Second / 2)
	if m.Opacity() != 0.25 || m.flash.Value() != 0.25 || m.particles.Len() != 10 {
		t.Fatal("effects did not advance on a static sprite")
	}
	m.FadeTo(1, time.Second)
	s.Paused = true
	s.Update(time.Second)
	if m.Opacity() != 0.25 || m.particles.Len() != 10 {
		t.Fatal("pause or replacement changed effects")
	}
	s.Paused = false
	s.Update(time.Second / 2)
	if m.Opacity() != 0.8125 || m.flash.Value() != 0 {
		t.Fatal("incorrect resume")
	}
	m.CancelFade()
	m.Emit(0)
	s.Update(time.Second)
	if m.Opacity() != 0.8125 || m.particles.Len() != 0 {
		t.Fatal("cancel did not hold opacity or drain sparks")
	}
	m.Emit(50)
	for range 100 {
		m.Burst(10000)
	}
	if m.particles.Len() != MaxSparks {
		t.Fatal("particle budget")
	}
	m.Remove()
	if m.particles != nil || s.World.Len() != 0 {
		t.Fatal("removed sprite retained effects")
	}
	m = s.spawnSprite(Sprite{})
	m.Emit(60)
	s.Exit()
	if m.particles != nil {
		t.Fatal("emitter survived exit")
	}
}

func TestEnvironmentAndHitStop(t *testing.T) {
	s := NewScene2D(nil)
	target := Dusk()
	target.Exposure = 4
	s.TransitionTo(target, time.Second)
	s.Shake.Kick(3, time.Second)
	s.HitStop = time.Second / 2
	var inputs, ticks int
	s.OnInput = func() { inputs++ }
	s.OnUpdate = func(time.Duration) { ticks++ }
	s.Paused = true
	s.Update(time.Second)
	s.Paused = false
	s.Update(time.Second / 2)
	if s.Environment != Neutral() || s.Shake.amplitude.Value() != 3 || inputs != 2 || ticks != 0 {
		t.Fatal("pause or hit stop advanced simulation")
	}
	s.Update(time.Second / 2)
	if s.Environment.Exposure != 3.5 || s.Environment.Ambient == Neutral().Ambient || ticks != 1 {
		t.Fatal(s.Environment)
	}
	s.TransitionTo(Neutral(), time.Second)
	s.Update(time.Second / 2)
	if s.Environment.Exposure != 2.375 {
		t.Fatal("transition jumped")
	}
	s.CancelTransition()
	s.Shake.Cancel()
	s.Update(time.Second)
	if s.Environment.Exposure != 2.375 || s.Shake.View(s.Camera) != s.Camera {
		t.Fatal("cancel failed")
	}
	s.TransitionTo(target, 0)
	if s.Environment != target {
		t.Fatal("instant transition failed")
	}
}

func TestSparkViewport(t *testing.T) {
	oldW, oldH, oldRenderer := ScreenW, ScreenH, Renderer
	defer func() { ScreenW, ScreenH, Renderer = oldW, oldH, oldRenderer }()
	ScreenW, ScreenH = 100, 100
	r := &renderer{}
	Renderer = r
	var sparks Sparks
	sparks.Burst([2]float32{102, 50}, 1)
	sparks.Burst([2]float32{110, 50}, 1)
	sparks.Draw(Camera2D{}, [4]float32{1, 1, 1, 1})
	if len(r.uiBuffer) != 1 || len(r.uiBuffer[0].elements) != 6 {
		t.Fatal("expected one partially visible spark")
	}
	sparks.Draw(NewCamera2D(200, 0), [4]float32{1, 1, 1, 1})
	if len(r.uiBuffer) != 1 || sparks.Len() != 2 {
		t.Fatal("offscreen batch submitted or particles lost")
	}
	x := r.uiBuffer[0].vertices[0]
	sparks.Draw(NewCamera2D(50, 0), [4]float32{1, 1, 1, 1})
	if len(r.uiBuffer) != 2 || r.uiBuffer[0].vertices[0] != x || r.uiBuffer[1].vertices[0] != x-50 {
		t.Fatal("redraw overwrote previous batch")
	}
}
