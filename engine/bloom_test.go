package engine

import (
	"os"
	"testing"

	"github.com/go-gl/gl/v4.1-core/gl"
	"github.com/go-gl/mathgl/mgl32"
)

func TestEmissionBloomGPU(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL")
	}
	g := CreateGameFS(256, 128, os.DirFS(".."))
	defer g.shutdown()
	d := g.window.display()
	white := NewBlankTexture(1, 1)
	white.image.Use()
	gl.TexSubImage2D(gl.TEXTURE_2D, 0, 0, 0, 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr([]byte{255, 255, 255, 255}))
	plain := NewSprite(16, 16, 40, 64, 1, white, nil)
	source := NewSprite(16, 16, 112, 64, 1, white, nil)
	source.SetEmission(&white, 1)
	hidden := NewSprite(16, 16, 184, 64, 1, white, nil)
	hidden.SetEmission(&white, 1)
	cover := NewSprite(16, 16, 184, 64, 2, white, nil)

	red := func(x, y int) byte {
		var pixel [4]byte
		gl.ReadPixels(int32(x*d.width/256), int32(y*d.height/128), 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&pixel[0]))
		return pixel[0]
	}
	for _, enabled := range []bool{true, false, true} {
		Renderer.BeginScene(Camera2D{}, mgl32.Vec3{1, 1, 1}, 1)
		if !enabled {
			Renderer.SetBloom(0, 0)
		}
		Renderer.PushItem(plain)
		Renderer.PushItem(source)
		Renderer.PushItem(hidden)
		Renderer.PushItem(cover)
		UI.Begin()
		UI.Rect(224, 56, 16, 16, mgl32.Vec4{1, 1, 1, 1})
		UI.End()
		Renderer.render(d)
		if red(112, 64) <= red(40, 64) || red(232, 64) == 0 {
			t.Fatal("missing self-emission or UI")
		}
		for _, x := range []int{52, 196, 244} {
			if red(x, 64) != 0 {
				t.Errorf("unexpected glow at x=%d", x)
			}
		}
		if (red(124, 64) > 0) != enabled || (red(112, 76) > 0) != enabled {
			t.Errorf("incorrect halo with bloom enabled=%t", enabled)
		}
		if err := gl.GetError(); err != gl.NO_ERROR {
			t.Fatalf("GL error %#x", err)
		}
	}
}
