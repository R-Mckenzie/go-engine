package engine

import (
	"testing"

	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/go-gl/mathgl/mgl32"
)

func TestDisplayPicking(t *testing.T) {
	oldW, oldH := ScreenW, ScreenH
	defer func() { ScreenW, ScreenH = oldW, oldH }()
	ScreenW, ScreenH = 960, 640
	for _, tc := range []struct {
		name             string
		windowW, windowH int
		want             displayRect
	}{
		{"native", 960, 640, displayRect{0, 0, 960, 640, 960, 640}},
		{"odd bars", 1601, 901, displayRect{320, 130, 960, 640, 1601, 901}},
		{"high DPI", 1200, 800, displayRect{240, 160, 1920, 1280, 2400, 1600}},
		{"smaller", 640, 320, displayRect{80, 0, 480, 320, 640, 320}},
		{"narrow", 600, 600, displayRect{0, 100, 600, 400, 600, 600}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := tc.want
			d := fitDisplay(r.fbWidth, r.fbHeight, true)
			if d != r {
				t.Fatalf("got %+v, want %+v", d, r)
			}
			camera := NewCamera2D(64, 32)
			for _, zoom := range []float32{.5, 1, 1.5, 2, 4} {
				camera.SetZoom(zoom)
				world := mgl32.Vec2{232, 136}
				screen := camera.WorldToScreen(world)
				x := (float64(r.left) + float64(screen.X()/ScreenW)*float64(r.width)) * float64(tc.windowW) / float64(r.fbWidth)
				y := (float64(r.top) + float64(screen.Y()/ScreenH)*float64(r.height)) * float64(tc.windowH) / float64(r.fbHeight)
				pos, ok := d.pointer(x, y, tc.windowW, tc.windowH)
				if got := camera.ScreenToWorld(pos); !ok || got.Sub(world).Len() > .001 {
					t.Errorf("zoom %g picked %v, inside %v", zoom, got, ok)
				}
			}
		})
	}
	if d := fitDisplay(1601, 901, false); d != (displayRect{0, 0, 1601, 901, 1601, 901}) {
		t.Fatalf("default should stretch: %+v", d)
	}
}

func TestDisplayEdges(t *testing.T) {
	d := displayRect{10, 20, 100, 80, 121, 121}
	for _, tc := range []struct {
		x, y   float64
		inside bool
	}{
		{10, 20, true}, {109.9, 99.9, true}, {9.9, 20, false}, {10, 19.9, false}, {110, 20, false}, {10, 100, false},
	} {
		if _, ok := d.pointer(tc.x, tc.y, 121, 121); ok != tc.inside {
			t.Errorf("wrong bounds for %+v", tc)
		}
	}
	if _, ok := d.pointer(0, 0, 0, 0); ok {
		t.Fatal("empty window accepted input")
	}
	if _, ok := fitDisplay(0, 0, true).pointer(0, 0, 121, 121); ok {
		t.Fatal("empty framebuffer accepted input")
	}
}

func TestBarPressAndDragRelease(t *testing.T) {
	i := initInput()
	i.Bind("select", MouseLeft)
	var field string
	i.focused = &field
	i.mouseButton(glfw.MouseButtonLeft, glfw.Press, mgl32.Vec2{-10, 30}, false)
	if i.clicked || i.KeyOnce(MouseLeft) || i.ActionDown("select") || i.focused != &field {
		t.Fatal("bar press affected input")
	}
	pos := mgl32.Vec2{48, 30}
	i.mouseButton(glfw.MouseButtonLeft, glfw.Press, pos, true)
	i.mouseButton(glfw.MouseButtonLeft, glfw.Release, mgl32.Vec2{-10, 30}, false)
	if got, ok := i.MousePressPosition(MouseLeft); !ok || got != pos || !i.ActionOnce("select") || !i.ActionUp("select") || i.KeyDown(MouseLeft) {
		t.Fatal("lost press or stuck drag")
	}
}
