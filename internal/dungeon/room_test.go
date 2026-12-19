package dungeon

import (
	"testing"
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
)

func TestRoomReentry(t *testing.T) {
	s := room{session: &session{}}
	s.player.body.Solid = engine.Solid{Bounds: engine.NewCollider(64, 64, 0, 0), Layer: playerLayer}
	objects, err := engine.LoadMapObjects("../../"+roomMaps["hall"], 2)
	if err != nil {
		t.Fatal(err)
	}
	s.spawn, err = objects.SpawnPoint("start")
	if err != nil {
		t.Fatal(err)
	}
	s.inventory = make(map[string]bool)
	vault := &room{name: "vault", session: s.session}
	s.rooms = map[string]*room{"vault": vault}
	for _, o := range objects {
		if o.Class == "Door" {
			if _, err := s.factories()["Door"](o); err != nil {
				t.Fatal(err)
			}
		}
	}
	if len(s.doors) != 1 || s.doors[0].target != vault {
		t.Fatal("hall door did not resolve to the registered vault")
	}
	if !s.doors[0].locked() {
		t.Fatal("vault starts unlocked")
	}
	item := &pickup{name: "figurine", inventory: s.inventory, player: &s.player}
	item.sprite.Width, item.sprite.Height = 32, 32
	s.entities = []engine.Entity{item}
	for visit := range 100 {
		s.spawnEntities()
		if visit == 0 {
			if s.world.Len() != 2 {
				t.Fatal("expected player and pickup on entry")
			}
			s.player.move([2]float32{-500, -200})
			item.Update(time.Second / 60)
		}
		if s.doors[0].locked() {
			t.Fatal("vault still locked")
		}
		if s.world.Len() != 1 {
			t.Fatal("pickup was not collected")
		}
		s.Exit()
		if s.world.Len() != 0 {
			t.Fatal("entities survived exit")
		}
	}
}

func TestRestartAcrossRooms(t *testing.T) {
	var next *room
	run := &session{
		health:        health{hp: 1, cooldown: time.Second},
		inventory:     map[string]bool{"figurine": true},
		inventoryOpen: true,
		settings:      defaultSettings(),
		switchTo:      func(r *room) { next = r },
	}
	hall := &room{name: "hall", session: run}
	vault := &room{name: "vault", session: run}
	run.rooms = map[string]*room{"hall": hall, "vault": vault}
	hall.player.health, vault.player.health = &run.health, &run.health
	hall.player.left = true
	vault.settings.Music = 40
	enemy := &guard{}
	vault.entities = []engine.Entity{enemy}

	vault.restart()
	if next != hall || hall.player.left || enemy.hp != enemy.maxHP() {
		t.Fatal("restart did not reset both rooms and return to the hall")
	}
	if *hall.player.health != (health{hp: maxHP}) || len(hall.inventory) != 0 || hall.inventoryOpen {
		t.Fatal("restart retained progress")
	}
	if hall.settings.Music != 40 {
		t.Fatal("restart lost user preferences")
	}
}

func TestVaultCombat(t *testing.T) {
	s := room{session: &session{}}
	s.player.health = &health{hp: maxHP}
	s.player.body.Bounds = engine.NewCollider(64, 64, 0, 0)
	g := &guard{player: &s.player, spawn: engine.MapObject{X: 151}}
	g.reset()
	s.entities = []engine.Entity{g}
	s.spawnEntities()
	s.player.strike = true
	g.Update(time.Second)
	if g.sprite.Pos.X() != 56 || g.hp != 3 {
		t.Fatal("guard should approach from outside melee range")
	}
	s.player.left = true
	g.Update(time.Millisecond)
	g.Update(time.Millisecond)
	if g.hp != 3 || s.player.health.hp != maxHP-1 {
		t.Fatal("backwards swing or damage cooldown failed")
	}
	s.player.health.cooldown = 0
	s.player.strike = false
	g.Update(time.Millisecond)
	if s.player.health.hp != maxHP-2 {
		t.Fatal("guard did not attack again")
	}
	s.player.left = false
	s.player.strike = true
	for range 3 {
		g.Update(time.Millisecond)
	}
	if s.world.Len() != 1 || g.hp != 0 {
		t.Fatal("guard survived three hits")
	}
	s.Exit()
	s.spawnEntities()
	if s.world.Len() != 1 {
		t.Fatal("defeated guard respawned")
	}
}

func TestClickAim(t *testing.T) {
	camera := engine.NewCamera2D(200, 100)
	camera.SetZoom(2)
	p := player{camera: &camera, health: &health{hp: maxHP}, strike: true}
	p.Pos[0], p.Pos[1] = 300, 200
	p.aimAt([2]float32{200, 40})
	camera.SetPos(0, 0)
	for _, tc := range []struct{ x, y, want int }{{300, 120, 2}, {300, 280, 3}, {300, 90, 3}} {
		g := guard{player: &p, spawn: engine.MapObject{X: tc.x, Y: tc.y}}
		g.reset()
		g.Update(0)
		if g.hp != tc.want {
			t.Errorf("guard at %d,%d has %d HP, want %d", tc.x, tc.y, g.hp, tc.want)
		}
	}
	p.aimAt([2]float32{500, 500})
	if !p.left || p.aim.Y() <= 0 {
		t.Fatal("expected down-left swing")
	}
	p.aimAt([2]float32{600, 400})
	if p.attackDirection() != ([2]float32{-1, 0}) {
		t.Fatal("center click should retain facing")
	}
}
