package engine

import (
	"math"
	"testing"
	"time"

	"github.com/go-gl/mathgl/mgl32"
)

func TestCameraFollow(t *testing.T) {
	oldW, oldH := ScreenW, ScreenH
	defer func() { ScreenW, ScreenH = oldW, oldH }()
	ScreenW, ScreenH = 960, 640
	var c Camera2D
	for _, tc := range []struct {
		target mgl32.Vec2
		w, h   int
		zoom   float32
		origin mgl32.Vec2
	}{
		{mgl32.Vec2{500, 200}, 1920, 1280, 1, mgl32.Vec2{20, 0}},
		{mgl32.Vec2{-50, -40}, 1920, 1280, 2, mgl32.Vec2{0, 0}},
		{mgl32.Vec2{1920, 1280}, 1920, 1280, 2, mgl32.Vec2{1440, 960}},
		{mgl32.Vec2{400, 300}, 960, 640, 0.5, mgl32.Vec2{-480, -320}},
		{mgl32.Vec2{700, 350}, 1920, 301, 1, mgl32.Vec2{220, -169.5}},
		{mgl32.Vec2{800, 600}, 1920, 1280, 0.5, mgl32.Vec2{}},
	} {
		c.SetZoom(tc.zoom)
		c.Follow(tc.target, tc.w, tc.h)
		if got := c.ScreenToWorld(mgl32.Vec2{}); got != tc.origin {
			t.Errorf("follow %+v: origin %v", tc, got)
		}
	}
}

func TestCameraCoordinates(t *testing.T) {
	var c Camera2D
	if c.Zoom() != 1 || c.ViewMatrix() != mgl32.Translate3D(0, 0, -10) {
		t.Fatal("unexpected zero camera")
	}
	c.SetPos(100, -20)
	c.SetZoom(1.5)
	for _, z := range []float32{0, -1, float32(math.NaN()), float32(math.Inf(1))} {
		c.SetZoom(z)
	}
	world := mgl32.Vec2{130, 60}
	screen := mgl32.Vec2{45, 120}
	if c.WorldToScreen(world) != screen || c.ScreenToWorld(screen) != world {
		t.Fatal("incorrect camera conversion")
	}
	if got := c.ViewMatrix().Mul4x1(mgl32.Vec4{130, 60, 5, 1}); got != (mgl32.Vec4{45, 120, -5, 1}) {
		t.Fatalf("view disagrees with UI or scales depth: %v", got)
	}
}

func TestCameraSmoothTracking(t *testing.T) {
	oldW, oldH := ScreenW, ScreenH
	defer func() { ScreenW, ScreenH = oldW, oldH }()
	ScreenW, ScreenH = 200, 100
	s := NewScene2D(nil)
	s.Map = &Tilemap{width: 40, height: 4, tileSize: 10}
	hero := s.spawnSprite(Sprite{})
	hero.At(150, 0)
	s.Track(hero, time.Second)
	if s.Camera.X != 50 || s.Camera.Y != -30 {
		t.Fatal("initial view", s.Camera)
	}
	s.AfterUpdate = func() { hero.At(1000, 1000) }
	s.Update(time.Second)
	if s.Camera.X != 125 || s.Camera.Y != -30 {
		t.Fatal("expected halfway to bounded goal", s.Camera)
	}
	split := NewCamera2D(50, 0)
	for range 2 {
		split.FollowSmooth(hero.Position(), 400, 40, time.Second/2, time.Second)
	}
	if abs32(split.X-s.Camera.X) > .001 || split.Y != s.Camera.Y {
		t.Fatal("step-dependent smoothing", split)
	}
	s.Paused = true
	s.Update(time.Second)
	if s.Camera.X != 125 {
		t.Fatal("paused camera moved")
	}
	s.Paused = false
	s.Camera.SetZoom(.5)
	s.Update(targetDelta)
	if s.Camera.X != 0 || s.Camera.Y != -80 {
		t.Fatal("zoom escaped bounds", s.Camera)
	}
	s.Map = nil
	s.Track(hero, 0)
	if s.Camera.X != 800 || s.Camera.Y != 900 {
		t.Fatal("unbounded tracking", s.Camera)
	}
	hero.Remove()
	s.AfterUpdate = nil
	hero.At(0, 0)
	s.Update(targetDelta)
	if s.cameraTarget != nil || s.Camera.X != 800 {
		t.Fatal("removed target still followed")
	}
}

func TestPixelSnapProjection(t *testing.T) {
	oldW, oldH := ScreenW, ScreenH
	defer func() { ScreenW, ScreenH = oldW, oldH }()
	ScreenW, ScreenH = 960, 640
	for _, z := range []float32{.5, 1, 1.5, 2, 3} {
		c := Camera2D{X: 10.35, Y: -4.73, PixelSnap: true}
		c.SetZoom(z)
		before := c
		matrix := c.ViewMatrix()
		if matrix[12] != -float32(math.Round(float64(c.X*z))) || matrix[13] != -float32(math.Round(float64(c.Y*z))) {
			t.Fatal("unsnapped translation", matrix)
		}
		world := mgl32.Vec2{25.5, 32}
		screen := c.WorldToScreen(world)
		if got := matrix.Mul4x1(mgl32.Vec4{world.X(), world.Y(), 0, 1}); got.Vec2() != screen || c.ScreenToWorld(screen).Sub(world).Len() > .001 {
			t.Fatal("picking disagrees with rendering", z, got, screen)
		}
		v := cameraBounds(&c)
		if (mgl32.Vec2{v.left, v.top}) != c.ScreenToWorld(mgl32.Vec2{}) || (mgl32.Vec2{v.right, v.bottom}) != c.ScreenToWorld(mgl32.Vec2{ScreenW, ScreenH}) || before != c {
			t.Fatal("bounds or simulation changed", v, c)
		}
	}
}
