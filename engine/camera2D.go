package engine

import (
	"math"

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
	if factor > 0 && factor <= math.MaxFloat32 {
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
	axis := func(pos, screen float32, size int) float32 {
		span := screen / c.Zoom()
		limit := float32(size) - span
		if limit < 0 {
			return limit / 2
		}
		return min(max(pos-span/2, 0), limit)
	}
	c.X = axis(target.X(), ScreenW, mapWidth)
	c.Y = axis(target.Y(), ScreenH, mapHeight)
}

// ScreenToWorld accepts logical coordinates such as Input.MousePosition().
func (c Camera2D) ScreenToWorld(screen mgl32.Vec2) mgl32.Vec2 {
	return screen.Mul(1 / c.Zoom()).Add(mgl32.Vec2{c.X, c.Y})
}

// WorldToScreen projects a world point into the UI's logical coordinates.
func (c Camera2D) WorldToScreen(world mgl32.Vec2) mgl32.Vec2 {
	return world.Sub(mgl32.Vec2{c.X, c.Y}).Mul(c.Zoom())
}

func (c Camera2D) ViewMatrix() mgl32.Mat4 {
	z := c.Zoom()
	return mgl32.Scale3D(z, z, 1).Mul4(mgl32.Translate3D(-c.X, -c.Y, -10))
}
