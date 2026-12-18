package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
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
