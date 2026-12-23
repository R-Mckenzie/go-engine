package engine

import (
	"unicode/utf8"

	"github.com/go-gl/mathgl/mgl32"
)

// UIContext draws immediate-mode screen-space controls between Begin and End.
type UIContext struct {
	pointer     mgl32.Vec2
	inside      bool
	checkboxY   float32
	input       *InputState
	skin        Texture
	font        *Font
	defaultFont *Font
}

func (ui *UIContext) Begin() {
	ui.checkboxY = 0
	if ui.input != nil && ui.input.window != nil {
		ui.pointer, ui.inside = ui.input.Pointer()
	}
	Renderer.beginUI()
}
func (ui *UIContext) End() {}

// Screen returns the logical viewport bounds in screen pixels.
func (ui *UIContext) Screen() UIRect { return UIRect{W: ScreenW, H: ScreenH} }

// SetFont switches the active UI font. Pass nil to restore the default font.
func (ui *UIContext) SetFont(f *Font) {
	if f == nil {
		ui.font = ui.defaultFont
		return
	}
	ui.font = f
}

// Font returns the active UI font.
func (ui *UIContext) Font() *Font { return ui.font }

// Measure returns the logical pixel dimensions of label at fontSize using the active font.
func (ui *UIContext) Measure(label string, fontSize int) Vec2 {
	if ui == nil || ui.font == nil {
		return Vec2{}
	}
	return ui.font.Measure(label, fontSize)
}

// Wrap splits label into lines no wider than width using the active font. See [Font.Wrap].
func (ui *UIContext) Wrap(label string, fontSize int, width float32) []string {
	if ui == nil {
		return (*Font)(nil).Wrap(label, fontSize, width)
	}
	return ui.font.Wrap(label, fontSize, width)
}

func (ui *UIContext) Button(x, y, w, h float32, label string, colour mgl32.Vec4) bool {
	printData := ui.font.renderItem(x, y, 32, label)
	printData.ri.transform.Pos = printData.ri.transform.Pos.Add(mgl32.Vec3{(w / 2) - (printData.size[0] / 2), (h / 2) - (printData.size[1] / 2)})
	printData.ri.colour = mgl32.Vec4{0, 0, 0, 1}

	hovered, clicked := ui.Region(x, y, w, h)
	if hovered {
		if (colour[0]+colour[1]+colour[2])/3 < 0.5 {
			colour = colour.Add(mgl32.Vec4{0.3, 0.3, 0.3, 0})
			y -= 2
			printData.ri.transform.Pos[1] -= 2
		} else {
			colour = colour.Sub(mgl32.Vec4{0.3, 0.3, 0.3, 0})
			y -= 2
			printData.ri.transform.Pos[1] -= 2
		}
		for i := range 3 {
			colour[i] = min(1, max(0, colour[i]))
		}
	}

	vertices, indices := quad(w, h, mgl32.Vec4{0, 1, 0, 1})
	ri := renderItem{
		vertices:   vertices,
		elements:   indices,
		image:      ui.skin.image,
		shader:     uiShader.Shader,
		useNormals: false,
		transform:  NewTransform(x+(w/2), y+(h/2), 8),
		colour:     colour,
	}
	Renderer.PushUI(ri)
	Renderer.PushUI(printData.ri)

	return clicked
}

func (ui *UIContext) Label(label string, x, y float32, fontSize int, colour mgl32.Vec4) mgl32.Vec2 {
	printData := ui.font.renderItem(x, y, fontSize, label)
	printData.ri.colour = colour
	Renderer.PushUI(printData.ri)
	return printData.size
}

type textField struct {
	x, y, w, h float32
	buf        *string
}

func (f textField) contains(pos mgl32.Vec2) bool {
	return pos.X() >= f.x && pos.X() < f.x+f.w && pos.Y() >= f.y && pos.Y() < f.y+f.h
}

func (ui *UIContext) TextInput(hint string, x, y float32, widthInChars, fontSize int, buf *string) {
	ui.TextInputColors(hint, x, y, widthInChars, fontSize, buf, mgl32.Vec4{0, 0, 0, 1}, mgl32.Vec4{1, 1, 1, 1})
}

// TextInputColors renders an editable field using the supplied text and background colours.
func (ui *UIContext) TextInputColors(hint string, x, y float32, widthInChars, fontSize int, buf *string, fg, bg mgl32.Vec4) {
	if ui.input.focused == buf {
		*buf = editText(*buf, ui.input.textInput, widthInChars)
	}
	var stringRender stringRenderItemSize

	if len(*buf) > 0 {
		// Show buf
		stringRender = ui.font.renderItem(x, y, fontSize, *buf)
		stringRender.ri.colour = fg
	} else {
		// Show hint
		stringRender = ui.font.renderItem(x, y, fontSize, hint)
		stringRender.ri.colour = fg.Add(bg).Mul(.5)
	}

	cell := ui.font.glyphs[fontSize][' ']
	w, h := float32(cell.advance)*float32(max(widthInChars, 1)), float32(cell.height)
	colour := bg
	field := textField{x, y, w, h, buf}
	ui.input.fields = append(ui.input.fields, field)
	mouse, inside := ui.pointer, ui.inside
	if ui.input.focused == buf || (inside && field.contains(mouse)) {
		colour = bg.Mul(.9).Add(fg.Mul(.1))
	}

	vertices, indices := quad(w, h, mgl32.Vec4{0, 1, 0, 1})
	ri := renderItem{
		vertices:   vertices,
		elements:   indices,
		image:      ui.skin.image,
		shader:     uiShader.Shader,
		useNormals: false,
		transform:  NewTransform(x+(w/2), y+(h/2), 8),
		colour:     colour,
	}

	Renderer.PushUI(ri)
	Renderer.PushUI(stringRender.ri)
}

// Each unsupported rune occupies one cell and renders as a question mark.
func editText(value string, keys []rune, width int) string {
	for _, key := range keys {
		if key == '\b' {
			_, size := utf8.DecodeLastRuneInString(value)
			value = value[:len(value)-size]
		} else if inFontRange(key) && utf8.RuneCountInString(value) < width {
			value += string(key)
		}
	}
	return value
}

// Checkbox stacks toggles from the top left in submission order.
func (ui *UIContext) Checkbox(label string, val *bool) {
	mark := "[ ] "
	if *val {
		mark = "[x] "
	}
	size := ui.Label(mark+label, 0, ui.checkboxY, 20, mgl32.Vec4{1, 1, 1, 1})
	if _, clicked := ui.Region(0, ui.checkboxY, size.X(), size.Y()); clicked {
		*val = !*val
	}
	ui.checkboxY += size.Y()
}

// Hover reports pointer position without claiming a press from child controls.
func (ui *UIContext) Hover(r UIRect) bool { return ui.regionhit(r.X, r.Y, r.W, r.H) }

func (ui *UIContext) regionhit(x, y, w, h float32) bool {
	mouse, inside := ui.pointer, ui.inside
	if !inside || mouse.X() < x || mouse.Y() < y || mouse.X() >= x+w || mouse.Y() >= y+h {
		return false
	}
	return true
}

// Rect draws a solid rectangle in logical screen pixels.
func (ui *UIContext) Rect(x, y, w, h float32, colour mgl32.Vec4) {
	if w <= 0 || h <= 0 {
		return
	}
	Renderer.pushRect(x, y, w, h, colour)
}

// CenterLabel positions the center of a label at (x, y).
func (ui *UIContext) CenterLabel(label string, x, y float32, size int, colour mgl32.Vec4) {
	text := ui.font.renderItem(x, y, size, label)
	text.ri.transform.Pos[0] -= float32(int(text.size[0] / 2))
	text.ri.transform.Pos[1] -= float32(int(text.size[1] / 2))
	text.ri.colour = colour
	Renderer.PushUI(text.ri)
}

// Region reports current hover. The first matching control consumes the press at its original position.
func (ui *UIContext) Region(x, y, w, h float32) (hovered, clicked bool) {
	hovered = ui.regionhit(x, y, w, h)
	return hovered, ui.input.claimClick(textField{x: x, y: y, w: w, h: h})
}

func (i *InputState) claimClick(bounds textField) bool {
	if !i.clicked || i.focused != nil || !bounds.contains(i.presses[0]) {
		return false
	}
	i.clicked = false
	return true
}
