package dungeon

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSaveSlot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "game", "save.json")
	s := &room{name: "hall", session: &session{inventory: map[string]bool{"figurine": true}}}
	s.player.health = &health{hp: 3}
	s.rooms = map[string]*room{s.name: s}
	if err := s.load(path); !os.IsNotExist(err) {
		t.Fatalf("missing save: %v", err)
	}
	original := s.snapshot()
	if err := writeSave(path, original); err != nil {
		t.Fatal(err)
	}
	s.inventory["figurine"] = false
	if !original.Inventory["figurine"] {
		t.Fatal("snapshot shared live inventory")
	}
	s.inventory["figurine"] = true
	invalid := s.snapshot()
	invalid.Version++
	if err := writeSave(path, invalid); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var got saveGame
	if err = json.Unmarshal(b, &got); err != nil || !reflect.DeepEqual(got, invalid) {
		t.Fatalf("replacement failed: %v", err)
	}
	if s.load(path) == nil {
		t.Fatal("accepted unknown save version")
	}
	if err = os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if s.load(path) == nil {
		t.Fatal("accepted truncated JSON")
	}
	if !reflect.DeepEqual(original, s.snapshot()) {
		t.Fatal("failed load changed run")
	}
}
