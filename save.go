package main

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

func (s *testScene) canSave() bool { return !s.won() && s.p.health.hp > 0 }

func (s *testScene) snapshot() saveGame {
	x, y := s.p.body.Bounds.Center()
	data := saveGame{Version: 1, Room: s.name, X: x, Y: y, HP: s.p.health.hp, Left: s.p.left, Cooldown: max(0, s.p.health.cooldown), Inventory: maps.Clone(s.inventory), Enemies: make(map[string]map[uint32]enemySave)}
	for _, room := range s.dungeon {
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

// Replace the previous slot only after the complete file has been closed.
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
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func (s *testScene) saveSlot() {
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

func (s *testScene) loadSlot() {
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

func (s *testScene) load(path string) error {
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
	*s.p.health = health{hp: data.HP, cooldown: data.Cooldown}
	for _, room := range s.dungeon {
		for _, e := range room.entities {
			if g, ok := e.(*guard); ok {
				state := data.Enemies[room.name][g.spawn.ID]
				g.hp = state.HP
				g.body.SetPos(state.X, state.Y)
				g.sprite.Pos[0], g.sprite.Pos[1] = float32(state.X), float32(state.Y)
			}
		}
	}
	invOpen = false
	target.resume = &data
	s.game.SetScene(s.rooms[data.Room])
	return nil
}

func (s *testScene) validateSave(data saveGame) (*testScene, error) {
	invalid := errors.New("incompatible dungeon save")
	if data.Version != 1 || data.HP < 1 || data.HP > maxHP || data.Cooldown < 0 || data.Cooldown > time.Second || data.Inventory == nil || len(data.Enemies) != len(s.dungeon) {
		return nil, invalid
	}
	var target *testScene
	items := map[string]bool{}
	for _, room := range s.dungeon {
		if room.name == data.Room {
			target = room
		}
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
	if target == nil || engine.CollidesMapCollider(target.tileMap, target.p.body.Bounds.SetPos(data.X, data.Y)) {
		return nil, invalid
	}
	return target, nil
}
