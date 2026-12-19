package dungeon

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/R-Mckenzie/go-engine/engine"
)

func TestSettings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if p, err := readSettings(path); err != nil || p != defaultSettings() {
		t.Fatalf("missing file: %+v %v", p, err)
	}
	want := settings{Music: 0, Effects: 70, Edges: true, VSync: false}
	if err := writeJSON(path, want); err != nil {
		t.Fatal(err)
	}
	if p, err := readSettings(path); err != nil || p != want {
		t.Fatalf("round trip: %+v %v", p, err)
	}
	if err := os.WriteFile(path, []byte(`{"Music":-1,"Effects":130}`), 0600); err != nil {
		t.Fatal(err)
	}
	if p, err := readSettings(path); err != nil || p.Music != 0 || p.Effects != 100 || !p.VSync {
		t.Fatalf("range and defaults: %+v %v", p, err)
	}
	if err := os.WriteFile(path, []byte(`{"Music":0,"Edges":"bad"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if p, err := readSettings(path); err == nil || p != defaultSettings() {
		t.Fatalf("invalid file: %+v %v", p, err)
	}
}

func temporaryConfig(t *testing.T) string {
	root := t.TempDir()
	switch runtime.GOOS {
	case "linux":
		t.Setenv("XDG_CONFIG_HOME", root)
	case "windows":
		t.Setenv("AppData", root)
	case "darwin":
		t.Setenv("HOME", root)
		root = filepath.Join(root, "Library", "Application Support")
	default:
		t.Skip("no platform expectation")
	}
	return root
}

func TestConfigLocations(t *testing.T) {
	root := temporaryConfig(t)
	slot, err := savePath()
	if err != nil || slot != filepath.Join(root, "go-engine", "dungeon.json") {
		t.Fatalf("slot: %s %v", slot, err)
	}
	prefs, err := configPath("settings.json")
	if err != nil || prefs != filepath.Join(root, "go-engine", "settings.json") {
		t.Fatalf("settings: %s %v", prefs, err)
	}
	if err := writeSave(slot, saveGame{Version: 1}); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(slot)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(prefs, defaultSettings()); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(slot)
	if err != nil || string(before) != string(after) {
		t.Fatal("settings changed save")
	}
}

func TestPauseRows(t *testing.T) {
	screen := engine.UIRect{W: width, H: height}
	rows := pauseRows(screen.Anchor(engine.Center, 440, 584, 0, 0))
	for i := range menuCount {
		got := rows.Row(i, menuRowHeight, menuGap)
		want := engine.UIRect{X: 288, Y: float32(150 + i*49), W: 384, H: 44}
		if got != want {
			t.Errorf("row %d got %+v want %+v", i, got, want)
		}
	}
}

func TestPauseNavigation(t *testing.T) {
	var s room
	s.player.health = &health{}
	for _, tc := range []struct{ from, step, want int }{
		{menuResume, -1, menuQuit}, {menuQuit, 1, menuResume},
		{menuResume, 1, menuLoad}, {menuLoad, -1, menuResume},
	} {
		s.menuRow = tc.from
		s.moveMenu(tc.step)
		if s.menuRow != tc.want {
			t.Errorf("%+v landed on %d", tc, s.menuRow)
		}
	}
	s.player.health.hp = 1
	s.menuRow = menuResume
	s.moveMenu(1)
	if s.menuRow != menuSave {
		t.Fatal("skipped enabled Save")
	}
}

func TestPauseNoticeLifetime(t *testing.T) {
	s := room{notice: "Settings not saved"}
	s.setPaused(true)
	if s.notice == "" {
		t.Fatal("opening menu discarded gameplay notice")
	}
	s.selectMenu(menuResume)
	if s.paused || s.notice != "" {
		t.Fatal("resume left menu state active")
	}
}
