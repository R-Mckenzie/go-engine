package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
	"github.com/go-gl/gl/v4.1-core/gl"
)

// Run explicitly on a desktop with graphics and audio available.
func TestDemo(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("set GO_ENGINE_DEMO=1 for a graphical smoke test")
	}
	temporaryConfig(t)
	slot := filepath.Join(t.TempDir(), "save.json")
	game := engine.CreateGameFS(width, height, gameFiles)
	rooms := newRooms(game)
	for name, scene := range rooms {
		rooms[name] = &demoCheck{slot: slot, testScene: scene.(*testScene), t: t, shared: game.Assets.Len(), name: name}
	}
	hall, vault := rooms["hall"].(*demoCheck), rooms["vault"].(*demoCheck)
	hall.adjustSetting(menuEffects, -1)
	hall.adjustSetting(menuVSync, 1)
	hall.adjustSetting(menuEdges, 1)
	*hall.settings = defaultSettings()
	vault.restoreSettings()
	if *hall.settings != (settings{Music: 100, Effects: 90, Edges: true}) || engine.EffectsVolume.Percent() != 90 {
		t.Fatal("settings did not survive reload")
	}
	*hall.settings = defaultSettings()
	hall.applySettings()
	game.SetScene(hall)
	game.Run()
	if hall.frames+vault.frames < 120 || hall.ticks+vault.ticks < 60 || hall.collections != 1 || vault.visits != 6 || hall.visits != 7 || rooms["crypt"].(*demoCheck).visits != 2 || game.Assets.Len() != 0 || game.SceneAssets.Len() != 0 {
		t.Fatalf("demo exited early after %d hall and %d vault visits", hall.visits, vault.visits)
	}
}

type demoCheck struct {
	slot  string
	saved *saveGame
	*testScene
	t                                                                 *testing.T
	name                                                              string
	shared, frames, ticks, visits, collections, roomTicks, roomFrames int
}

func (d *demoCheck) Enter() {
	d.testScene.Enter()
	d.roomTicks, d.roomFrames = 0, 0
	d.visits++
	levels := [...]float32{1, 2, 4, 0.5}
	showDebug = d.visits%2 == 1 || d.visits == 2
	d.camera.SetZoom(levels[(d.visits-1)%len(levels)])
	d.followPlayer()
	want := 1
	entities := map[string]int{"hall": 5, "vault": 8, "crypt": 9, "sanctum": 7}[d.name]
	if d.name == "crypt" && d.visits == 2 {
		entities--
		if !d.paused || d.saved == nil || !reflect.DeepEqual(*d.saved, d.snapshot()) {
			d.t.Fatal("loaded game differs from saved run")
		}
	}
	doors := 1
	if d.name == "vault" || d.name == "crypt" {
		doors = 2
		if !d.doors[1].locked() {
			d.t.Fatal("unguarded exit")
		}
	}
	if d.name == "hall" && d.visits > 1 && d.visits < 7 {
		entities = 4
	}
	if d.name == "hall" && !d.inventory["figurine"] {
		want = 2
	}
	if d.game.SceneAssets.Len() != want || d.game.Assets.Len() != d.shared || d.world.Len() != entities || len(d.doors) != doors || d.doors[0].near() {
		d.t.Fatalf("unexpected state entering %s", d.name)
	}
}

func (d *demoCheck) Exit() {
	d.testScene.Exit()
	if d.world.Len() != 0 {
		d.t.Fatal("room entities survived exit")
	}
}

func (d *demoCheck) Update(dt time.Duration) {
	d.ticks++
	d.roomTicks++
	if d.name == "hall" && d.visits == 7 {
		if !d.doors[0].locked() || d.p.health.hp != maxHP || d.rooms["sanctum"].(*demoCheck).warden.hp != 8 {
			d.t.Fatal("new game did not restore dungeon")
		}
		d.game.Quit()
		return
	}
	if d.name == "sanctum" && d.visits == 1 {
		if err := d.load(d.slot); err != nil {
			d.t.Fatal(err)
		}
		return
	}
	if d.paused {
		d.testScene.Update(dt)
		if !reflect.DeepEqual(*d.saved, d.snapshot()) {
			d.t.Fatal("paused simulation changed")
		}
		if d.roomFrames >= 2 {
			d.paused = false
		}
		return
	}
	if d.fighting() {
		for _, e := range d.entities {
			g, ok := e.(*guard)
			if !ok || g.hp == 0 {
				continue
			}
			if d.name == "crypt" && d.saved == nil && d.world.Len() == 8 && g.hp == 2 {
				data := d.snapshot()
				d.saved = &data
				if err := writeSave(d.slot, data); err != nil {
					d.t.Fatal(err)
				}
			}
			// Stay in melee range while the normal animation and damage logic run.
			d.p.move([2]float32{g.sprite.Pos.X() - 85 - d.p.Pos.X(), g.sprite.Pos.Y() - d.p.Pos.Y()})
			if d.p.swing == nil || !d.p.swing.IsPlaying {
				d.p.aimAt(d.camera.WorldToScreen(g.sprite.Pos.Vec2()))
				d.p.swing = d.p.attacks[0]
				d.p.swing.PlayOnce()
			}
			d.testScene.Update(dt)
			if d.p.health.hp == 0 || d.roomTicks > 1800 {
				d.t.Fatalf("combat stalled in %s", d.name)
			}
			return
		}
		if !d.won() {
			x, y := d.doors[1].trigger.Bounds.Center()
			d.p.move([2]float32{float32(x) - d.p.Pos.X(), float32(y) - d.p.Pos.Y()})
			if !d.doors[1].near() || d.doors[1].locked() {
				d.t.Fatal("exit inaccessible after combat")
			}
			d.followPlayer()
		}
		return
	}
	if d.roomTicks == 1 && d.name == "hall" {
		d.p.move([2]float32{300, 100})
		if d.p.motion.BlockedX || d.p.motion.BlockedY {
			d.t.Fatal("route to pickup blocked")
		}
	} else if d.roomTicks == 2 {
		x, y := d.doors[0].trigger.Bounds.Center()
		d.p.move([2]float32{float32(x) - d.p.Pos[0], float32(y) - d.p.Pos[1]})
		if !d.doors[0].near() {
			d.t.Fatalf("door unreachable in %s", d.name)
		}
	}
	d.testScene.Update(dt)
	if d.roomTicks == 2 {
		p := d.camera.WorldToScreen(d.p.Pos.Vec2())
		if p.X() < 0 || p.X() >= engine.ScreenW || p.Y() < 0 || p.Y() >= engine.ScreenH {
			d.t.Fatalf("player outside viewport: %v", p)
		}
		cursor := d.camera.ScreenToWorld(p)
		if !d.doors[0].trigger.Bounds.Contains(cursor.X(), cursor.Y()) {
			d.t.Fatal("door hit test disagrees with projected player")
		}
	}
	if d.roomTicks == 1 && d.name == "hall" {
		if d.world.Len() != 4 {
			d.t.Fatal("pickup was not collected")
		}
		if d.visits == 1 {
			d.collections++
		}
		if !d.inventory["figurine"] || d.doors[0].locked() {
			d.t.Fatal("vault still locked")
		}
	}
}

func (d *demoCheck) fighting() bool {
	return d.name == "vault" && d.visits == 6 || d.name == "crypt" || d.name == "sanctum"
}

func (d *demoCheck) Draw() {
	if err := gl.GetError(); err != gl.NO_ERROR {
		d.t.Fatalf("OpenGL error %#x after frame %d", err, d.frames)
	}
	if d.roomFrames > 0 && d.game.FrameTime() <= 0 {
		d.t.Fatal("missing frame time")
	}
	d.testScene.Draw()
	d.frames++
	d.roomFrames++
	if d.roomFrames >= 12 && d.roomTicks >= 6 {
		if d.won() {
			d.restart()
		} else if d.fighting() {
			if len(d.doors) > 1 && !d.doors[1].locked() && d.doors[1].near() {
				d.doors[1].use()
			}

		} else {
			d.doors[0].use()
		}
	}
}

func TestRoomReentry(t *testing.T) {
	var s testScene
	s.p.body.Solid = engine.Solid{Bounds: engine.NewCollider(64, 64, 0, 0), Layer: playerLayer}
	objects, err := engine.LoadMapObjects("res/test.tmx", 2)
	if err != nil {
		t.Fatal(err)
	}
	s.spawn, err = objects.SpawnPoint("start")
	if err != nil {
		t.Fatal(err)
	}
	s.inventory = make(map[string]bool)
	s.rooms = map[string]engine.Scene{"vault": &testScene{}}
	for _, o := range objects {
		if o.Class == "Door" {
			if _, err := s.factories()["Door"](o); err != nil {
				t.Fatal(err)
			}
		}
	}
	if !s.doors[0].locked() {
		t.Fatal("vault starts unlocked")
	}
	item := &pickup{name: "figurine", inventory: s.inventory, player: &s.p}
	item.sprite.Width, item.sprite.Height = 32, 32
	s.entities = []engine.Entity{item}
	for visit := range 100 {
		s.spawnEntities()
		if visit == 0 {
			if s.world.Len() != 2 {
				t.Fatal("expected player and pickup on entry")
			}
			s.p.move([2]float32{-500, -200})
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

func TestVaultCombat(t *testing.T) {
	var s testScene
	s.p.health = &health{hp: maxHP}
	s.p.body.Bounds = engine.NewCollider(64, 64, 0, 0)
	g := &guard{player: &s.p, spawn: engine.MapObject{X: 151}}
	g.reset()
	s.entities = []engine.Entity{g}
	s.spawnEntities()
	s.p.strike = true
	g.Update(time.Second)
	if g.sprite.Pos.X() != 56 || g.hp != 3 {
		t.Fatal("guard should approach from outside melee range")
	}
	s.p.left = true
	g.Update(time.Millisecond)
	g.Update(time.Millisecond)
	if g.hp != 3 || s.p.health.hp != maxHP-1 {
		t.Fatal("backwards swing or damage cooldown failed")
	}
	s.p.health.cooldown = 0
	s.p.strike = false
	g.Update(time.Millisecond)
	if s.p.health.hp != maxHP-2 {
		t.Fatal("guard did not attack again")
	}
	s.p.left = false
	s.p.strike = true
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
	p := Player{camera: &camera, health: &health{hp: maxHP}, strike: true}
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
