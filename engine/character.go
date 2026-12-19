package engine

import (
	"fmt"
	"math"
	"time"

	"github.com/go-gl/mathgl/mgl32"
)

// MoveActions reads four named Input bindings. Opposite directions cancel.
type MoveActions struct {
	Left, Right, Up, Down string
}

// DefaultMoveActions binds WASD, arrow keys and gamepad directions to standard
// movement action names on [Input] and returns the configured [MoveActions].
func DefaultMoveActions() MoveActions {
	m := MoveActions{Left: "moveLeft", Right: "moveRight", Up: "moveUp", Down: "moveDown"}
	m.BindDefaults()
	return m
}

// BindDefaults binds WASD, arrow keys and gamepad directions to a's action names on [Input].
func (a MoveActions) BindDefaults() {
	if Input == nil {
		return
	}
	Input.Bind(a.Left, KeyA, KeyLeft, PadLeft)
	Input.Bind(a.Right, KeyD, KeyRight, PadRight)
	Input.Bind(a.Up, KeyW, KeyUp, PadUp)
	Input.Bind(a.Down, KeyS, KeyDown, PadDown)
}

// Direction returns digital axes for Character.Walk. Bind keyboard and gamepad
// controls to the same action names to share a movement controller.
func (a MoveActions) Direction() mgl32.Vec2 {
	axis := func(negative, positive string) float32 {
		var v float32
		if Input.ActionDown(negative) {
			v--
		}
		if Input.ActionDown(positive) {
			v++
		}
		return v
	}
	return mgl32.Vec2{axis(a.Left, a.Right), axis(a.Up, a.Down)}
}

// CharacterOptions uses clips from Scene2D.LoadClip. Collider dimensions and
// FootOffset are world pixels, independent of sprite scale. Positive offsets
// put the collider center below the sprite center.
type CharacterOptions struct {
	Idle, Run                     *SpriteClip
	ColliderWidth, ColliderHeight int
	FootOffset                    int
	Speed                         float32 // World pixels per second.
}

// Character keeps a managed sprite aligned with a kinematic body. Use At
// and Walk to move it. The scene owns animation, drawing and removal.
type Character struct {
	Sprite  *ManagedSprite
	Body    KinematicBody
	scene   *Scene2D
	opts    CharacterOptions
	running bool
}

// Character registers one idle sprite. Place it at a clear location with At.
// The body collides with map walls by default. Set Body.Layer and Body.Mask
// to interact with triggers and other solids.
func (s *Scene2D) Character(opts CharacterOptions) (*Character, error) {
	if opts.Idle == nil || opts.Run == nil || !s.hasClip(opts.Idle) || !s.hasClip(opts.Run) {
		return nil, fmt.Errorf("character: Idle and Run must be clips loaded in this scene")
	}
	if opts.ColliderWidth <= 0 || opts.ColliderHeight <= 0 {
		return nil, fmt.Errorf("character: ColliderWidth and ColliderHeight must be positive, got %dx%d", opts.ColliderWidth, opts.ColliderHeight)
	}
	if !(opts.Speed > 0 && opts.Speed <= math.MaxFloat32) {
		return nil, fmt.Errorf("character: Speed must be finite and positive, got %g", opts.Speed)
	}
	c := &Character{scene: s, opts: opts, Sprite: s.spawnSprite(opts.Idle.sprite)}
	c.Body.Mask = MapLayer
	c.Body.Bounds = NewCollider(opts.ColliderWidth, opts.ColliderHeight, 0, opts.FootOffset)
	c.Sprite.SortOffset = float32(opts.FootOffset)
	c.Sprite.SetClip(opts.Idle)
	c.Sprite.Play()
	return c, nil
}

func (s *Scene2D) hasClip(clip *SpriteClip) bool {
	for _, loaded := range s.clips {
		if loaded == clip {
			return true
		}
	}
	return false
}

func (c *Character) managedSprite() *ManagedSprite {
	if c == nil {
		return nil
	}
	return c.Sprite
}

// Position returns the world-space centre of the character's sprite.
func (c *Character) Position() Vec2 { return c.Sprite.Position() }

// Remove unregisters the character's sprite from the scene.
func (c *Character) Remove() { c.Sprite.Remove() }

// At teleports the sprite center and clears fractional movement.
func (c *Character) At(x, y int) {
	c.Body.SetPos(x, y+c.opts.FootOffset)
	c.Sprite.At(float32(x), float32(y))
}

// Walk moves at the configured speed in any nonzero direction. Call once per
// fixed update, passing a zero vector to stand still. Horizontal intent sets
// facing. A fully blocked character returns to idle.
func (c *Character) Walk(direction mgl32.Vec2, dt time.Duration, solids ...Solid) Motion {
	if direction.X() != 0 {
		c.Sprite.FlipX = direction.X() < 0
	}
	var delta mgl32.Vec2
	if length := direction.Len(); dt > 0 && length > 0 {
		delta = direction.Mul(c.opts.Speed * float32(dt.Seconds()) / length)
	}
	motion := c.Body.Move(delta, c.scene.Map, solids...)
	x, y := motion.End.Center()
	c.Sprite.At(float32(x), float32(y-c.opts.FootOffset))
	running := motion.End != motion.Start
	if !running && ((!motion.BlockedX && delta.X() != 0) || (!motion.BlockedY && delta.Y() != 0)) {
		// Fractional travel can take several ticks per pixel. Check whether
		// the next pixel is clear without spending the body's remainder.
		probe := c.Body
		probe.remainder = mgl32.Vec2{}
		for i, v := range delta {
			if v != 0 {
				delta[i] = float32(math.Copysign(1, float64(v)))
			}
		}
		running = probe.Move(delta, c.scene.Map, solids...).End != motion.End
	}
	if running != c.running {
		c.running = running
		clip := c.opts.Idle
		if running {
			clip = c.opts.Run
		}
		c.Sprite.SetClip(clip)
		c.Sprite.Play()
	}
	return motion
}
