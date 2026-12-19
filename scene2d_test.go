package main

import (
	"bytes"
	"io/fs"
	"os"
	"testing"
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
)

const width, height = 960, 640

// Exercise the public API from outside the engine package.
func TestScene2DFilesystems(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL")
	}
	render := func(files fs.FS, opts engine.MaterialOptions, lit bool) []byte {
		setup := func(s *engine.Scene2D) error {
			if err := s.LoadMapWithMaterial("res/test.tmx", opts); err != nil {
				return err
			}
			if !lit {
				// Compare the atlas samples before bloom spreads emission to neighbours.
				s.Bloom = engine.BloomSettings{}
				if opts.Emission != "" {
					s.Environment = engine.Environment{Exposure: 2}
				}
				return nil
			}
			start, err := s.Map.Objects.SpawnPoint("start")
			if err != nil {
				return err
			}
			hero, err := s.AnimatedSprite("res/hero_idle.png", engine.Clip{FrameWidth: 32, FrameHeight: 32, FPS: 5})
			if err != nil {
				return err
			}
			hero.Play()
			hero.At(float32(start.X), float32(start.Y))
			s.Environment = engine.Environment{Exposure: 2}
			s.Lights = []engine.Light{engine.NewLight(480, 320, 70, 1, 1, 1, 1, 0.5, 0.2, 4)}
			return nil
		}

		game := engine.CreateGameFS(width, height, files)
		game.SetScene(engine.NewScene2D(setup))
		frame, err := game.RunSnapshot()
		if err != nil {
			t.Fatal(err)
		}
		if game.SceneAssets.Len() != 0 {
			t.Fatal("scene assets still cached")
		}
		return frame.Pix
	}
	auto := engine.MaterialOptions{}
	disk, embedded := render(os.DirFS("."), auto, true), render(gameFiles, auto, true)
	if !bytes.Equal(disk, embedded) {
		t.Fatal("embedded hall differs from disk")
	}
	flat := render(gameFiles, engine.MaterialOptions{NoDiscovery: true}, true)
	if bytes.Equal(flat, embedded) {
		t.Fatal("normal atlas had no effect under a point light")
	}
	glow := render(gameFiles, engine.MaterialOptions{Emission: "res/atlas.png"}, false)
	neutral := render(gameFiles, auto, false)
	// Using the diffuse atlas as emission must reproduce the fully lit floor.
	if !bytes.Equal(glow, neutral) {
		t.Fatal("tile emission does not match diffuse UVs")
	}
}

func TestLightingPresetsGPU(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL")
	}
	render := func(preset engine.PointLight) []byte {
		game := engine.CreateGameFS(width, height, gameFiles)
		game.SetScene(engine.NewScene2D(func(s *engine.Scene2D) error {
			if err := s.LoadMap("res/test.tmx"); err != nil {
				return err
			}
			hero, err := s.AnimatedSprite("res/hero_idle.png", engine.Clip{FrameWidth: 32, FrameHeight: 32, FPS: 5})
			if err != nil {
				return err
			}
			hero.Play()
			hero.At(250, 100)
			s.Environment = engine.Dusk()
			lamp := s.Light(preset)
			lamp.AttachTo(hero)
			lamp.Offset(12, -8)
			return nil
		}))
		frame, err := game.RunSnapshot()
		if err != nil {
			t.Fatal(err)
		}
		return frame.Pix
	}
	ambient := render(engine.PointLight{})
	lantern := render(engine.Lantern())
	torch := render(engine.Torch())
	if bytes.Equal(ambient, lantern) || bytes.Equal(ambient, torch) || bytes.Equal(lantern, torch) {
		t.Fatal("expected distinct ambient, lantern and torch frames")
	}
	if !bytes.Equal(torch, render(engine.Torch())) {
		t.Fatal("torch is not deterministic on the first tick")
	}
}

func TestHeroClipsGPU(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL")
	}
	game := engine.CreateGameFS(width, height, gameFiles)
	var strikes, completions int
	game.SetScene(engine.NewScene2D(func(s *engine.Scene2D) error {
		idle := engine.Clip{FrameWidth: 32, FrameHeight: 32, FPS: 5}
		hero, err := s.AnimatedSprite("res/hero_idle.png", idle)
		if err != nil {
			return err
		}
		rest, err := s.LoadClip("res/hero_idle.png", idle)
		if err != nil {
			return err
		}
		attack, err := s.LoadClip("res/hero_attack.png", engine.Clip{
			FrameWidth: 72, FrameHeight: 32, FPS: 10,
		})
		if err != nil {
			return err
		}
		hero.At(250, 100)
		hero.SetClip(attack)
		hero.OnFrame = func(index int) {
			if index == 2 {
				strikes++
			}
		}
		hero.OnComplete = func() {
			completions++
			hero.SetClip(rest)
			hero.Play()
		}
		hero.PlayOnce()
		// Cross all four attack frames before the first render.
		s.Update(500 * time.Millisecond)
		if !hero.IsPlaying() || hero.FrameIndex() != 0 {
			t.Error("expected idle to start at frame zero")
		}
		return nil
	}))
	if _, err := game.RunSnapshot(); err != nil {
		t.Fatal(err)
	}
	if strikes != 1 || completions != 1 {
		t.Fatalf("got %d strikes, %d completions", strikes, completions)
	}
}

// Replay a short walk at a fixed speed without requiring a connected gamepad.
func TestCharacterGPU(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL")
	}
	game := engine.CreateGameFS(width, height, gameFiles)
	game.SetIntegerScaling(true)
	var ticks, draws int
	game.SetScene(engine.NewScene2D(func(s *engine.Scene2D) error {
		if err := s.LoadMap("res/test.tmx"); err != nil {
			return err
		}
		start, err := s.Map.Objects.SpawnPoint("start")
		if err != nil {
			return err
		}
		idle, err := s.LoadClip("res/hero_idle.png", engine.Clip{FrameWidth: 32, FrameHeight: 32, FPS: 5})
		if err != nil {
			return err
		}
		run, err := s.LoadClip("res/hero_run.png", engine.Clip{FrameWidth: 32, FrameHeight: 32, FPS: 8})
		if err != nil {
			return err
		}
		hero, err := s.Character(engine.CharacterOptions{Idle: idle, Run: run, ColliderWidth: 14, ColliderHeight: 8, FootOffset: 10, Speed: 120})
		if err != nil {
			return err
		}
		hero.At(start.X, start.Y)
		s.Light(engine.Lantern()).AttachTo(hero.Sprite)
		s.Camera.SetZoom(2)
		s.Camera.PixelSnap = true
		s.Track(hero.Sprite, 90*time.Millisecond)
		initial := s.Camera.X
		s.OnUpdate = func(dt time.Duration) {
			ticks++
			if ticks <= 30 {
				hero.Walk([2]float32{1, 0}, dt)
				return
			}
			if got := hero.Sprite.Position().X(); got != float32(start.X+60) || hero.Sprite.FrameIndex() != 3 {
				t.Errorf("after walk: x=%v frame=%d", got, hero.Sprite.FrameIndex())
			}
			if s.Camera.X <= initial || s.Camera.X >= initial+60 {
				t.Errorf("expected smooth tracking, x=%v", s.Camera.X)
			}
			hero.Walk([2]float32{}, dt)
			if hero.Sprite.FrameIndex() != 0 {
				t.Error("did not return to idle")
			}
			game.Quit()
		}
		s.OnHUD = func() {
			draws++
			point := hero.Sprite.Position()
			screen := s.Camera.WorldToScreen(point)
			if float32(int(screen.X())) != screen.X() || s.Camera.ScreenToWorld(screen) != point {
				t.Errorf("unsnapped or inconsistent position %v -> %v", point, screen)
			}
		}
		return nil
	}))
	if err := game.RunE(); err != nil {
		t.Fatal(err)
	}
	if ticks != 31 || draws == 0 || game.SceneAssets.Len() != 0 {
		t.Fatalf("ticks=%d draws=%d assets=%d", ticks, draws, game.SceneAssets.Len())
	}
}

func TestSpriteEffectsGPU(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL")
	}
	game := engine.CreateGameFS(960, 640, gameFiles)
	game.SetScene(engine.NewScene2D(func(s *engine.Scene2D) error {
		for i := range 3 {
			m, err := s.Sprite("res/guard.png")
			if err != nil {
				return err
			}
			m.At(float32(160+320*i), 320)
			m.Scale = 4
			switch i {
			case 1:
				m.Flash(time.Second)
			case 2:
				m.FadeTo(0, 0)
			}
		}
		return nil
	}))
	img, err := game.RunSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	brightness := func(i int) int {
		c := img.RGBAAt(img.Bounds().Dx()*(1+2*i)/6, img.Bounds().Dy()/2)
		return int(c.R) + int(c.G) + int(c.B)
	}
	if brightness(0) == 0 || brightness(1) <= brightness(0) || brightness(2) != 0 {
		t.Fatalf("normal, flashing and hidden centre brightness: %d %d %d", brightness(0), brightness(1), brightness(2))
	}
}
