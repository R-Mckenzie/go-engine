package main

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

func (s *testScene) restoreSettings() {
	path, err := configPath("settings.json")
	if err == nil {
		*s.settings, err = readSettings(path)
	}
	if err != nil {
		log.Print("Loading settings: ", err)
	}
	s.applySettings()
}

func (s *testScene) applySettings() {
	p := s.settings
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

func (s *testScene) adjustSetting(row, delta int) {
	p := s.settings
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

func (s *testScene) selectMenu(row int) {
	switch row {
	case menuResume:
		s.paused = false
	case menuSave:
		if s.canSave() {
			s.saveSlot()
		}
	case menuLoad:
		s.loadSlot()
	case menuQuit:
		s.game.Quit()
	default:
		s.adjustSetting(row, 1)
	}
}

func (s *testScene) updateMenu() {
	once := engine.Input.ActionOnce
	switch {
	case once("cancel"):
		s.paused = false
	case once("save"):
		s.selectMenu(menuSave)
	case once("load"):
		s.selectMenu(menuLoad)
	case once("moveUp"), once("moveDown"):
		step := 1
		if once("moveUp") {
			step = -1
		}
		s.menuRow = (s.menuRow + step + menuCount) % menuCount
		if s.menuRow == menuSave && !s.canSave() {
			s.menuRow += step
		}
	case once("moveLeft"):
		s.adjustSetting(s.menuRow, -1)
	case once("moveRight"):
		s.adjustSetting(s.menuRow, 1)
	case once("confirm"):
		s.selectMenu(s.menuRow)
	}
}

func onOff(on bool) string {
	if on {
		return "On"
	}
	return "Off"
}

func (s *testScene) drawMenu() {
	ui := engine.UI
	modal(440, 584)
	ui.CenterLabel("PAUSED", 480, 68, 36, gold)
	ui.Label("Name", 298, 99, 22, muted)
	ui.Rect(378, 94, 284, 32, ink)
	ui.TextInputColors("username", 386, 99, 30, 20, &playerName, ivory, ink)
	ui.Rect(288, 136, 384, 2, slate)
	p := s.settings
	labels := [menuCount]string{"Resume", "Save game", "Load game", "Music", "Effects", "VSync", "Edges", "Quit"}
	values := [menuCount]string{"Tab", "F5", "F9", fmt.Sprintf("%d%%", p.Music), fmt.Sprintf("%d%%", p.Effects), onOff(p.VSync), onOff(p.Edges), ""}
	for row, label := range labels {
		y := float32(150 + row*49)
		hover, click := ui.Region(288, y, 384, 44)
		disabled := row == menuSave && !s.canSave()
		bg, fg, accent := slate, ivory, mint
		switch {
		case disabled:
			bg, fg, accent = ink, muted, muted
		case row == s.menuRow:
			bg, fg, accent = gold, ink, ink
		case hover:
			bg, fg, accent = mint, ink, ink
		case row == menuQuit:
			fg = coral
		}
		ui.Rect(288, y, 384, 44, bg)
		ui.Label(label, 310, y+9, 26, fg)
		if row == menuMusic || row == menuEffects {
			for _, dir := range []int{-1, 1} {
				x := float32(578 + dir*68)
				over, pressed := ui.Region(x-21, y, 42, 44)
				symbol := "+"
				if dir < 0 {
					symbol = "-"
				}
				tint := accent
				if over {
					ui.Rect(x-18, y+4, 36, 36, ink)
					tint = ivory
				}
				ui.CenterLabel(symbol, x, y+22, 28, tint)
				if pressed {
					s.adjustSetting(row, dir)
				}
			}
			ui.CenterLabel(values[row], 578, y+22, 22, fg)
		} else {
			if values[row] != "" {
				ui.CenterLabel(values[row], 620, y+22, 22, accent)
			}
			if click && !disabled {
				s.selectMenu(row)
			}
		}
	}
	if s.notice != "" {
		ui.CenterLabel(s.notice, 480, 571, 24, gold)
	} else {
		ui.CenterLabel("Arrows  Adjust    Enter  Select", 480, 571, 20, muted)
	}
}
