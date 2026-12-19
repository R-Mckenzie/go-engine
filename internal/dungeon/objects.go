package dungeon

import (
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
	"github.com/go-gl/mathgl/mgl32"
)

type pickup struct {
	normalPath string
	name       string
	inventory  map[string]bool
	sprite     engine.Sprite
	player     *player
	handle     *engine.EntityHandle
}

func (p *pickup) trigger() engine.Trigger {
	bounds := engine.NewCollider(int(p.sprite.Width), int(p.sprite.Height), int(p.sprite.Pos[0]), int(p.sprite.Pos[1]))
	return engine.Trigger{Bounds: bounds, Mask: playerLayer}
}

func (p *pickup) DrawDebug(d *engine.DebugOverlay) { d.Trigger(p.trigger()) }

func (p *pickup) Update(time.Duration) {
	contact := p.trigger().Check(p.player.motion)
	if contact.Entered || contact.Inside {
		p.inventory[p.name] = true
		p.handle.Remove()
	}
}

func (p *pickup) Draw() { engine.Renderer.PushItem(p.sprite) }

type door struct {
	sprite    engine.Sprite
	clearRoom bool
	requires  string
	room      *room
	target    *room
	trigger   engine.Trigger
}

func (d *door) near() bool { return d.trigger.Check(d.room.player.motion).Inside }

func (d *door) locked() bool {
	if d.clearRoom {
		for _, e := range d.room.entities {
			if g, ok := e.(*guard); ok && g.hp > 0 {
				return true
			}
		}
	}
	return d.requires != "" && !d.room.inventory[d.requires]
}

func (d *door) use() {
	if d.near() && !d.locked() && d.room.player.health.hp > 0 && !d.room.won() {
		d.room.switchTo(d.target)
	}
}

func (d *door) Update(time.Duration) {
	if click, ok := engine.Input.MousePressPosition(engine.MouseLeft); ok {
		point := d.room.camera.ScreenToWorld(click)
		if d.trigger.Bounds.Contains(point.X(), point.Y()) {
			d.use()
		}
	} else if engine.Input.ActionOnce("interact") {
		d.use()
	}
}

func (d *door) DrawDebug(overlay *engine.DebugOverlay) { overlay.Trigger(d.trigger) }

func (d *door) Draw() {
	engine.Renderer.PushItem(d.sprite)
	x, y := d.trigger.Bounds.Center()
	engine.Renderer.PushLight(engine.NewLight(float32(x), float32(y), 50, 0, 1, 0.6, 0.3, 0.3, 0.3, 2))
}

func (d *door) prompt(view engine.Camera2D) {
	wx, wy := d.trigger.Bounds.Center()
	pos := view.WorldToScreen(mgl32.Vec2{float32(wx), float32(wy)})
	sx, sy := pos.X(), pos.Y()
	if !d.near() {
		if sx >= 0 && sx <= width && sy >= 0 && sy <= height {
			sx = max(62, min(width-62, sx))
			sy = max(92, min(height-28, sy))
			frame(sx-54, sy-17, 108, 34)
			engine.UI.CenterLabel(d.target.name, sx, sy, 22, ivory)
		}
		return
	}
	sx = max(104, min(width-104, sx))
	y := sy - 90
	if y < 82 {
		y = sy + 46
	}
	y = max(82, min(height-56, y))
	frame(sx-96, y, 192, 44)
	if d.locked() {
		label := "Need " + d.requires
		if d.clearRoom {
			label = "Defeat guards"
		}
		engine.UI.CenterLabel(label, sx, y+22, 22, gold)
		return
	}
	hover, clicked := engine.UI.Region(sx-96, y, 192, 44)
	tint := mint
	if hover {
		tint = ivory
	}
	engine.UI.CenterLabel("E   Enter", sx, y+22, 24, tint)
	if clicked {
		d.use()
	}
}
