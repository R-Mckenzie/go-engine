package dungeon

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
)

type enemySave struct{ X, Y, HP int }
type saveGame struct {
	Version   int
	Room      string
	X, Y, HP  int
	Left      bool
	Cooldown  time.Duration
	Inventory map[string]bool
	Enemies   map[string]map[uint32]enemySave
}

func (s *room) canSave() bool { return !s.won() && s.player.health.hp > 0 }

func (s *room) snapshot() saveGame {
	x, y := s.player.body.Bounds.Center()
	data := saveGame{Version: 1, Room: s.name, X: x, Y: y, HP: s.player.health.hp, Left: s.player.left, Cooldown: max(0, s.player.health.cooldown), Inventory: maps.Clone(s.inventory), Enemies: make(map[string]map[uint32]enemySave)}
	for _, room := range s.rooms {
		enemies := make(map[uint32]enemySave)
		for _, e := range room.entities {
			if g, ok := e.(*guard); ok {
				x, y := g.body.Bounds.Center()
				enemies[g.spawn.ID] = enemySave{x, y, g.hp}
			}
		}
		data.Enemies[room.name] = enemies
	}
	return data
}

func savePath() (string, error) { return configPath("dungeon.json") }

func configPath(name string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "go-engine", name), nil
}

// Sync file contents before replacement. A power loss can still roll back
// the directory entry. Unknown JSON fields are tolerated for compatibility.
func writeSave(path string, data saveGame) error { return writeJSON(path, data) }

func writeJSON(path string, data any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".go-engine-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(data)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func (s *room) saveSlot() {
	path, err := savePath()
	if err == nil {
		err = writeSave(path, s.snapshot())
	}
	if err != nil {
		log.Print(err)
		s.notice = "Save failed"
		return
	}
	s.notice = "Game saved"
}

func (s *room) loadSlot() {
	path, err := savePath()
	if err == nil {
		err = s.load(path)
	}
	if err != nil {
		log.Print(err)
		s.notice = "Load failed"
		if errors.Is(err, os.ErrNotExist) {
			s.notice = "No saved game"
		}
	}
}

func (s *room) load(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var data saveGame
	if err = json.Unmarshal(raw, &data); err != nil {
		return err
	}
	target, err := s.validateSave(data)
	if err != nil {
		return err
	}
	clear(s.inventory)
	maps.Copy(s.inventory, data.Inventory)
	*s.player.health = health{hp: data.HP, cooldown: data.Cooldown}
	for _, room := range s.rooms {
		for _, e := range room.entities {
			if g, ok := e.(*guard); ok {
				state := data.Enemies[room.name][g.spawn.ID]
				g.hp = state.HP
				g.body.SetPos(state.X, state.Y)
				g.sprite.Pos[0], g.sprite.Pos[1] = float32(state.X), float32(state.Y)
			}
		}
	}
	s.inventoryOpen = false
	target.resume = &data
	s.switchTo(target)
	return nil
}

func (s *room) validateSave(data saveGame) (*room, error) {
	invalid := errors.New("incompatible dungeon save")
	if data.Version != 1 || data.HP < 1 || data.HP > maxHP || data.Cooldown < 0 || data.Cooldown > time.Second || data.Inventory == nil || len(data.Enemies) != len(s.rooms) {
		return nil, invalid
	}
	target := s.rooms[data.Room]
	items := map[string]bool{}
	for _, room := range s.rooms {
		enemies := data.Enemies[room.name]
		if enemies == nil {
			return nil, invalid
		}
		count := 0
		for _, e := range room.entities {
			if item, ok := e.(*pickup); ok {
				items[item.name] = true
			}
			if g, ok := e.(*guard); ok {
				count++
				state, found := enemies[g.spawn.ID]
				if !found || state.HP < 0 || state.HP > g.maxHP() || g.boss() && state.HP == 0 || engine.CollidesMapCollider(room.tileMap, g.body.Bounds.SetPos(state.X, state.Y)) {
					return nil, fmt.Errorf("%w in %s", invalid, room.name)
				}
			}
		}
		if count != len(enemies) {
			return nil, invalid
		}
	}
	for name, owned := range data.Inventory {
		if !owned || !items[name] {
			return nil, invalid
		}
	}
	if target == nil || engine.CollidesMapCollider(target.tileMap, target.player.body.Bounds.SetPos(data.X, data.Y)) {
		return nil, invalid
	}
	return target, nil
}
