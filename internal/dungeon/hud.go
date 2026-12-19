package dungeon

import (
	"maps"
	"slices"
	"strings"

	"github.com/R-Mckenzie/go-engine/engine"
	"github.com/go-gl/mathgl/mgl32"
)

var (
	ink   = mgl32.Vec4{.07, .065, .14, 1}
	panel = mgl32.Vec4{.13, .13, .23, 1}
	slate = mgl32.Vec4{.22, .23, .35, 1}
	muted = mgl32.Vec4{.72, .73, .84, 1}
	ivory = mgl32.Vec4{1, .96, .84, 1}
	gold  = mgl32.Vec4{1, .81, .4, 1}
	mint  = mgl32.Vec4{.44, .9, .8, 1}
	coral = mgl32.Vec4{1, .35, .39, 1}
)

func frame(x, y, w, h float32) {
	rect := engine.UI.Rect
	rect(x+4, y, w-8, h+3, ink)
	rect(x, y+4, w, h-5, ink)
	rect(x+3, y+3, w-6, h-6, panel)
	rect(x+5, y+3, w-10, 2, slate)
}

func modal(w, h float32) engine.UIRect {
	engine.UI.Rect(0, 0, width, height, mgl32.Vec4{.04, .03, .11, .68})
	screen := engine.UIRect{W: width, H: height}
	box := screen.Anchor(engine.Center, w, h, 0, 0)
	frame(box.X, box.Y, w, h)
	return box
}

func (s *room) drawHUD(view engine.Camera2D) {
	ui := engine.UI
	if s.won() || s.player.health.hp == 0 {
		title, hint, tint := "DEFEATED", "R   Retry room", coral
		if s.won() {
			title, hint, tint = "VICTORY", "R   New game", gold
		}
		modal(360, 160)
		ui.CenterLabel(title, 480, 294, 44, tint)
		ui.Rect(356, 324, 248, 2, slate)
		ui.CenterLabel(hint, 480, 355, 26, ivory)
		return
	}
	for _, door := range s.doors {
		door.prompt(view)
	}
	y := float32(16)
	if s.showDebug {
		y = 48
	}
	frame(16, y, 180, 46)
	drawHearts(s.player.health.hp, y+12)
	frame(746, 16, 198, 46)
	ui.CenterLabel("I", 768, 39, 22, mint)
	ui.CenterLabel("Bag", 800, 39, 22, ivory)
	ui.Rect(828, 28, 2, 22, slate)
	ui.CenterLabel("Tab", 858, 39, 22, mint)
	ui.CenterLabel("Menu", 906, 39, 22, ivory)
	if s.warden != nil {
		frame(326, 16, 308, 58)
		ui.CenterLabel("WARDEN", 480, 35, 24, gold)
		ui.Rect(342, 52, 276, 9, ink)
		ui.Rect(342, 52, 276*float32(s.warden.hp)/float32(s.warden.maxHP()), 9, coral)
	} else {
		name := strings.ToUpper(s.name)
		ui.CenterLabel(name, 480, 40, 24, ink)
		ui.CenterLabel(name, 480, 38, 24, ivory)
	}
	if s.inventoryOpen {
		items := slices.Sorted(maps.Keys(s.inventory))
		frame(724, 72, 220, 86+float32(max(0, len(items)-1))*28)
		ui.Label("INVENTORY", 742, 84, 22, gold)
		ui.Rect(742, 112, 184, 2, slate)
		if len(items) == 0 {
			ui.Label("Empty", 742, 122, 22, muted)
		}
		for i, item := range items {
			ui.Label("+ "+item, 742, 122+float32(i)*28, 22, ivory)
		}
	}
}

func drawHearts(hp int, y float32) {
	for i := 0; i < maxHP; i++ {
		x := float32(30 + 32*i)
		c := slate
		if i < hp {
			c = coral
		}
		rect := engine.UI.Rect
		rect(x+3, y, 6, 3, c)
		rect(x+12, y, 6, 3, c)
		rect(x, y+3, 21, 9, c)
		for j := float32(1); j <= 3; j++ {
			rect(x+3*j, y+9+3*j, 21-6*j, 3, c)
		}
	}
	for i := 0; i < hp; i++ {
		engine.UI.Rect(float32(33+32*i), y+3, 6, 3, ivory)
	}
}
