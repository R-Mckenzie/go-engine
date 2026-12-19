package engine

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"os"

	_ "image/png"

	"github.com/go-gl/gl/v4.1-core/gl"
	"github.com/go-gl/mathgl/mgl32"
)

type Image struct {
	id      uint32
	width   float32
	height  float32
	cleanup *gpuCleanupEntry
}

func NewImage(filepath string) (Image, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return Image{}, err
	}
	return decodeImage(data)
}

func decodeImage(data []byte) (Image, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return Image{}, err
	}

	w := img.Bounds().Dx()
	h := img.Bounds().Dy()

	pixels := imagePixels(img)

	var tex uint32
	gl.GenTextures(1, &tex)

	gl.BindTexture(gl.TEXTURE_2D, tex)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.REPEAT)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.REPEAT)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, int32(w), int32(h), 0, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pixels))
	return Image{
		id:      tex,
		cleanup: textureCleanup(tex),
		width:   float32(w),
		height:  float32(h),
	}, nil
}

func imagePixels(img image.Image) []byte {
	b := img.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Src)
	return dst.Pix
}

func textureCleanup(id uint32) *gpuCleanupEntry {
	return trackGPUCleanup(func() { gl.DeleteTextures(1, &id) })
}

// Keep the texture name stable for existing sprites, materials and atlas UVs.
func (i Image) replacePixels(data []byte) error {
	if i.gpuID() == 0 {
		return fmt.Errorf("cannot update a released image")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return err
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if w != int(i.width) || h != int(i.height) {
		return fmt.Errorf("expected %gx%g pixels, got %dx%d", i.width, i.height, w, h)
	}
	pixels := imagePixels(img)
	gl.BindTexture(gl.TEXTURE_2D, i.id)
	gl.TexSubImage2D(gl.TEXTURE_2D, 0, 0, 0, int32(w), int32(h), gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pixels))
	return nil
}

func newBlankImage(width, height float32) Image {
	var tex uint32
	gl.GenTextures(1, &tex)

	gl.BindTexture(gl.TEXTURE_2D, tex)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA16F, int32(width), int32(height), 0, gl.RGBA, gl.UNSIGNED_BYTE, nil)

	return Image{
		id:      tex,
		cleanup: textureCleanup(tex),
		width:   width,
		height:  height,
	}
}

func (t Image) Use() {
	gl.BindTexture(gl.TEXTURE_2D, t.gpuID())
}

func (i Image) gpuID() uint32 {
	if i.cleanup != nil && i.cleanup.cleanup == nil {
		return 0
	}
	return i.id
}

type Texture struct {
	image     Image
	texCoords mgl32.Vec4 // {u min, u max, v min, v max}
}

// Deprecated: Load textures with [Assets.Texture] or [Scene2D.Sprite] instead.
// NewTexture panics on error and cannot be released until shutdown.
func NewTexture(filepath string) Texture {
	img, err := NewImage(filepath)
	if err != nil {
		panic(err)
	}

	return Texture{
		image:     img,
		texCoords: mgl32.Vec4{0, 1, 0, 1},
	}
}

func newBlankTexture(width, height float32) Texture {
	return Texture{
		image:     newBlankImage(width, height),
		texCoords: mgl32.Vec4{0, 1, 0, 1},
	}
}

func NewTextureFromAtlas(image Image, xOffset, yOffset, width, height float32, flipped bool) Texture {
	if image.width <= 0 || image.height <= 0 {
		panic("engine: invalid atlas dimensions")
	}
	umin := xOffset / image.width
	umax := (xOffset + width) / image.width
	vmin := yOffset / image.height
	vmax := (yOffset + height) / image.height

	if flipped {
		return Texture{
			image:     image,
			texCoords: mgl32.Vec4{umax, umin, vmin, vmax},
		}
	}

	return Texture{
		image:     image,
		texCoords: mgl32.Vec4{umin, umax, vmin, vmax},
	}
}

func (t Texture) use() {
	t.image.Use()
}
