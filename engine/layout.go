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
func (ui *ui) RegionIn(r UIRect) (hovered, clicked bool) {
	return ui.Region(r.X, r.Y, r.W, r.H)
}
