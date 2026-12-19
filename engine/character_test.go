package engine

import (
	"math"
	"testing"
	"time"

	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/go-gl/mathgl/mgl32"
)

func characterOptions(t *testing.T, s *Scene2D) CharacterOptions {
	t.Helper()
	clip := Clip{FrameWidth: 32, FrameHeight: 32, FPS: 10}
	idle, err := s.LoadClip("idle.png", clip)
	if err != nil {
		t.Fatal(err)
	}
	run, err := s.LoadClip("grid.png", clip)
	if err != nil {
		t.Fatal(err)
	}
	return CharacterOptions{Idle: idle, Run: run, ColliderWidth: 6, ColliderHeight: 4, FootOffset: 8, Speed: 100}
}

func TestCharacterMovement(t *testing.T) {
	s := clipScene(t)
	opts := characterOptions(t, s)
	c, err := s.Character(opts)
	if err != nil {
		t.Fatal(err)
	}
	c.At(50, 50)
	c.Sprite.Scale = 2
	if c.Body.Bounds != NewCollider(6, 4, 50, 58) || s.World.Len() != 1 || !c.Sprite.IsPlaying() {
		t.Fatal("bad spawn")
	}
	for range 10 {
		c.Walk(mgl32.Vec2{-1, 1}, 100*time.Millisecond)
		s.Update(100 * time.Millisecond)
	}
	if got := c.Sprite.Position(); got != (mgl32.Vec2{-21, 121}) || !c.Sprite.FlipX || c.Sprite.FrameIndex() != 2 || c.Sprite.sprite.texture.image.id != opts.Run.sprite.texture.image.id {
		t.Fatal("diagonal movement or playback", got, c.Sprite.FrameIndex())
	}
	c.Walk(mgl32.Vec2{0, -1}, 100*time.Millisecond)
	if !c.Sprite.FlipX {
		t.Fatal("vertical movement changed facing")
	}
	c.Walk(mgl32.Vec2{}, targetDelta)
	if c.Sprite.sprite.texture.image.id != opts.Idle.sprite.texture.image.id || c.Sprite.FrameIndex() != 0 || !c.Sprite.IsPlaying() {
		t.Fatal("idle transition")
	}

	s.Map = &Tilemap{width: 10, height: 10, tileSize: 10}
	c.At(95, 50)
	m := c.Walk(mgl32.Vec2{1, 1}, 100*time.Millisecond)
	if !m.BlockedX || m.BlockedY || c.Sprite.Position() != (mgl32.Vec2{97, 57}) || c.Sprite.FlipX || !c.running {
		t.Fatal("wall slide", m, c.Sprite.Position())
	}
	for range 12 {
		c.Walk(mgl32.Vec2{1, 0}, time.Millisecond)
		if c.running {
			t.Fatal("run flickered against wall")
		}
	}
	c.At(50, 50)
	for range 10 {
		c.Walk(mgl32.Vec2{1, 0}, time.Millisecond)
		if !c.running {
			t.Fatal("idle flickered during slow movement")
		}
	}
	if c.Sprite.Position().X() != 51 {
		t.Fatal("lost fractional movement")
	}
}

func TestMoveActions(t *testing.T) {
	old := Input
	defer func() { Input = old }()
	Input = initInput()
	a := MoveActions{Left: "west", Right: "east", Up: "north", Down: "south"}
	Input.Bind(a.Left, KeyA, PadLeft)
	Input.Bind(a.Right, KeyD, PadRight)
	Input.Bind(a.Up, KeyW, PadUp)
	Input.Bind(a.Down, KeyS, PadDown)
	Input.event(KeyD, glfw.Press)
	Input.event(KeyW, glfw.Press)
	want := a.Direction()
	if want != (mgl32.Vec2{1, -1}) {
		t.Fatal("keyboard", want)
	}
	Input.loseFocus()
	var pad glfw.GamepadState
	pad.Axes[glfw.AxisLeftX] = 1
	pad.Axes[glfw.AxisLeftY] = -1
	Input.updateGamepad(&pad)
	if a.Direction() != want {
		t.Fatal("stick", a.Direction())
	}
	Input.event(KeyA, glfw.Press)
	Input.event(KeyS, glfw.Press)
	if a.Direction() != (mgl32.Vec2{}) {
		t.Fatal("opposites did not cancel")
	}
}

func TestCharacterValidation(t *testing.T) {
	s := clipScene(t)
	opts := characterOptions(t, s)
	other := characterOptions(t, clipScene(t))
	for _, change := range []func(*CharacterOptions){
		func(o *CharacterOptions) { o.Idle = nil },
		func(o *CharacterOptions) { o.Run = other.Run },
		func(o *CharacterOptions) { o.Speed = float32(math.NaN()) },
		func(o *CharacterOptions) { o.Speed = 0 },
		func(o *CharacterOptions) { o.ColliderWidth = -1 },
		func(o *CharacterOptions) { o.ColliderHeight = 0 },
	} {
		bad := opts
		change(&bad)
		if _, err := s.Character(bad); err == nil || s.World.Len() != 0 {
			t.Fatal("accepted invalid character", bad)
		}
	}
}
