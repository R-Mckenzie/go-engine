package dungeon

import (
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
)

const maxHP = 5

type hitEffects struct {
	strikes, damage engine.Sparks
	shake           engine.CameraShake
}

func (e *hitEffects) update(dt time.Duration) {
	e.strikes.Update(dt)
	e.damage.Update(dt)
	e.shake.Update(dt)
}

type health struct {
	hp       int
	cooldown time.Duration
}

type guard struct {
	player *player
	spawn  engine.MapObject
	sprite engine.Sprite
	body   engine.KinematicBody
	hp     int
	handle *engine.EntityHandle
}

func (g *guard) boss() bool { return g.spawn.Class == "Warden" }

func (g *guard) maxHP() int {
	if g.boss() {
		return 8
	}
	return 3
}

func (g *guard) reset() {
	g.hp = g.maxHP()
	g.body = engine.KinematicBody{Solid: engine.Solid{Bounds: engine.NewCollider(48, 48, g.spawn.X, g.spawn.Y)}, Mask: engine.MapLayer}
	g.sprite.Pos[0], g.sprite.Pos[1] = float32(g.spawn.X), float32(g.spawn.Y)
}

func (g *guard) Update(dt time.Duration) {
	p := g.player
	if p.health.hp == 0 || g.hp == 0 {
		return
	}
	delta := p.Pos.Vec2().Sub(g.sprite.Pos.Vec2())
	distance := delta.Len()
	if p.strike && distance <= 100 && delta.Dot(p.attackDirection()) <= 0 {
		g.hp--
		p.effects.strikes.Burst(g.sprite.Pos.Vec2(), 14)
		p.effects.shake.Kick(3, 130*time.Millisecond)
		if g.hp == 0 {
			g.handle.Remove()
		}
		return
	}
	if distance > 56 {
		speed := float32(95)
		if g.boss() && g.hp <= 4 {
			speed = 180
		}
		step := min(distance-56, speed*float32(dt.Seconds()))
		g.body.Move(delta.Normalize().Mul(step), p.tileMap)
		x, y := g.body.Bounds.Center()
		g.sprite.Pos[0], g.sprite.Pos[1] = float32(x), float32(y)
	} else if p.health.cooldown <= 0 {
		damage := 1
		if g.boss() {
			damage = 2
		}
		p.health.hp = max(0, p.health.hp-damage)
		p.health.cooldown = time.Second
		p.effects.damage.Burst(p.Pos.Vec2(), 18)
		p.effects.shake.Kick(float32(5+damage), 220*time.Millisecond)
	}
}

func (g *guard) Draw() {
	engine.Renderer.PushItem(g.sprite)
	engine.Renderer.PushLight(engine.NewLight(g.sprite.Pos.X(), g.sprite.Pos.Y(), 50, 1, 0.15, 0.05, 0.3, 0.3, 0.3, 2))
}

func (g *guard) DrawDebug(d *engine.DebugOverlay) { d.Collider(g.body.Bounds) }
