package dungeon

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/R-Mckenzie/go-engine/engine"
)

type settings struct {
	Music, Effects int
	VSync, Edges   bool
}

func defaultSettings() settings { return settings{Music: 100, Effects: 100, VSync: true} }

func readSettings(path string) (settings, error) {
	prefs := defaultSettings()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return prefs, nil
	}
	if err != nil {
		return prefs, err
	}
	if err = json.Unmarshal(data, &prefs); err != nil {
		return defaultSettings(), err
	}
	prefs.Music = min(100, max(0, prefs.Music))
	prefs.Effects = min(100, max(0, prefs.Effects))
	return prefs, nil
}

func (s *room) restoreSettings() {
	path, err := configPath("settings.json")
	if err == nil {
		s.settings, err = readSettings(path)
	}
	if err != nil {
		log.Print("Loading settings: ", err)
	}
	s.applySettings()
}

func (s *room) applySettings() {
	p := &s.settings
	engine.MusicVolume.Set(p.Music)
	engine.EffectsVolume.Set(p.Effects)
	s.game.SetVSync(p.VSync)
	if p.Edges {
		engine.Renderer.SetPostShader("funky lines")
	} else {
		engine.Renderer.SetPostShader("null")
	}
}

const (
	menuResume = iota
	menuSave
	menuLoad
	menuMusic
	menuEffects
	menuVSync
	menuEdges
	menuQuit
	menuCount
)

func (s *room) adjustSetting(row, delta int) {
	p := &s.settings
	before := *p
	switch row {
	case menuMusic:
		p.Music = min(100, max(0, p.Music+delta*10))
	case menuEffects:
		p.Effects = min(100, max(0, p.Effects+delta*10))
	case menuVSync:
		p.VSync = !p.VSync
	case menuEdges:
		p.Edges = !p.Edges
	}
	if before == *p {
		return
	}
	s.applySettings()
	path, err := configPath("settings.json")
	if err == nil {
		err = writeJSON(path, p)
	}
	if err != nil {
		log.Print("Saving settings: ", err)
		s.notice = "Settings not saved"
	}
}

func (s *room) selectMenu(row int) {
	switch row {
	case menuResume:
		s.setPaused(false)
	case menuSave:
		if s.canSave() {
			s.saveSlot()
		} else {
			s.notice = "Saving unavailable"
		}
	case menuLoad:
		s.loadSlot()
	case menuQuit:
		s.game.Quit()
	default:
		s.adjustSetting(row, 1)
	}
}

func (s *room) updateMenu() {
	once := engine.Input.ActionOnce
	switch {
	case once("cancel"):
		s.setPaused(false)
	case once("save"):
		s.selectMenu(menuSave)
	case once("load"):
		s.selectMenu(menuLoad)
	case once("moveUp"), once("moveDown"):
		step := 1
		if once("moveUp") {
			step = -1
		}
		s.moveMenu(step)
	case once("moveLeft"):
		s.adjustSetting(s.menuRow, -1)
	case once("moveRight"):
		s.adjustSetting(s.menuRow, 1)
	case once("confirm"):
		s.selectMenu(s.menuRow)
	}
}

func (s *room) moveMenu(step int) {
	s.menuRow = (s.menuRow + step + menuCount) % menuCount
	if s.menuRow == menuSave && !s.canSave() {
		s.menuRow += step
	}
}

func onOff(on bool) string {
	if on {
		return "On"
	}
	return "Off"
}

var pauseTheme = engine.UITheme{
	Normal:   engine.UIStyle{Background: slate, Text: ivory, Accent: mint},
	Hovered:  engine.UIStyle{Background: mint, Text: ink, Accent: ink},
	Selected: engine.UIStyle{Background: gold, Text: ink, Accent: ink},
	Disabled: engine.UIStyle{Background: ink, Text: muted, Accent: muted},
}

const (
	menuRowHeight = 44
	menuGap       = 5
)

func pauseRows(box engine.UIRect) engine.UIRect {
	return box.Anchor(engine.TopCenter, box.W-56, menuCount*(menuRowHeight+menuGap)-menuGap, 0, 122)
}

func (s *room) drawMenu() {
	ui := engine.UI
	box := modal(440, 584)
	rows := pauseRows(box)
	cx := box.X + box.W/2
	field := box.Anchor(engine.TopRight, 284, 32, -38, 66)
	ui.CenterLabel("PAUSED", cx, box.Y+40, 36, gold)
	ui.Label("Name", rows.X+10, field.Y+5, 22, muted)
	ui.Rect(field.X, field.Y, field.W, field.H, ink)
	ui.TextInputColors("username", field.X+8, field.Y+5, 30, 20, &s.playerName, ivory, ink)
	ui.Rect(rows.X, rows.Y-14, rows.W, 2, slate)
	p := &s.settings
	labels := [menuCount]string{"Resume", "Save game", "Load game", "Music", "Effects", "VSync", "Edges", "Quit"}
	values := [menuCount]string{"Tab", "F5", "F9", fmt.Sprintf("%d%%", p.Music), fmt.Sprintf("%d%%", p.Effects), onOff(p.VSync), onOff(p.Edges), ""}
	for row, label := range labels {
		item := rows.Row(row, menuRowHeight, menuGap)
		var hover, click bool
		if row == menuMusic || row == menuEffects {
			hover = ui.Hover(item)
		} else {
			hover, click = ui.RegionIn(item)
		}
		disabled := row == menuSave && !s.canSave()
		selected := row == s.menuRow
		style := pauseTheme.Style(selected, hover, disabled)
		if row == menuQuit && !selected && !hover {
			style.Text = coral
		}
		ui.Rect(item.X, item.Y, item.W, item.H, style.Background)
		ui.Label(label, item.X+22, item.Y+9, 26, style.Text)
		right, cy := item.X+item.W, item.Y+item.H/2
		if row == menuMusic || row == menuEffects {
			valueX := right - 94
			for _, dir := range []int{-1, 1} {
				x := valueX + float32(dir)*68
				button := engine.UIRect{X: x - 21, Y: item.Y, W: 42, H: item.H}
				over, pressed := ui.RegionIn(button)
				symbol := "+"
				if dir < 0 {
					symbol = "-"
				}
				tint := style.Accent
				if over {
					ui.Rect(x-18, cy-18, 36, 36, ink)
					tint = ivory
				}
				ui.CenterLabel(symbol, x, cy, 28, tint)
				if pressed {
					s.adjustSetting(row, dir)
				}
			}
			ui.CenterLabel(values[row], valueX, cy, 22, style.Text)
		} else {
			if values[row] != "" {
				ui.CenterLabel(values[row], right-52, cy, 22, style.Accent)
			}
			if click && !disabled {
				s.selectMenu(row)
			}
		}
	}
	if s.notice != "" {
		ui.CenterLabel(s.notice, cx, box.Y+box.H-41, 24, gold)
	} else {
		ui.CenterLabel("Arrows  Adjust    Enter  Select", cx, box.Y+box.H-41, 20, muted)
	}
}
