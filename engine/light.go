package engine

import (
	"math"
	"time"

	"github.com/go-gl/mathgl/mgl32"
)

// Light describes a point light submitted for one draw.
type Light struct {
	Colour   mgl32.Vec4
	Falloffs mgl32.Vec3
	position mgl32.Vec3
	radius   float32
}

// NewLight places a light at world coordinates x, y and height z in pixels.
// The RGB components are multiplied by intensity. The default shader scales
// brightness by 1000 / (f1 + f2*d + f3*d*d) at distance d from the light.
// Use positive falloff coefficients to keep the denominator above zero.
func NewLight(x, y, z, r, g, b, f1, f2, f3, intensity float32) Light {
	colour := mgl32.Vec4{r, g, b, intensity}

	return Light{
		position: mgl32.Vec3{x, y, z},
		Colour:   colour,
		Falloffs: mgl32.Vec3{f1, f2, f3},
	}
}

// RGB converts 8-bit colour channels to normalized engine colour.
func RGB(r, g, b uint8) mgl32.Vec3 {
	return mgl32.Vec3{float32(r) / 255, float32(g) / 255, float32(b) / 255}
}

// Hex converts a 0xRRGGBB value to normalized engine colour.
func Hex(rgb uint32) mgl32.Vec3 { return RGB(uint8(rgb>>16), uint8(rgb>>8), uint8(rgb)) }

// Dusk gives the scene cool, dim ambient lighting.
func Dusk() Environment { return Environment{Ambient: Hex(0x18203d), Exposure: 2} }

// PointLight sets the centre intensity and height above the scene in pixels.
// On a flat surface brightness falls to 10% at Radius world pixels and
// reaches zero at twice Radius. Nonpositive height, radius or intensity
// disables the light. Flicker is the fractional variation from 0 to 1.
type PointLight struct {
	Colour                    mgl32.Vec3
	Radius, Intensity, Height float32
	Flicker                   float32
}

// Lantern returns a steady warm light.
func Lantern() PointLight {
	return PointLight{Colour: Hex(0xffb766), Radius: 155, Intensity: 1, Height: 65}
}

// Torch returns a flickering orange light.
func Torch() PointLight {
	return PointLight{Colour: Hex(0xff8833), Radius: 120, Intensity: 1.1, Height: 48, Flicker: 0.16}
}

// ManagedLight belongs to one scene entry. Its settings remain editable.
type ManagedLight struct {
	PointLight
	position, offset mgl32.Vec2
	target           *ManagedSprite
	removed          bool
}

// Light registers a copy of the settings at the origin. Lights are submitted
// in creation order after the scene's explicit Lights.
func (s *Scene2D) Light(settings PointLight) *ManagedLight {
	l := &ManagedLight{PointLight: settings}
	s.lights = append(s.lights, l)
	return l
}

// At detaches the light and sets its base position in world pixels.
func (l *ManagedLight) At(x, y float32) *ManagedLight {
	l.target = nil
	l.position = mgl32.Vec2{x, y}
	return l
}

// AttachTo follows a sprite or character in the same scene until that sprite is removed.
// Removing the sprite also removes its attached lights. Pass nil to detach.
func (l *ManagedLight) AttachTo(target SpriteTarget) *ManagedLight {
	l.target = spriteOf(target)
	return l
}

// Offset sets a displacement from the base or sprite centre, positive Y down.
func (l *ManagedLight) Offset(x, y float32) *ManagedLight {
	l.offset = mgl32.Vec2{x, y}
	return l
}

// OffsetXY returns the current displacement in world pixels, independent of movement.
func (l *ManagedLight) OffsetXY() (x, y float32) { return l.offset.X(), l.offset.Y() }

// Remove permanently stops submitting this light.
func (l *ManagedLight) Remove() { l.removed = true; l.target = nil }

func (l *ManagedLight) submission(elapsed time.Duration, world *World) (Light, bool) {
	if l.removed {
		return Light{}, false
	}
	pos := l.position
	if l.target != nil {
		if l.target.handle == nil || l.target.handle.world != world {
			return Light{}, false
		}
		pos = l.target.Position()
	}
	pos = pos.Add(l.offset)
	return l.AtTime(pos.X(), pos.Y(), elapsed)
}

// AtTime samples a point light for direct renderer submission at simulation
// time elapsed. Disabled lights return false.
func (l PointLight) AtTime(x, y float32, elapsed time.Duration) (Light, bool) {
	for _, v := range [...]float32{x, y, l.Radius, l.Height, l.Intensity, l.Flicker, l.Colour[0], l.Colour[1], l.Colour[2]} {
		if !finite(v) {
			return Light{}, false
		}
	}
	if l.Radius <= 0 || l.Height <= 0 || l.Intensity <= 0 {
		return Light{}, false
	}
	intensity := l.Intensity
	if l.Flicker > 0 {
		t := elapsed.Seconds()
		wave := 0.6*math.Sin(13*t) + 0.4*math.Sin(31*t)
		intensity *= 1 + min(l.Flicker, 1)*float32(wave)
	}
	return Light{position: mgl32.Vec3{x, y, l.Height}, Colour: l.Colour.Vec4(intensity), radius: l.Radius}, true
}

func finite(v float32) bool { return v >= -math.MaxFloat32 && v <= math.MaxFloat32 }
