package engine

import (
	"math"
	"testing"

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
