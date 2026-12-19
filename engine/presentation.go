package engine

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
)

// SetIntegerScaling centers the logical screen at the largest whole-number
// scale that fits the framebuffer, with black bars and nearest filtering.
// Call on an open game with positive logical dimensions.
// Smaller framebuffers use fractional fit. Disable to stretch to fill (default).
func (g *Game) SetIntegerScaling(enabled bool) {
	g.window.integerScaling = enabled
}

// displayRect uses framebuffer pixels measured from the top left, like a cursor.
type displayRect struct {
	left, top, width, height int
	fbWidth, fbHeight        int
}

func (w *window) display() displayRect {
	fw, fh := w.win.GetFramebufferSize()
	return fitDisplay(fw, fh, w.integerScaling)
}

func fitDisplay(fw, fh int, integer bool) displayRect {
	d := displayRect{width: fw, height: fh, fbWidth: fw, fbHeight: fh}
	if !integer || fw <= 0 || fh <= 0 {
		return d
	}
	sw, sh := float64(ScreenW), float64(ScreenH)
	scale := min(float64(fw)/sw, float64(fh)/sh)
	if scale >= 1 {
		scale = math.Floor(scale)
	}
	d.width = max(1, int(math.Round(sw*scale)))
	d.height = max(1, int(math.Round(sh*scale)))
	d.left, d.top = (fw-d.width)/2, (fh-d.height)/2
	return d
}

// GLFW reports cursor coordinates in window units, which may differ from
// framebuffer pixels on either axis. Leave positions in the bars unclamped.
func (d displayRect) pointer(x, y float64, windowW, windowH int) (mgl32.Vec2, bool) {
	if windowW <= 0 || windowH <= 0 || d.width <= 0 || d.height <= 0 {
		return mgl32.Vec2{-1, -1}, false
	}
	u := (x*float64(d.fbWidth)/float64(windowW) - float64(d.left)) / float64(d.width)
	v := (y*float64(d.fbHeight)/float64(windowH) - float64(d.top)) / float64(d.height)
	return mgl32.Vec2{float32(u) * ScreenW, float32(v) * ScreenH}, u >= 0 && u < 1 && v >= 0 && v < 1
}
