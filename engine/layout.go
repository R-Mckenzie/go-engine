package engine

import "github.com/go-gl/mathgl/mgl32"

// UIRect describes a box in logical screen pixels, measured from its top left.
type UIRect struct {
	X, Y, W, H float32
}

// UIAnchor aligns matching points of a child and its parent.
type UIAnchor uint8

const (
	TopLeft UIAnchor = iota
	TopCenter
	TopRight
	CenterLeft
	Center
	CenterRight
	BottomLeft
	BottomCenter
	BottomRight
)

// Anchor positions a child before applying offsets to the right and down.
// Oversized children may extend beyond the parent.
func (r UIRect) Anchor(at UIAnchor, w, h, dx, dy float32) UIRect {
	return UIRect{
		X: r.X + (r.W-w)*float32(at%3)/2 + dx,
		Y: r.Y + (r.H-h)*float32(at/3)/2 + dy,
		W: w, H: h,
	}
}

// Row returns the zero-based row of a vertical layout, without clipping.
func (r UIRect) Row(index int, height, gap float32) UIRect {
	return UIRect{r.X, r.Y + float32(index)*(height+gap), r.W, height}
}

// UIStyle supplies the colours of a control and its secondary content.
type UIStyle struct {
	Background, Text, Accent mgl32.Vec4
}

// UITheme groups styles for interactive rows. Pass it by value per menu.
type UITheme struct {
	Normal, Hovered, Selected, Disabled UIStyle
}

// Style gives disabled controls priority over selection and pointer hover.
func (t UITheme) Style(selected, hovered, disabled bool) UIStyle {
	switch {
	case disabled:
		return t.Disabled
	case selected:
		return t.Selected
	case hovered:
		return t.Hovered
	default:
		return t.Normal
	}
}

// RegionIn uses the same logical bounds for pointer input as for layout.
func (ui *UIContext) RegionIn(r UIRect) (hovered, clicked bool) {
	return ui.Region(r.X, r.Y, r.W, r.H)
}

// RectIn draws a solid rectangle matching r in logical screen pixels.
func (ui *UIContext) RectIn(r UIRect, colour Color) {
	ui.Rect(r.X, r.Y, r.W, r.H, colour)
}

// CenterLabelIn draws label centered inside r.
func (ui *UIContext) CenterLabelIn(r UIRect, label string, size int, colour Color) {
	ui.CenterLabel(label, r.X+r.W/2, r.Y+r.H/2, size, colour)
}

// ButtonIn draws a themed button inside r and reports whether it was clicked.
func (ui *UIContext) ButtonIn(r UIRect, label string, fontSize int, theme UITheme) bool {
	hovered, clicked := ui.RegionIn(r)
	style := theme.Style(false, hovered, false)
	ui.RectIn(r, style.Background)
	ui.CenterLabelIn(r, label, fontSize, style.Text)
	return clicked
}

// CheckboxIn draws a themed toggle inside r, flipping *val on click, and reports
// whether it was clicked.
func (ui *UIContext) CheckboxIn(r UIRect, label string, val *bool, fontSize int, theme UITheme) bool {
	hovered, clicked := ui.RegionIn(r)
	if clicked && val != nil {
		*val = !*val
	}
	checked := val != nil && *val
	style := theme.Style(checked, hovered, false)
	ui.RectIn(r, style.Background)
	mark := "[ ] "
	if checked {
		mark = "[x] "
	}
	text := mark + label
	size := ui.Measure(text, fontSize)
	ui.Label(text, r.X+8, r.Y+(r.H-size.Y())/2, fontSize, style.Text)
	return clicked
}
