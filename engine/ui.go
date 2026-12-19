package engine

import (
	"github.com/go-gl/mathgl/mgl32"
)

type ui struct {
	input *input
	skin  Texture
	font  *Font
}

func (ui *ui) Begin() { Renderer.beginUI() }
func (ui *ui) End()   {}

func (ui *ui) Button(x, y, w, h float32, label string, colour mgl32.Vec4) bool {
	printData := ui.font.renderItem(x, y, 32, label)
	printData.ri.transform.Pos = printData.ri.transform.Pos.Add(mgl32.Vec3{(w / 2) - (printData.size[0] / 2), (h / 2) - (printData.size[1] / 2)})
	printData.ri.colour = mgl32.Vec4{0, 0, 0, 1}

	hovered := ui.regionhit(x, y, w, h)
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

	return hovered && ui.input.clicked
}

func (ui *ui) Label(label string, x, y float32, fontSize int, colour mgl32.Vec4) mgl32.Vec2 {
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

func (ui *ui) TextInput(hint string, x, y float32, widthInChars, fontSize int, buf *string) {
	ui.TextInputColors(hint, x, y, widthInChars, fontSize, buf, mgl32.Vec4{0, 0, 0, 1}, mgl32.Vec4{1, 1, 1, 1})
}

// TextInputColors renders an editable field using the supplied text and background colours.
func (ui *ui) TextInputColors(hint string, x, y float32, widthInChars, fontSize int, buf *string, fg, bg mgl32.Vec4) {
	if ui.input.focused == buf {
		for _, c := range ui.input.textInput {
			if c == '\b' {
				if len(*buf) > 0 {
					*buf = (*buf)[:len(*buf)-1]
				}
			} else if ui.font.isPrintable(c) && len(*buf) < widthInChars {
				*buf += string(c)
			}
		}
	}
	var w, h float32
	var stringRender stringRenderItemSize
	var strlen int

	if len(*buf) > 0 {
		// Show buf
		stringRender = ui.font.renderItem(x, y, fontSize, *buf)
		stringRender.ri.colour = fg
		strlen = len(*buf)
	} else {
		// Show hint
		stringRender = ui.font.renderItem(x, y, fontSize, hint)
		stringRender.ri.colour = fg.Add(bg).Mul(.5)
		strlen = len(hint)
	}

	w = (stringRender.size[0] / float32(max(1, strlen))) * float32(widthInChars)
	h = stringRender.size[1]

	colour := bg
	field := textField{x, y, w, h, buf}
	ui.input.fields = append(ui.input.fields, field)
	mouse, inside := ui.input.Pointer()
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

func (ui *ui) Checkbox(label string, val *bool) {

}

func (ui *ui) regionhit(x, y, w, h float32) bool {
	mouse, inside := ui.input.Pointer()
	if !inside || mouse.X() < x || mouse.Y() < y || mouse.X() >= x+w || mouse.Y() >= y+h {
		return false
	}
	return true
}

// Rect draws a solid rectangle in logical screen pixels.
func (ui *ui) Rect(x, y, w, h float32, colour mgl32.Vec4) {
	if w <= 0 || h <= 0 {
		return
	}
	Renderer.pushRect(x, y, w, h, colour)
}

// CenterLabel positions the center of a label at (x, y).
func (ui *ui) CenterLabel(label string, x, y float32, size int, colour mgl32.Vec4) {
	text := ui.font.renderItem(x, y, size, label)
	text.ri.transform.Pos[0] -= float32(int(text.size[0] / 2))
	text.ri.transform.Pos[1] -= float32(int(text.size[1] / 2))
	text.ri.colour = colour
	Renderer.PushUI(text.ri)
}

// Region reports pointer state for a custom immediate-mode control.
func (ui *ui) Region(x, y, w, h float32) (hovered, clicked bool) {
	hovered = ui.regionhit(x, y, w, h)
	return hovered, hovered && ui.input.clicked
}
