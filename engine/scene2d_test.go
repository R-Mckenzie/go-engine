package engine

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/go-gl/mathgl/mgl32"
)

type sceneRecorder struct {
	Renderer2D
	trace string
}

func (r *sceneRecorder) BeginScene(Camera, mgl32.Vec3, float32) { r.trace += "B" }
func (r *sceneRecorder) PushItem(renderable)                    { r.trace += "M" }
func (r *sceneRecorder) PushLight(Light)                        { r.trace += "L" }
func (r *sceneRecorder) beginUI()                               { r.trace += "U" }

func TestScene2DPasses(t *testing.T) {
	oldRenderer, oldUI := Renderer, UI
	defer func() { Renderer, UI = oldRenderer, oldUI }()
	r := &sceneRecorder{}
	Renderer, UI = r, &UIContext{}
	s := NewScene2D(nil)
	s.Update(targetDelta)
	s.Draw()
	if r.trace != "BU" {
		t.Fatal(r.trace)
	}
	r.trace = ""
	a := waveAnimation(0, targetDelta, 1)
	s.Map = &Tilemap{animatedTiles: map[int]*tileAnimation{0: a}}
	s.Lights = []Light{{}}
	s.OnInput = func() { r.trace += "i" }
	s.OnUpdate = func(time.Duration) { r.trace += "g" }
	s.World.Spawn(probe{update: func(time.Duration) { r.trace += "w" }, draw: func() { r.trace += "D" }})
	s.AfterUpdate = func() { r.trace += "f" }
	s.OnHUD = func() { r.trace += "H" }
	s.Update(targetDelta)
	s.Update(targetDelta)
	s.Draw()
	s.Draw()
	s.Paused = true
	s.Update(targetDelta)
	s.Draw()
	if r.trace != "igwfigwfBMDLUHBMDLUHiBMDLUH" || a.index != 2 {
		t.Fatalf("passes %q, frame %d", r.trace, a.index)
	}
}

func TestScene2DReentry(t *testing.T) {
	old := Input
	defer func() { Input = old }()
	Input = initInput()
	var g Game
	var handle *EntityHandle
	var room *Tilemap
	entries := 0
	failure := errors.New("setup failed")
	scene := NewScene2D(func(s *Scene2D) error {
		entries++
		if s.World.Len() != 0 || s.Map != nil || s.Paused || s.OnHUD != nil || s.Environment != Neutral() {
			t.Fatal("state leaked across entries")
		}
		if entries > 1 && (!room.closed || handle.world != nil || handle.entity != nil) {
			t.Fatal("old entry still active")
		}
		s.Paused = true
		s.OnHUD = func() {}
		handle = s.World.Spawn(probe{})
		room = &Tilemap{}
		s.Map = room
		if entries == 2 {
			return failure
		}
		return nil
	})
	for i := 1; i <= 3; i++ {
		g.SetScene(scene)
		err := g.applyScene()
		if i == 2 {
			if !errors.Is(err, failure) || g.scene != nil || !room.closed || scene.OnHUD != nil {
				t.Fatalf("incomplete rollback: %v", err)
			}
		} else if err != nil || g.scene != scene {
			t.Fatalf("entry %d: %v", i, err)
		}
	}
	g.exitScene()
}

func TestScene2DGPU(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL")
	}
	game := CreateGameFS(960, 640, os.DirFS(".."))
	failure := errors.New("after map load")
	var room *Tilemap
	var drew bool
	scene := NewScene2D(func(s *Scene2D) error {
		if err := s.LoadMap("res/test.tmx"); err != nil {
			return err
		}
		room = s.Map
		s.OnHUD = func() { drew = true }
		return failure
	})
	game.SetScene(scene)
	if err := game.RunE(); !errors.Is(err, failure) {
		t.Fatalf("setup: %v", err)
	}
	if drew || !room.closed || scene.Map != nil || game.SceneAssets.Len() != 0 || game.Assets.Len() != 0 {
		t.Fatal("failed scene rendered or retained resources")
	}
}
