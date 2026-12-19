package engine

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

func TestUIAnchors(t *testing.T) {
	parent := UIRect{10, 20, 100, 60}
	for at, xy := range []mgl32.Vec2{
		{12, 17}, {52, 17}, {92, 17},
		{12, 42}, {52, 42}, {92, 42},
		{12, 67}, {52, 67}, {92, 67},
	} {
		if got := parent.Anchor(UIAnchor(at), 20, 10, 2, -3); got != (UIRect{xy.X(), xy.Y(), 20, 10}) {
			t.Errorf("anchor %d got %+v", at, got)
		}
	}
}

func TestUIThemePriority(t *testing.T) {
	theme := UITheme{
		Normal:   UIStyle{Text: mgl32.Vec4{1}},
		Hovered:  UIStyle{Text: mgl32.Vec4{2}},
		Selected: UIStyle{Text: mgl32.Vec4{3}},
		Disabled: UIStyle{Text: mgl32.Vec4{4}},
	}
	for _, tc := range []struct {
		selected, hovered, disabled bool
		want                        UIStyle
	}{
		{false, false, false, theme.Normal},
		{false, true, false, theme.Hovered},
		{true, true, false, theme.Selected},
		{true, true, true, theme.Disabled},
	} {
		if got := theme.Style(tc.selected, tc.hovered, tc.disabled); got != tc.want {
			t.Errorf("%+v got %+v", tc, got)
		}
	}
}
