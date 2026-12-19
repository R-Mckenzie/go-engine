package engine

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/go-gl/gl/v4.1-core/gl"
)

// Keep the experimental passes out of the default shader. Compare each
// against the same frozen hall texture, excluding scene rendering and swap.
func TestPostProcessingGPU(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL")
	}
	g := CreateGameFS(960, 640, os.DirFS(".."))
	defer g.shutdown()
	g.SetScene(NewScene2D(func(s *Scene2D) error {
		s.Environment = Dusk()
		s.Light(Lantern()).At(480, 320)
		return s.LoadMap("res/test.tmx")
	}))
	if err := g.applyScene(); err != nil {
		t.Fatal(err)
	}
	if err := g.tick(); err != nil {
		t.Fatal(err)
	}
	display := g.window.display()
	g.draw(display)
	gl.Disable(gl.BLEND)
	gl.ActiveTexture(gl.TEXTURE0)
	Renderer.(*renderer).postFB.tex.image.Use()
	gl.BindVertexArray(screenVAO)
	var query uint32
	gl.GenQueries(1, &query)
	defer gl.DeleteQueries(1, &query)
	var ref []byte
	for _, pass := range []struct{ name, code string }{
		{"reference", ""},
		{"grading", "frag.rgb *= vec3(1.08, 0.97, 0.88);"},
		{"vignette", "frag.rgb *= 1.0 - 0.45 * smoothstep(0.2, 0.7, length(texCoord - 0.5));"},
		{"bloom", `
			vec3 glow = vec3(0.0);
			for(int x=-2;x<=2;x++) for(int y=-2;y<=2;y++){
				vec2 uv=clamp(texCoord+vec2(x,y)*2.0/vec2(textureSize(u_texture,0)),0.001,0.999);
				glow+=max(texture(u_texture,uv).rgb-0.35,vec3(0.0));
			}
			frag.rgb+=glow/25.0;`},
	} {
		src := strings.Replace(ppFragmentShaderSource, "frag_colour =", pass.code+"\n frag_colour =", 1)
		shader := NewShaderFromString(ppVertexShaderSource, src)
		shader.Use()
		shader.SetFloat("exposure", Dusk().Exposure)
		draw := func() { gl.DrawElements(gl.TRIANGLES, screenInd, gl.UNSIGNED_INT, nil) }
		draw()
		pixels := make([]byte, display.width*display.height*4)
		gl.ReadPixels(0, 0, int32(display.width), int32(display.height), gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&pixels[0]))
		if ref == nil {
			ref = pixels
		}
		changed := 0
		for i := 0; i < len(pixels); i += 4 {
			if !slices.Equal(ref[i:i+3], pixels[i:i+3]) {
				changed++
			}
		}
		if pass.code != "" && changed == 0 {
			t.Errorf("%s had no visible effect", pass.name)
		}
		var times []uint64
		for range 51 {
			gl.BeginQuery(gl.TIME_ELAPSED, query)
			draw()
			gl.EndQuery(gl.TIME_ELAPSED)
			var ns uint64
			gl.GetQueryObjectui64v(query, gl.QUERY_RESULT, &ns)
			times = append(times, ns)
		}
		if err := gl.GetError(); err != gl.NO_ERROR {
			t.Fatalf("GL error %#x", err)
		}
		slices.Sort(times)
		t.Logf("%s: %dx%d, %d pixels changed, median %.3f ms/pass", pass.name, display.width, display.height, changed, float64(times[len(times)/2])/1e6)
	}
}
