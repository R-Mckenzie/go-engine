package main

import (
	"fmt"
	"log"
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
)

func newCombat(game *engine.Game) engine.Scene {
	return combatScene(game, engine.Input.KeyOnce)
}

func combatScene(game *engine.Game, pressed func(int) bool) *engine.Scene2D {
	game.SetIntegerScaling(true)
	return engine.NewScene2D(func(s *engine.Scene2D) error {
		if err := s.LoadMap("res/test.tmx"); err != nil {
			return err
		}
		idleSheet := engine.Clip{FrameWidth: 32, FrameHeight: 32, FPS: 5}
		idle, err := s.LoadClip("res/hero_idle.png", idleSheet)
		if err != nil {
			return err
		}
		attack, err := s.LoadClip("res/hero_attack.png", engine.Clip{FrameWidth: 72, FrameHeight: 32, FPS: 10})
		if err != nil {
			return err
		}
		sound, err := game.SceneAssets.Sound("res/shot.mp3")
		if err != nil {
			return err
		}
		hero, err := s.AnimatedSprite("res/hero_idle.png", idleSheet)
		if err != nil {
			return err
		}
		guard, err := s.Sprite("res/guard.png")
		if err != nil {
			return err
		}
		hero.At(230, 100)
		guard.At(269, 100)
		hero.Play()
		s.Camera.SetZoom(4)
		s.Camera.Follow([2]float32{250, 100}, -1, -1)
		s.Environment = engine.Dusk()
		s.Light(engine.Lantern()).At(250, 100)

		motion, flashes := true, true
		var attacking, day bool
		hits := 0
		hero.OnFrame = func(i int) {
			if !attacking || i != 2 {
				return
			}
			hits++
			if err := sound.Play(1); err != nil {
				log.Print(err)
			}
			if motion {
				guard.Burst(14)
				s.Shake.Kick(4, 140*time.Millisecond)
				s.HitStop = 45 * time.Millisecond
			}
			if flashes {
				guard.Flash(120 * time.Millisecond)
			}
		}
		hero.OnComplete = func() {
			attacking = false
			hero.SetClip(idle)
			hero.Play()
		}
		s.OnInput = func() {
			if pressed(engine.KeyP) {
				s.Paused = !s.Paused
			}
			if pressed(engine.KeyM) {
				motion = !motion
				s.Shake.Cancel()
				guard.CancelSparks()
				s.HitStop = 0
			}
			if pressed(engine.KeyF) {
				flashes = !flashes
				guard.Flash(0)
			}
			if pressed(engine.KeyT) {
				day = !day
				target := engine.Dusk()
				if day {
					target = engine.Neutral()
				}
				s.TransitionTo(target, time.Second)
			}
		}
		s.OnUpdate = func(time.Duration) {
			if !attacking && pressed(engine.KeySpace) {
				attacking = true
				hero.SetClip(attack)
				hero.PlayOnce()
			}
		}
		s.OnHUD = func() {
			state := func(on bool) string {
				if on {
					return "on"
				}
				return "off"
			}
			title := fmt.Sprintf("Hits  %d", hits)
			if s.Paused {
				title = "Paused"
			}
			ink := engine.Hex(0xffe6ab).Vec4(1)
			panel := engine.Hex(0x11111e).Vec4(0.88)
			engine.UI.Rect(374, 32, 212, 56, panel)
			engine.UI.Rect(170, 508, 620, 104, panel)
			engine.UI.CenterLabel(title, 480, 60, 32, ink)
			engine.UI.CenterLabel("Space  Strike      P  Pause      T  Lighting", 480, 540, 26, ink)
			engine.UI.CenterLabel(fmt.Sprintf("M  Motion %s      F  Flash %s", state(motion), state(flashes)), 480, 580, 26, ink)
		}
		return nil
	})
}
