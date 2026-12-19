package dungeon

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
	game := engine.CreateGameFS(width, height, os.DirFS("../.."))
	run := newSession(game)
	rooms := make(map[string]*demoCheck)
	for name, scene := range run.rooms {
		rooms[name] = &demoCheck{slot: slot, room: scene, t: t, shared: game.Assets.Len()}
	}
	run.switchTo = func(next *room) { game.SetScene(rooms[next.name]) }
	hall, vault := rooms["hall"], rooms["vault"]
	hall.adjustSetting(menuEffects, -1)
	hall.adjustSetting(menuVSync, 1)
	hall.adjustSetting(menuEdges, 1)
	hall.settings = defaultSettings()
	vault.restoreSettings()
	if hall.settings != (settings{Music: 100, Effects: 90, Edges: true}) || engine.EffectsVolume.Percent() != 90 {
		t.Fatal("settings did not survive reload")
	}
	hall.settings = defaultSettings()
	hall.applySettings()
	checkSword(t, &hall.player)
	game.SetScene(hall)
	game.Run()
	if hall.frames+vault.frames < 120 || hall.ticks+vault.ticks < 60 || hall.collections != 1 || vault.visits != 6 || hall.visits != 7 || rooms["crypt"].visits != 2 || game.Assets.Len() != 0 || game.SceneAssets.Len() != 0 {
		t.Fatalf("demo exited early after %d hall and %d vault visits", hall.visits, vault.visits)
	}
}

func checkSword(t *testing.T, p *player) {
	t.Helper()
	defer func(saved player) { *p = saved }(*p)
	p.left = true
	p.startAttack()
	p.Update(199 * time.Millisecond)
	if p.strike || p.attack.FrameIndex() != 1 || !p.attack.FlipX {
		t.Fatal("expected mirrored windup before 200 ms")
	}
	p.Update(time.Millisecond)
	if !p.strike || p.attack.FrameIndex() != 2 {
		t.Fatal("missing strike at 200 ms")
	}
	for distance, want := range map[int]int{100: 2, 101: 3, -100: 3} {
		g := guard{player: p, spawn: engine.MapObject{X: int(p.Pos.X()) - distance, Y: int(p.Pos.Y())}}
		g.reset()
		g.Update(0)
		if g.hp != want {
			t.Fatalf("guard at %d pixels along swing has %d HP, want %d", distance, g.hp, want)
		}
	}
	p.Update(200 * time.Millisecond)
	if p.strike || p.attack.IsPlaying() || p.attack.FrameIndex() != 3 {
		t.Fatal("expected one strike and completion at 400 ms")
	}
	p.startAttack()
	p.Update(350 * time.Millisecond)
	if !p.strike || p.attack.FrameIndex() != 3 {
		t.Fatal("lost strike when skipping over frame two")
	}
	p.Update(50 * time.Millisecond)
}

type demoCheck struct {
	slot  string
	saved *saveGame
	*room
	t *testing.T

	shared, frames, ticks, visits, collections, roomTicks, roomFrames int
}

func (d *demoCheck) Enter() {
	d.room.Enter()
	d.roomTicks, d.roomFrames = 0, 0
	d.visits++
	levels := [...]float32{1, 2, 4, 0.5}
	d.showDebug = d.visits%2 == 1 || d.visits == 2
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
	d.room.Exit()
	if d.world.Len() != 0 {
		d.t.Fatal("room entities survived exit")
	}
}

func (d *demoCheck) Update(dt time.Duration) {
	d.ticks++
	d.roomTicks++
	if d.name == "hall" && d.visits == 7 {
		if !d.doors[0].locked() || d.player.health.hp != maxHP || d.rooms["sanctum"].warden.hp != 8 {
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
		d.room.Update(dt)
		if !reflect.DeepEqual(*d.saved, d.snapshot()) {
			d.t.Fatal("paused simulation changed")
		}
		if d.roomFrames >= 2 {
			d.selectMenu(menuResume)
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
			d.player.move([2]float32{g.sprite.Pos.X() - 85 - d.player.Pos.X(), g.sprite.Pos.Y() - d.player.Pos.Y()})
			if !d.player.swinging || !d.player.attack.IsPlaying() {
				d.player.aimAt(d.camera.WorldToScreen(g.sprite.Pos.Vec2()))
				d.player.startAttack()
			}
			d.room.Update(dt)
			if d.player.health.hp == 0 || d.roomTicks > 1800 {
				d.t.Fatalf("combat stalled in %s", d.name)
			}
			return
		}
		if !d.won() {
			x, y := d.doors[1].trigger.Bounds.Center()
			d.player.move([2]float32{float32(x) - d.player.Pos.X(), float32(y) - d.player.Pos.Y()})
			if !d.doors[1].near() || d.doors[1].locked() {
				d.t.Fatal("exit inaccessible after combat")
			}
			d.followPlayer()
		}
		return
	}
	if d.roomTicks == 1 && d.name == "hall" {
		d.player.move([2]float32{300, 100})
		if d.player.motion.BlockedX || d.player.motion.BlockedY {
			d.t.Fatal("route to pickup blocked")
		}
	} else if d.roomTicks == 2 {
		x, y := d.doors[0].trigger.Bounds.Center()
		d.player.move([2]float32{float32(x) - d.player.Pos[0], float32(y) - d.player.Pos[1]})
		if !d.doors[0].near() {
			d.t.Fatalf("door unreachable in %s", d.name)
		}
	}
	d.room.Update(dt)
	if d.roomTicks == 2 {
		p := d.camera.WorldToScreen(d.player.Pos.Vec2())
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
	d.room.Draw()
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
