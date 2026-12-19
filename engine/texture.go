package engine

import (
	"bytes"
	"fmt"
	"image"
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
	img, err := decodeImage(data)
	if err == nil {
		id := img.id
		img.cleanup = trackGPUCleanup(func() { gl.DeleteTextures(1, &id) })
	}
	return img, err
}

func decodeImage(data []byte) (Image, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return Image{}, err
	}

	w := img.Bounds().Max.X
	h := img.Bounds().Max.Y

	pixels := imagePixels(img)

	var tex uint32
	gl.GenTextures(1, &tex)

	gl.BindTexture(gl.TEXTURE_2D, tex)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.REPEAT)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.REPEAT)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA16F, int32(w), int32(h), 0, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pixels))
	return Image{
		id:     tex,
		width:  float32(w),
		height: float32(h),
	}, nil
}

func imagePixels(img image.Image) []byte {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	pixels := make([]byte, w*h*4)
	bIndex := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			pixels[bIndex] = byte(r / 256)
			bIndex++
			pixels[bIndex] = byte(g / 256)
			bIndex++
			pixels[bIndex] = byte(b / 256)
			bIndex++
			pixels[bIndex] = byte(a / 256)
			bIndex++
		}
	}

	return pixels
}

// Keep the texture name stable for existing sprites, materials and atlas UVs.
func (i Image) replacePixels(data []byte) error {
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

func NewBlankImage(width, height float32) Image {
	var tex uint32
	gl.GenTextures(1, &tex)
	id := tex
	trackGPUCleanup(func() { gl.DeleteTextures(1, &id) })
	gl.BindTexture(gl.TEXTURE_2D, tex)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA16F, int32(width), int32(height), 0, gl.RGBA, gl.UNSIGNED_BYTE, nil)

	return Image{
		id:     tex,
		width:  width,
		height: height,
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

func NewBlankTexture(width, height float32) Texture {
	return Texture{
		image:     NewBlankImage(width, height),
		texCoords: mgl32.Vec4{0, 1, 0, 1},
	}
}

func NewTextureFromAtlas(image Image, xOffset, yOffset, width, height float32, flipped bool) Texture {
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
