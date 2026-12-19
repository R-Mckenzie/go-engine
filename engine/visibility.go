package engine

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
)

type viewport struct {
	left, top, right, bottom float32
}

func cameraBounds(c Camera) viewport {
	switch cam := c.(type) {
	case Camera2D:
		a := cam.ScreenToWorld(mgl32.Vec2{})
		b := cam.ScreenToWorld(mgl32.Vec2{ScreenW, ScreenH})
		return viewport{a.X(), a.Y(), b.X(), b.Y()}
	case *Camera2D:
		if cam == nil {
			return viewport{}
		}
		return cameraBounds(*cam)
	default:
		// Custom view matrices may rotate or shear the world.
		return viewport{}
	}
}

func (v viewport) valid() bool { return v.right > v.left && v.bottom > v.top }

func (v viewport) intersects(left, top, right, bottom float32) bool {
	return !v.valid() || left < v.right && right > v.left && top < v.bottom && bottom > v.top
}

func abs32(x float32) float32 { return max(x, -x) }

func (v viewport) seesSprite(m mgl32.Mat4, w, h float32) bool {
	// Project both local half axes to enclose rotated and mirrored quads.
	dx := (abs32(m[0]*w) + abs32(m[4]*h)) / 2
	dy := (abs32(m[1]*w) + abs32(m[5]*h)) / 2
	return v.intersects(m[12]-dx, m[13]-dy, m[12]+dx, m[13]+dy)
}

func (v viewport) seesLight(l Light) bool {
	p, f, c := l.position, l.Falloffs, l.Colour
	if c[3] == 0 {
		return false
	}
	if !v.valid() {
		return true
	}
	dx := max(v.left-p[0], p[0]-v.right, 0)
	dy := max(v.top-p[1], p[1]-v.bottom, 0)
	if l.radius > 0 {
		return dx*dx+dy*dy < 4*l.radius*l.radius
	}
	if f[0] < 0 || f[1] < 0 || f[2] < 0 {
		return true
	}
	if dx == 0 && dy == 0 {
		return true
	}
	// Bound the fragment shader's strongest channel at the nearest pixel,
	// assuming a perfectly aligned normal. Ignore contributions below 1/255.
	d2 := dx*dx + dy*dy + p[2]*p[2]
	denom := f[0] + f[1]*float32(math.Sqrt(float64(d2))) + f[2]*d2
	peak := max(abs32(c[0]), abs32(c[1]), abs32(c[2])) * abs32(c[3])
	return denom <= 255*1000*peak
}
