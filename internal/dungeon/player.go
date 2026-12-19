package dungeon

import (
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
	"github.com/go-gl/mathgl/mgl32"
)

const playerLayer = engine.MapLayer << 1
const attackFrameWidth = 72 // Extra space on both sides keeps the hero centered when mirrored.

type player struct {
	effects      hitEffects
	camera       *engine.Camera2D
	aim          mgl32.Vec2
	health       *health
	attack       *engine.ManagedSprite
	swinging     bool
	left, strike bool
	engine.Sprite
	body    engine.KinematicBody
	motion  engine.Motion
	speed   float32
	tileMap *engine.Tilemap
}

func newPlayer(tileMap *engine.Tilemap, texture engine.Texture) player {
	return player{
		Sprite: engine.NewSprite(64, 64, 0, 0, 10, texture, nil),
		body: engine.KinematicBody{
			Solid: engine.Solid{Bounds: engine.NewCollider(64, 64, 0, 0), Layer: playerLayer},
			Mask:  engine.MapLayer,
		},
		speed:   300, // pixels per second
		tileMap: tileMap,
	}
}

func (p *player) Draw() {
	if !p.swinging {
		engine.Renderer.PushItem(p.Sprite)
		return
	}
	p.attack.At(p.Pos.X(), p.Pos.Y())
	p.attack.Draw()
	if p.attack.FrameIndex() == 2 {
		tip := p.Pos.Vec2().Add(p.attackDirection().Mul(68))
		engine.Renderer.PushLight(engine.NewLight(tip.X(), tip.Y(), 24, 1, 0.85, 0.5, 0.3, 0.5, 0.6, 2))
	}
}

func (p *player) aimAt(screen mgl32.Vec2) {
	p.aim = p.camera.ScreenToWorld(screen).Sub(p.Pos.Vec2())
	if p.aim.Len() > 0 {
		p.aim = p.aim.Normalize()
	}
	if p.aim.X() != 0 {
		p.left = p.aim.X() < 0
	}
}

func (p *player) attackDirection() mgl32.Vec2 {
	if p.aim != (mgl32.Vec2{}) {
		return p.aim
	}
	if p.left {
		return mgl32.Vec2{-1, 0}
	}
	return mgl32.Vec2{1, 0}
}

func (p *player) startAttack() {
	p.swinging = true
	p.attack.FlipX = p.left
	p.attack.PlayOnce()
}

func (p *player) Update(dt time.Duration) {
	p.strike = false
	if p.swinging && !p.attack.IsPlaying() {
		p.swinging = false
	}
	if !p.swinging {
		if engine.Input.ActionDown("moveLeft") {
			p.left = true
		} else if engine.Input.ActionDown("moveRight") {
			p.left = false
		}
		if engine.Input.ActionOnce("attack") {
			p.aim = mgl32.Vec2{}
			if click, ok := engine.Input.MousePressPosition(engine.MouseRight); ok {
				p.aimAt(click)
			}
			p.startAttack()
		}
	}
	if p.swinging {
		p.attack.Update(dt)
		p.move(mgl32.Vec2{})
		return
	}
	move := movement.Direction()
	if move.Len() > 0 {
		move = move.Normalize()
	}

	p.move(move.Mul(p.speed * float32(dt.Seconds())))
}

func (p *player) move(delta mgl32.Vec2) {
	p.motion = p.body.Move(delta, p.tileMap)
	x, y := p.body.Bounds.Center()
	p.Pos[0], p.Pos[1] = float32(x), float32(y)
}

func (p *player) DrawDebug(d *engine.DebugOverlay) { d.Collider(p.body.Bounds) }

// The room selects the movement animation after the world has updated.
func (p *player) animate(animator *engine.Animator, dt time.Duration) {
	if p.swinging {
		animator.Current = nil
		return
	}
	if engine.Input.ActionDown("moveLeft") || engine.Input.ActionDown("moveRight") ||
		engine.Input.ActionDown("moveUp") || engine.Input.ActionDown("moveDown") {
		if p.left {
			animator.Trigger("run_left")
		} else {
			animator.Trigger("run_right")
		}
	} else if p.left {
		animator.Trigger("idle_left")
	} else {
		animator.Trigger("idle")
	}
	animator.Update(dt)
	if animator.Current.Changed {
		p.Sprite.SetTexture(animator.Frame())
	}
}
