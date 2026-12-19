package engine

import (
	"image"
	"log"
	"math"
	"os"

	"github.com/go-gl/gl/v4.1-core/gl"
	"github.com/go-gl/gltext"
	"github.com/go-gl/mathgl/mgl32"
	"github.com/golang/freetype"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/math/fixed"
)

type Font struct {
	ttf    truetype.Font
	glyphs map[int][]glyph
	atlas  map[int]Image
}

type stringRenderItemSize struct {
	ri   renderItem
	size mgl32.Vec2
}

func LoadFont(path string) (*Font, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Println("Error loading font: ", err)
		return nil, err
	}

	return decodeFont(data)
}

func decodeFont(data []byte) (*Font, error) {
	ttf, err := freetype.ParseFont(data)
	if err != nil {
		log.Println("Error loading font: ", err)
		return nil, err
	}

	return &Font{
		ttf:    *ttf,
		glyphs: make(map[int][]glyph),
		atlas:  make(map[int]Image),
	}, nil
}

func (f *Font) genNewFontSize(size int) {
	if size <= 0 || f.atlas == nil {
		panic("engine: font must be loaded and size positive")
	}
	low, high := rune(32), rune(126)
	glyphs := make([]glyph, high-low+1)

	gc := int32(len(glyphs))
	glyphsPerRow := int32(16)
	glyphsPerCol := (gc + glyphsPerRow - 1) / glyphsPerRow

	scale := fixed.I(size)
	gb := f.ttf.Bounds(scale)
	left, ascent := gb.Min.X.Floor(), gb.Max.Y.Ceil()
	gw := int32(gb.Max.X.Ceil() - left)
	gh := int32(ascent - gb.Min.Y.Floor())
	iw := gltext.Pow2(uint32(gw * glyphsPerRow))
	ih := gltext.Pow2(uint32(gh * glyphsPerCol))

	rect := image.Rect(0, 0, int(iw), int(ih))
	img := image.NewRGBA(rect)

	c := freetype.NewContext()
	c.SetDPI(72)
	c.SetFont(&f.ttf)
	c.SetFontSize(float64(size))
	c.SetClip(img.Bounds())
	c.SetDst(img)
	c.SetSrc(image.White)

	var gi int
	var gx, gy int32

	for ch := low; ch <= high; ch++ {
		index := f.ttf.Index(ch)
		metric := f.ttf.HMetric(scale, index)

		glyphs[gi].advance = max(1, metric.AdvanceWidth.Round())
		glyphs[gi].x = int(gx)
		glyphs[gi].y = int(gy)
		glyphs[gi].width = int(gw)
		glyphs[gi].height = int(gh)

		pt := freetype.Pt(int(gx)-left, int(gy)+ascent)
		c.DrawString(string(ch), pt)

		if (gi+1)%16 == 0 {
			gx = 0
			gy += gh
		} else {
			gx += gw
		}
		gi++
	}

	ib := img.Bounds()
	texWidth, texHeight := float32(ib.Dx()), float32(ib.Dy())

	var tex uint32
	gl.GenTextures(1, &tex)
	gl.BindTexture(gl.TEXTURE_2D, tex)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA, int32(texWidth), int32(texHeight), 0, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(imagePixels(img)))

	atlas := Image{
		id:      tex,
		cleanup: textureCleanup(tex),
		width:   texWidth,
		height:  texHeight,
	}

	for i, glyph := range glyphs {
		glyphs[i].texture = NewTextureFromAtlas(atlas, float32(glyph.x), float32(glyph.y), float32(glyph.width), float32(glyph.height), false)
	}

	f.glyphs[size] = glyphs
	f.atlas[size] = atlas
}

func (f *Font) isPrintable(char rune) bool { return char >= 32 && char <= 126 }

// Measure returns the logical pixel width and height of str at size without
// creating a GPU atlas. Unsupported runes measure as '?'.
func (f *Font) Measure(str string, size int) Vec2 {
	if f == nil || size <= 0 || str == "" || f.atlas == nil {
		return Vec2{}
	}
	if glyphs, ok := f.glyphs[size]; ok {
		var width, height float32
		for _, v := range str {
			if !f.isPrintable(v) {
				v = '?'
			}
			g := glyphs[v-32]
			width += float32(g.advance)
			if float32(g.height) > height {
				height = float32(g.height)
			}
		}
		return Vec2{width, height}
	}
	scale := fixed.I(size)
	gb := f.ttf.Bounds(scale)
	gh := float32(gb.Max.Y.Ceil() - gb.Min.Y.Floor())
	var width float32
	for _, v := range str {
		if !f.isPrintable(v) {
			v = '?'
		}
		metric := f.ttf.HMetric(scale, f.ttf.Index(v))
		width += float32(max(1, metric.AdvanceWidth.Round()))
	}
	return Vec2{width, gh}
}

// Returns the renderItem to be drawn, and the width in pixels from left edge to right edge
func (f *Font) renderItem(x, y float32, size int, str string) stringRenderItemSize {
	// Check if we have already rendered font atlas for the desired size
	_, ok := f.atlas[size]
	if !ok {
		f.genNewFontSize(size)
	}

	// Create new renderItem
	vertices := make([]float32, 0, 5*4*len(str))
	indices := make([]uint32, 0, 6*len(str))
	offset := uint32(0)
	currentX := float32(0)
	currentY := float32(0)
	maxHeight := 0.0

	for _, v := range str {
		if !f.isPrintable(v) {
			v = '?'
		}
		g := f.glyphs[size][v-32]
		maxHeight = math.Max(maxHeight, float64(g.height))
		vertices = append(vertices,
			currentX, currentY, 0, g.texture.texCoords[0], g.texture.texCoords[2],
			currentX+float32(g.width), currentY, 0, g.texture.texCoords[1], g.texture.texCoords[2],
			currentX+float32(g.width), currentY+float32(g.height), 0, g.texture.texCoords[1], g.texture.texCoords[3],
			currentX, currentY+float32(g.height), 0, g.texture.texCoords[0], g.texture.texCoords[3],
		)
		currentX += float32(g.advance)

		indices = append(indices,
			0+offset, 1+offset, 3+offset,
			1+offset, 2+offset, 3+offset,
		)
		offset += 4
	}

	renderItem := renderItem{
		vertices:  vertices,
		elements:  indices,
		image:     f.atlas[size],
		transform: NewTransform(x, y, 9),
	}

	stringPrintData := stringRenderItemSize{ri: renderItem, size: mgl32.Vec2{currentX, float32(maxHeight)}}
	return stringPrintData
}

type glyph struct {
	x       int
	y       int
	width   int
	height  int
	advance int
	texture Texture
}
