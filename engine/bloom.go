package engine

import (
	_ "embed"
	"math"

	"github.com/go-gl/gl/v4.1-core/gl"
	"github.com/go-gl/mathgl/mgl32"
)

//go:embed shaders/bloom.glsl
var bloomSource string

type bloomPass struct {
	radius, intensity    float32
	emission, horizontal Image
	fbo                  uint32
	shader               Shader
}

func (r *renderer) SetBloom(radius, intensity float32) {
	if !finite(radius) || !finite(intensity) {
		radius, intensity = 0, 0
	}
	r.bloom.radius = min(radius, 32)
	r.bloom.intensity = intensity
}

func bloomImage(w, h int32) Image {
	img := newBlankImage(float32(w), float32(h))
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
	return img
}

// prepare runs before clearing the scene. Both attachments use the same
// alpha blending so foreground objects also cover emission behind them.
func (b *bloomPass) prepare(scene frameBuffer, items []renderItem) bool {
	if b.radius <= 0 || b.intensity <= 0 {
		return false
	}
	for _, item := range items {
		if item.strength <= 0 {
			continue
		}
		if b.fbo == 0 {
			b.shader = NewShaderFromString(ppVertexShaderSource, bloomSource)
			b.emission = bloomImage(scene.width, scene.height)
			gl.FramebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT1, gl.TEXTURE_2D, b.emission.gpuID(), 0)

			gl.GenFramebuffers(1, &b.fbo)
			trackGPUCleanup(func() { gl.DeleteFramebuffers(1, &b.fbo) })
			gl.BindFramebuffer(gl.FRAMEBUFFER, b.fbo)
			b.horizontal = bloomImage((scene.width+1)/2, (scene.height+1)/2)
			gl.FramebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, b.horizontal.gpuID(), 0)
			checkFramebuffer()
			scene.use()
		}
		buffers := [...]uint32{gl.COLOR_ATTACHMENT0, gl.COLOR_ATTACHMENT1}
		gl.DrawBuffers(2, &buffers[0])
		checkFramebuffer()
		return true
	}
	return false
}

func (b *bloomPass) apply(scene frameBuffer) {
	gl.ActiveTexture(gl.TEXTURE0)
	gl.BindVertexArray(screenVAO)
	b.shader.Use()
	b.shader.SetInt("u_texture", 0)
	// Keep samples at most two logical pixels apart for thin emitters.
	b.shader.SetInt("steps", int32(math.Ceil(float64(b.radius)/2)))
	gl.Disable(gl.BLEND)
	gl.BindFramebuffer(gl.FRAMEBUFFER, b.fbo)
	gl.Viewport(0, 0, int32(b.horizontal.width), int32(b.horizontal.height))
	b.emission.Use()
	b.shader.SetVec2("axis", mgl32.Vec2{b.radius / float32(scene.width), 0})
	b.shader.SetFloat("gain", 1)
	gl.DrawElements(gl.TRIANGLES, screenInd, gl.UNSIGNED_INT, nil)

	// Accumulate directly into HDR colour before any custom post shader.
	scene.use()
	gl.DrawBuffer(gl.COLOR_ATTACHMENT0)
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.ONE, gl.ONE)
	b.horizontal.Use()
	b.shader.SetVec2("axis", mgl32.Vec2{0, b.radius / float32(scene.height)})
	b.shader.SetFloat("gain", b.intensity)
	gl.DrawElements(gl.TRIANGLES, screenInd, gl.UNSIGNED_INT, nil)
	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
}
