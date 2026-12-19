package engine

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/go-gl/mathgl/mgl32"
)

func clipScene(t *testing.T) *Scene2D {
	t.Helper()
	a := NewAssets(fstest.MapFS{})
	a.images["idle.png"] = Image{id: 1, width: 128, height: 32}
	a.images["attack.png"] = Image{id: 2, width: 288, height: 32}
	a.images["grid.png"] = Image{id: 3, width: 64, height: 64}
	s := NewScene2D(nil)
	if err := s.enter(a); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Exit)
	return s
}

func TestClipValidation(t *testing.T) {
	s := clipScene(t)
	for _, tc := range []struct {
		w, h, n, fps int
		field        string
	}{
		{0, 32, 0, 5, "FrameWidth"}, {32, -1, 0, 5, "FrameHeight"},
		{30, 32, 0, 5, "FrameWidth"}, {32, 24, 0, 5, "FrameHeight"},
		{32, 32, -1, 5, "Frames"}, {32, 32, 5, 5, "Frames"},
		{32, 32, 0, 0, "FPS"}, {32, 32, 0, 1000000001, "FPS"},
	} {
		_, err := s.AnimatedSprite("idle.png", Clip{FrameWidth: tc.w, FrameHeight: tc.h, Frames: tc.n, FPS: tc.fps})
		if err == nil || !strings.Contains(err.Error(), "idle.png") || !strings.Contains(err.Error(), tc.field) {
			t.Errorf("%+v: %v", tc, err)
		}
	}
	if s.World.Len() != 0 || len(s.clips) != 0 {
		t.Fatal("registered invalid clip")
	}
}

func TestSharedClipIndependentPlayback(t *testing.T) {
	s := clipScene(t)
	clip := Clip{FrameWidth: 32, FrameHeight: 32, FPS: 10, Frames: 3}
	a, err := s.AnimatedSprite("grid.png", clip)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.AnimatedSprite("grid.png", clip)
	if err != nil {
		t.Fatal(err)
	}
	if s.World.Len() != 2 || &a.animation.textures[0] != &b.animation.textures[0] {
		t.Fatal("expected two actors sharing frames")
	}
	var events []int
	a.OnFrame = func(i int) { events = append(events, i) }
	a.Play()
	s.Update(250 * time.Millisecond)
	if a.sprite.texture.texCoords != (mgl32.Vec4{0, 0.5, 0.5, 1}) || b.FrameIndex() != 0 {
		t.Fatal("wrong row or shared playback")
	}
	b.Play()
	s.Paused = true
	s.Update(time.Second)
	s.Paused = false
	s.Update(450 * time.Millisecond)
	if !slices.Equal(events, []int{1, 2, 0, 1, 2, 0, 1}) || b.FrameIndex() != 1 {
		t.Fatal(events, b.FrameIndex())
	}
	b.Stop()
	s.Update(100 * time.Millisecond)
	if a.FrameIndex() != 2 || b.FrameIndex() != 1 {
		t.Fatal("stopping one actor changed another")
	}
}

func TestAttackEventsAndAnchor(t *testing.T) {
	s := clipScene(t)
	hero, err := s.AnimatedSprite("idle.png", Clip{FrameWidth: 32, FrameHeight: 32, FPS: 5})
	if err != nil {
		t.Fatal(err)
	}
	hero.At(80, 90)
	hero.Scale = 2
	hero.FlipX = true
	hero.Play()
	s.Update(800 * time.Millisecond)
	if hero.FrameIndex() != 0 || hero.animation.frames != 4 {
		t.Fatal("idle inference")
	}
	attack, err := s.LoadClip("attack.png", Clip{FrameWidth: 72, FrameHeight: 32, FPS: 10})
	if err != nil {
		t.Fatal(err)
	}
	hero.SetClip(attack)
	var events []int
	hero.OnFrame = func(i int) {
		if hero.FrameIndex() != i || hero.sprite.texture != attack.animation.textures[i] {
			t.Fatal("callback before frame selection")
		}
		events = append(events, i)
	}
	hero.OnComplete = func() { events = append(events, -1) }
	hero.PlayOnce()
	s.Update(350 * time.Millisecond)
	old := Renderer
	defer func() { Renderer = old }()
	r := &renderer{}
	Renderer = r
	s.World.Draw()
	s.World.Draw()
	if !slices.Equal(events, []int{1, 2, 3}) || len(r.renderBuffer) != 2 {
		t.Fatal(events)
	}
	for _, item := range r.renderBuffer {
		if item.width != 144 || item.height != 64 || item.model[12] != 80 || item.model[13] != 90 || item.uv != (mgl32.Vec4{1, .75, 0, 1}) {
			t.Fatal("incorrect anchor or mirrored frame", item)
		}
	}
	s.Update(50 * time.Millisecond)
	s.Update(time.Second)
	if hero.IsPlaying() || hero.FrameIndex() != 3 || !slices.Equal(events, []int{1, 2, 3, -1}) {
		t.Fatal(events)
	}
	hero.Restart()
	if hero.FrameIndex() != 0 || !hero.IsPlaying() {
		t.Fatal("restart failed")
	}
	s.Update(time.Second)
	if !slices.Equal(events, []int{1, 2, 3, -1, 1, 2, 3, -1}) {
		t.Fatal(events)
	}
}

func TestClipInterruption(t *testing.T) {
	s := clipScene(t)
	hero, err := s.AnimatedSprite("attack.png", Clip{FrameWidth: 72, FrameHeight: 32, FPS: 10})
	if err != nil {
		t.Fatal(err)
	}
	idle, err := s.LoadClip("idle.png", Clip{FrameWidth: 32, FrameHeight: 32, FPS: 5})
	if err != nil {
		t.Fatal(err)
	}
	hero.OnComplete = func() { t.Fatal("interrupted playback completed") }
	var events []int
	hero.OnFrame = func(i int) {
		events = append(events, i)
		if i == 2 {
			hero.SetClip(idle)
			hero.Play()
		}
	}
	hero.PlayOnce()
	s.Update(time.Second)
	if !slices.Equal(events, []int{1, 2}) || hero.FrameIndex() != 0 || hero.sprite.Width != 32 || !hero.IsPlaying() {
		t.Fatal("new clip consumed old tick", events)
	}
	hero.OnFrame = func(i int) { events = append(events, i); hero.Remove() }
	s.Update(time.Second)
	if !slices.Equal(events, []int{1, 2, 1}) || s.World.Len() != 0 || hero.OnFrame != nil {
		t.Fatal("removal did not interrupt", events)
	}
}

func TestCallerOwnedClip(t *testing.T) {
	s := clipScene(t)
	clip, err := s.assets.LoadClip("attack.png", Clip{FrameWidth: 72, FrameHeight: 32, FPS: 10})
	if err != nil {
		t.Fatal(err)
	}
	a, b := clip.NewSprite(), clip.NewSprite()
	a.PlayOnce()
	b.PlayOnce()
	s.Update(time.Second)
	if s.World.Len() != 0 || a.FrameIndex() != 0 {
		t.Fatal("caller-owned sprite advanced with the scene")
	}
	var events []int
	a.OnFrame = func(i int) {
		events = append(events, i)
		if i == 2 {
			a.Remove()
		}
	}
	a.Update(time.Second)
	if !slices.Equal(events, []int{1, 2}) || a.IsPlaying() || b.FrameIndex() != 0 || !b.IsPlaying() {
		t.Fatal("interrupted playback affected another actor", events)
	}
}
