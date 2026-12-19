package engine

import (
	"math"
	"time"

	"github.com/go-gl/mathgl/mgl32"
)

type Camera interface {
	ViewMatrix() mgl32.Mat4
}

// Camera2D stores the world coordinates of the viewport's top-left corner.
// Its zero value starts at the origin with 1x zoom.
type Camera2D struct {
	X, Y float32
	zoom float32
	// PixelSnap rounds the final translation to logical pixels without
	// changing X and Y. Picking and culling use the same rounded view.
	PixelSnap bool
}

func NewCamera2D(x, y int) Camera2D {
	return Camera2D{X: float32(x), Y: float32(y)}
}

func (c *Camera2D) SetPos(x, y int) {
	c.X, c.Y = float32(x), float32(y)
}

// SetZoom changes the number of logical screen pixels per world pixel.
// Invalid factors leave the zoom unchanged. Call Follow afterwards to recenter.
func (c *Camera2D) SetZoom(factor float32) {
	if factor > 0 && factor <= math.MaxFloat32 && finite(1/factor) {
		c.zoom = factor
	}
}

func (c Camera2D) Zoom() float32 {
	if c.zoom == 0 {
		return 1
	}
	return c.zoom
}

// Follow centers the target within map bounds. Maps smaller than the
// viewport are centered independently on each axis.
func (c *Camera2D) Follow(target mgl32.Vec2, mapWidth, mapHeight int) {
	c.FollowSmooth(target, mapWidth, mapHeight, 0, 0)
}

// FollowSmooth tracks a target over one fixed step. HalfLife is the time to
// halve the remaining distance. A nonpositive half-life follows immediately.
// Pass a negative map dimension for an unbounded axis.
func (c *Camera2D) FollowSmooth(target mgl32.Vec2, mapWidth, mapHeight int, dt, halfLife time.Duration) {
	weight := float32(1)
	if halfLife > 0 {
		weight = float32(-math.Expm1(-math.Ln2 * float64(max(dt, 0)) / float64(halfLife)))
	}
	axis := func(current, pos, screen float32, size int) float32 {
		span := screen / c.Zoom()
		goal := pos - span/2
		if size >= 0 {
			limit := float32(size) - span
			if limit <= 0 {
				return limit / 2
			}
			goal = min(max(goal, 0), limit)
			current = min(max(current, 0), limit)
		}
		if weight == 1 {
			return goal
		}
		return current + (goal-current)*weight
	}
	c.X = axis(c.X, target.X(), ScreenW, mapWidth)
	c.Y = axis(c.Y, target.Y(), ScreenH, mapHeight)
}

func (c Camera2D) screenOffset() mgl32.Vec2 {
	offset := mgl32.Vec2{c.X, c.Y}.Mul(c.Zoom())
	if c.PixelSnap {
		for i, value := range offset {
			offset[i] = float32(math.Round(float64(value)))
		}
	}
	return offset
}

// ScreenToWorld accepts logical coordinates such as Input.MousePosition().
func (c Camera2D) ScreenToWorld(screen mgl32.Vec2) mgl32.Vec2 {
	return screen.Add(c.screenOffset()).Mul(1 / c.Zoom())
}

// WorldToScreen projects a world point into the UI's logical coordinates.
func (c Camera2D) WorldToScreen(world mgl32.Vec2) mgl32.Vec2 {
	return world.Mul(c.Zoom()).Sub(c.screenOffset())
}

func (c Camera2D) ViewMatrix() mgl32.Mat4 {
	offset := c.screenOffset()
	view := mgl32.Scale3D(c.Zoom(), c.Zoom(), 1)
	view[12], view[13], view[14] = -offset.X(), -offset.Y(), -10
	return view
}
