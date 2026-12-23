package main

import (
	"image"
	"image/color"
	"os"
	"testing"
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
	"github.com/go-gl/glfw/v3.3/glfw"
)

func TestPresentationGPU(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL")
	}
	game := engine.CreateGame(320, 200)
	game.SetIntegerScaling(true)
	win := glfw.GetCurrentContext()
	win.SetSize(801, 501)
	// Window managers may deliver the new framebuffer size asynchronously.
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); {
		glfw.WaitEventsTimeout(.01)
		if w, h := win.GetSize(); w == 801 && h == 501 {
			break
		}
	}
	// Mesa's software driver keeps the old back buffer until the next swap,
	// leaving everything outside the previous size undrawn.
	win.SwapBuffers()
	game.SetScene(engine.NewScene2D(func(s *engine.Scene2D) error {
		s.OnHUD = func() {
			// Deliberately extend past the image to check clipping on all sides.
			engine.UI.Rect(-100, -100, 520, 400, [4]float32{1, 0, 0, 1})
		}
		return nil
	}))
	frame, err := game.RunSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	w, h := frame.Bounds().Dx(), frame.Bounds().Dy()
	scale := min(w/320, h/200)
	if scale < 1 || (w == 320*scale && h == 200*scale) {
		t.Skipf("window manager did not provide a larger letterboxed framebuffer (%dx%d)", w, h)
	}
	left, top := (w-320*scale)/2, (h-200*scale)/2
	content := image.Rect(left, top, left+320*scale, top+200*scale)
	for y := range h {
		for x := range w {
			want := color.RGBA{A: 255}
			if image.Pt(x, y).In(content) {
				want.R = 255
			}
			if got := frame.RGBAAt(x, y); got != want {
				t.Fatalf("pixel (%d,%d) in %dx%d, content %v: got %v, want %v", x, y, w, h, content, got, want)
			}
		}
	}
}
