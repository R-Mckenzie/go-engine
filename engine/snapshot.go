package engine

import (
	"errors"
	"fmt"
	"image"

	"github.com/go-gl/gl/v4.1-core/gl"
)

// RunSnapshot renders one fixed tick without polling hardware input, then
// shuts down like RunE. The opaque image includes UI at framebuffer resolution.
func (g *Game) RunSnapshot() (*image.RGBA, error) {
	defer g.shutdown()
	if err := g.applyScene(); err != nil {
		return nil, err
	}
	if !g.quit {
		if err := g.tick(); err != nil {
			return nil, err
		}
	}
	if g.quit {
		return nil, errors.New("snapshot: game quit before draw")
	}
	display := g.window.display()
	w, h := display.fbWidth, display.fbHeight
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("snapshot: empty framebuffer")
	}
	g.draw(display)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	gl.ReadPixels(0, 0, int32(w), int32(h), gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&img.Pix[0]))
	if err := gl.GetError(); err != gl.NO_ERROR {
		return nil, fmt.Errorf("snapshot: OpenGL error %#x", err)
	}
	// OpenGL starts at the bottom left. Window compositing ignores alpha.
	row := make([]byte, img.Stride)
	for y := 0; y < h/2; y++ {
		a, b := img.Pix[y*img.Stride:], img.Pix[(h-1-y)*img.Stride:]
		copy(row, a)
		copy(a, b[:img.Stride])
		copy(b, row)
	}
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
	}
	return img, nil
}
