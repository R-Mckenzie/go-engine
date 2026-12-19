// Package lightinspect provides an optional development lighting inspector panel
// for [engine.Scene2D] games.
package lightinspect

import (
	"fmt"
	"math"

	"github.com/R-Mckenzie/go-engine/engine"
)

// Inspector edits a live [engine.Scene2D] environment and [engine.ManagedLight].
// Keep the offset here because it is set through a method, and remember the
// original setup for Reset.
type Inspector struct {
	scene            *engine.Scene2D
	lamp             *engine.ManagedLight
	x, y             float32
	selected         int
	hidden, exported bool
	reset            func()
}

// Open installs the input and HUD callbacks on s to inspect and edit lamp.
// The exported Go assumes a character named hero and a scene named s.
// It panics if s or lamp is nil.
func Open(s *engine.Scene2D, lamp *engine.ManagedLight) *Inspector {
	if s == nil || lamp == nil {
		panic("lightinspect: scene and lamp must be non-nil")
	}
	x, y := lamp.OffsetXY()
	i := &Inspector{scene: s, lamp: lamp, x: x, y: y}
	env, point := s.Environment, lamp.PointLight
	i.reset = func() {
		s.Environment, lamp.PointLight = env, point
		i.x, i.y = x, y
		lamp.Offset(x, y)
		i.exported = false
	}
	s.AddInput(func() { i.input(engine.Input.KeyOnce) })
	s.AddHUD(i.draw)
	return i
}

// Reset restores the environment, light settings and offset captured by [Open].
func (i *Inspector) Reset() { i.reset() }

// Snippet returns Go statements reproducing the current environment, light and offset.
func (i *Inspector) Snippet() string { return i.snippet() }

// Hidden reports whether the inspector panel is currently hidden.
func (i *Inspector) Hidden() bool { return i.hidden }

// SetHidden shows or hides the inspector panel.
func (i *Inspector) SetHidden(hidden bool) { i.hidden = hidden }

// Values are edited in whole ticks, including 8-bit colour channels.
type lightControl struct {
	name                   string
	value                  *float32
	scale, step, low, high int
}

func (i *Inspector) controls() []lightControl {
	i.x, i.y = i.lamp.OffsetXY()
	l := i.lamp
	return []lightControl{
		{"Radius", &l.Radius, 1, 5, 5, 500},
		{"Intensity", &l.Intensity, 100, 5, 0, 500},
		{"Height", &l.Height, 1, 4, 1, 300},
		{"Flicker", &l.Flicker, 100, 2, 0, 100},
		{"Red", &l.Colour[0], 255, 5, 0, 255},
		{"Green", &l.Colour[1], 255, 5, 0, 255},
		{"Blue", &l.Colour[2], 255, 5, 0, 255},
		{"Offset X", &i.x, 1, 2, -200, 200},
		{"Offset Y", &i.y, 1, 2, -200, 200},
		{"Exposure", &i.scene.Environment.Exposure, 100, 10, 10, 600},
	}
}

func (c lightControl) ticks() int { return int(math.Round(float64(*c.value) * float64(c.scale))) }

func (c lightControl) label() string {
	if c.scale == 100 {
		return fmt.Sprintf("%.2f", *c.value)
	}
	return fmt.Sprint(c.ticks())
}

func (i *Inspector) adjust(c lightControl, dir int) {
	i.x, i.y = i.lamp.OffsetXY()
	ticks := min(c.high, max(c.low, c.ticks()+dir*c.step))
	*c.value = float32(ticks) / float32(c.scale)
	if c.value == &i.x || c.value == &i.y {
		i.lamp.Offset(i.x, i.y)
	}
	i.exported = false
}

func (i *Inspector) ambient() string {
	if i.scene.Environment.Ambient == engine.Dusk().Ambient {
		return "Dusk"
	}
	if i.scene.Environment.Ambient == engine.Neutral().Ambient {
		return "Neutral"
	}
	return "Custom"
}

func (i *Inspector) toggleAmbient() {
	if i.ambient() == "Dusk" {
		i.scene.Environment.Ambient = engine.Neutral().Ambient
	} else {
		i.scene.Environment.Ambient = engine.Dusk().Ambient
	}
	i.exported = false
}

func (i *Inspector) snippet() string {
	l := i.lamp
	channel := func(v float32) int { return int(math.Round(float64(v) * 255)) }
	x, y := l.OffsetXY()
	env := fmt.Sprintf("s.Environment = engine.%s()", i.ambient())
	if i.ambient() == "Custom" {
		a := i.scene.Environment.Ambient
		env = fmt.Sprintf("s.Environment.Ambient = [3]float32{%g, %g, %g}", a[0], a[1], a[2])
	}
	return fmt.Sprintf(`%s
s.Environment.Exposure = %g
lamp := s.Light(engine.PointLight{
	Colour: engine.RGB(%d, %d, %d),
	Radius: %g, Intensity: %g, Height: %g, Flicker: %g,
})
lamp.AttachTo(hero.Sprite)
lamp.Offset(%g, %g)
`, env, i.scene.Environment.Exposure, channel(l.Colour[0]), channel(l.Colour[1]), channel(l.Colour[2]), l.Radius, l.Intensity, l.Height, l.Flicker, x, y)
}

func (i *Inspector) export() {
	_, err := fmt.Print(i.snippet())
	i.exported = err == nil
}

func (i *Inspector) input(key func(int) bool) {
	if key(engine.KeyF2) {
		i.hidden = !i.hidden
	}
	if key(engine.KeySpace) {
		i.toggleAmbient()
	}
	if i.hidden {
		return
	}
	rows := i.controls()
	switch {
	case key(engine.KeyTab):
		i.selected = (i.selected + 1) % len(rows)
	case key(engine.KeyMinus):
		i.adjust(rows[i.selected], -1)
	case key(engine.KeyEqual):
		i.adjust(rows[i.selected], 1)
	case key(engine.KeyR):
		i.reset()
	case key(engine.KeyG):
		i.export()
	}
}

func (i *Inspector) draw() {
	if i.hidden {
		return
	}
	ui := engine.UI
	box := ui.Screen().Anchor(engine.TopRight, 304, 586, -16, 16)
	ink := engine.HexAlpha(0x101324, 1)
	slate := engine.HexAlpha(0x252c43, 1)
	pale := engine.HexAlpha(0xf7f1db, 1)
	mint := engine.HexAlpha(0x79e3c7, 1)
	gold := engine.HexAlpha(0xffcd70, 1)
	ui.RectIn(box, ink)
	ui.Rect(box.X, box.Y, box.W, 3, gold)
	ui.Label("LIGHTING", box.X+14, box.Y+14, 26, gold)
	ui.Rect(box.X+box.W-40, box.Y+15, 24, 20, i.lamp.Colour.Vec4(1))
	button := func(r engine.UIRect, text string) bool {
		over, click := ui.RegionIn(r)
		bg, fg := slate, mint
		if over {
			bg, fg = mint, ink
		}
		ui.RectIn(r, bg)
		x, y := r.X+r.W/2, r.Y+r.H/2
		if text == "+" || text == "-" {
			ui.Rect(x-6, y-1, 12, 2, fg)
			if text == "+" {
				ui.Rect(x-1, y-6, 2, 12, fg)
			}
		} else {
			ui.CenterLabelIn(r, text, 26, fg)
		}
		return click
	}
	if button(box.Anchor(engine.TopCenter, 280, 32, 0, 48), "Space   "+i.ambient()) {
		i.toggleAmbient()
	}
	rows := box.Anchor(engine.TopCenter, 280, 376, 0, 90)
	for n, c := range i.controls() {
		r := rows.Row(n, 34, 4)
		label := r
		label.W -= 130
		hover, click := ui.RegionIn(label)
		if click {
			i.selected = n
		}
		tint := pale
		if hover {
			tint = mint
		}
		if n == i.selected {
			tint = gold
			ui.Rect(r.X, r.Y, 3, r.H, gold)
		}
		ui.Label(c.name, r.X+9, r.Y+4, 26, tint)
		if button(r.Anchor(engine.CenterRight, 32, r.H, -98, 0), "-") {
			i.selected = n
			i.adjust(c, -1)
		}
		if button(r.Anchor(engine.CenterRight, 32, r.H, 0, 0), "+") {
			i.selected = n
			i.adjust(c, 1)
		}
		ui.CenterLabel(c.label(), r.X+r.W-65, r.Y+r.H/2, 26, pale)
	}
	if button(box.Anchor(engine.TopLeft, 100, 34, 12, 478), "R Reset") {
		i.reset()
	}
	text := "G Export Go"
	if i.exported {
		text = "Go printed"
	}
	if button(box.Anchor(engine.TopRight, 168, 34, -12, 478), text) {
		i.export()
	}
	ui.CenterLabel("Tab select  +/- edit", box.X+box.W/2, box.Y+534, 26, pale)
	ui.CenterLabel("F2 hide panel", box.X+box.W/2, box.Y+560, 26, mint)
}
