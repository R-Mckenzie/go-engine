package engine

import "github.com/go-gl/mathgl/mgl32"

// Vec2 is a 2D vector in world or logical screen pixels.
type Vec2 = mgl32.Vec2

// Vec3 is an RGB colour or 3D vector.
type Vec3 = mgl32.Vec3

// Color is an RGBA colour with normalized [0, 1] components.
type Color = mgl32.Vec4

// RGBA converts 8-bit RGBA channels to a normalized engine Color.
func RGBA(r, g, b, a uint8) Color {
	return Color{float32(r) / 255, float32(g) / 255, float32(b) / 255, float32(a) / 255}
}

// HexAlpha converts a 0xRRGGBB value and normalized alpha [0, 1] to a Color.
func HexAlpha(rgb uint32, alpha float32) Color {
	return Hex(rgb).Vec4(alpha)
}
