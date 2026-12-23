package engine

import (
	"image"
	"log"
	"math"
	"os"
	"strings"

	"github.com/go-gl/gl/v4.1-core/gl"
	"github.com/go-gl/mathgl/mgl32"
	"github.com/golang/freetype"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/math/fixed"
)

type Font struct {
	ttf    truetype.Font
	glyphs map[int]map[rune]glyph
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
		glyphs: make(map[int]map[rune]glyph),
		atlas:  make(map[int]Image),
	}, nil
}

func (f *Font) genNewFontSize(size int) {
	if size <= 0 || f.atlas == nil {
		panic("engine: font must be loaded and size positive")
	}
	runes := f.atlasRunes()

	scale := fixed.I(size)
	gb := f.ttf.Bounds(scale)
	left, ascent := gb.Min.X.Floor(), gb.Max.Y.Ceil()
	gw := int32(gb.Max.X.Ceil() - left)
	gh := int32(ascent - gb.Min.Y.Floor())
	// Keep the atlas roughly square so large character sets stay within GPU limits.
	count := int32(len(runes))
	columns := max(1, int32(math.Ceil(math.Sqrt(float64(count*gh)/float64(gw)))))
	iw, ih := gw*columns, gh*((count+columns-1)/columns)

	rect := image.Rect(0, 0, int(iw), int(ih))
	img := image.NewRGBA(rect)

	c := freetype.NewContext()
	c.SetDPI(72)
	c.SetFont(&f.ttf)
	c.SetFontSize(float64(size))
	c.SetClip(img.Bounds())
	c.SetDst(img)
	c.SetSrc(image.White)

	glyphs := make(map[rune]glyph, len(runes))
	for i, ch := range runes {
		gx, gy := int32(i)%columns*gw, int32(i)/columns*gh
		glyphs[ch] = glyph{
			x: int(gx), y: int(gy), width: int(gw), height: int(gh),
			advance: f.advance(scale, ch),
		}
		c.DrawString(string(ch), freetype.Pt(int(gx)-left, int(gy)+ascent))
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

	for ch, g := range glyphs {
		g.texture = NewTextureFromAtlas(atlas, float32(g.x), float32(g.y), float32(g.width), float32(g.height), false)
		glyphs[ch] = g
	}

	f.glyphs[size] = glyphs
	f.atlas[size] = atlas
}

// fontRanges lists the characters drawn when the font has them.
var fontRanges = [][2]rune{
	{0x20, 0x7e},     // ASCII
	{0xa0, 0x17f},    // Latin-1 and Latin Extended-A
	{0x218, 0x21b},   // Romanian
	{0x370, 0x52f},   // Greek and Cyrillic
	{0x1e9e, 0x1e9e}, // Capital sharp s
	{0x2010, 0x2044}, // Dashes, quotes and ellipsis
	{0x20ac, 0x20ac}, // Euro
	{0x2116, 0x2116}, // Numero
}

func inFontRange(char rune) bool {
	for _, r := range fontRanges {
		if char >= r[0] && char <= r[1] {
			return true
		}
	}
	return false
}

// atlasRunes lists the supported characters this font has, plus the space and
// question mark that the UI always needs.
func (f *Font) atlasRunes() []rune {
	var runes []rune
	for _, r := range fontRanges {
		for ch := r[0]; ch <= r[1]; ch++ {
			if ch == ' ' || f.drawable(ch) == ch {
				runes = append(runes, ch)
			}
		}
	}
	return runes
}

// drawable returns char, or '?' if the font cannot draw it.
func (f *Font) drawable(char rune) rune {
	if inFontRange(char) && f.ttf.Index(char) != 0 {
		return char
	}
	return '?'
}

func (f *Font) advance(scale fixed.Int26_6, char rune) int {
	return max(1, f.ttf.HMetric(scale, f.ttf.Index(char)).AdvanceWidth.Round())
}

// Measure returns the logical pixel width and height of str at size without
// creating a GPU atlas. Unsupported runes measure as '?'.
func (f *Font) Measure(str string, size int) Vec2 {
	if f == nil || size <= 0 || str == "" || f.atlas == nil {
		return Vec2{}
	}
	scale := fixed.I(size)
	gb := f.ttf.Bounds(scale)
	width := 0
	for _, v := range str {
		width += f.runeWidth(v, size)
	}
	return Vec2{float32(width), float32(gb.Max.Y.Ceil() - gb.Min.Y.Floor())}
}

// runeWidth uses the atlas when it exists, which avoids font table lookups.
func (f *Font) runeWidth(char rune, size int) int {
	if glyphs, ok := f.glyphs[size]; ok {
		if g, ok := glyphs[char]; ok {
			return g.advance
		}
		return glyphs['?'].advance
	}
	return f.advance(fixed.I(size), f.drawable(char))
}

// Wrap splits str into lines no wider than width logical pixels at size.
// It breaks at spaces, and inside a word only when the word alone is too wide.
// Existing line breaks, blank lines, indents and spacing within a line are kept.
// A width of zero or less only splits at existing line breaks.
func (f *Font) Wrap(str string, size int, width float32) []string {
	paragraphs := strings.Split(strings.ReplaceAll(str, "\r\n", "\n"), "\n")
	if f == nil || size <= 0 || width <= 0 || f.atlas == nil {
		return paragraphs
	}
	var lines []string
	for _, p := range paragraphs {
		lines = f.wrapLine(lines, []rune(p), size, width)
	}
	return lines
}

func (f *Font) wrapLine(lines []string, text []rune, size int, width float32) []string {
	start, lastBreak, used := 0, -1, 0
	word := false // The current line has something other than its indent.
	for i := 0; i < len(text); {
		w := f.runeWidth(text[i], size)
		if text[i] == ' ' {
			if word && text[i-1] != ' ' {
				lastBreak = i
			}
			used += w
			i++
			continue
		}
		if word && float32(used+w) > width {
			end, next := i, i
			if lastBreak >= 0 {
				end, next = lastBreak, lastBreak
				for text[next] == ' ' {
					next++
				}
			}
			lines = append(lines, string(text[start:end]))
			start, i = next, next
			lastBreak, used, word = -1, 0, false
			continue
		}
		used += w
		word = true
		i++
	}
	return append(lines, strings.TrimRight(string(text[start:]), " "))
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
		g, ok := f.glyphs[size][v]
		if !ok {
			g = f.glyphs[size]['?']
		}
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
