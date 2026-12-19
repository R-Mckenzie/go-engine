package engine

import (
	"fmt"

	"github.com/go-gl/mathgl/mgl32"
)

// ManagedSprite is updated and drawn by its scene or by its caller. Scale multiplies
// native dimensions around the centre. SortOffset is in world pixels.
type ManagedSprite struct {
	spriteEffects
	sprite                   Sprite
	handle                   *EntityHandle
	position                 mgl32.Vec2
	Scale, Layer, SortOffset float32
	FlipX                    bool // Mirror the selected frame around its centre.
	animation                Animation
	revision                 uint64

	// OnFrame runs after entering each crossed frame, including zero on
	// wraparound. Starting playback does not emit an event. Removing,
	// stopping, restarting or switching clips cancels the rest of the tick.
	OnFrame func(index int)
	// OnComplete runs once after the last frame of a one-shot has elapsed.
	OnComplete func()
}

// Sprite loads a centred sprite at the origin on actor layer 10. Matching
// _n.png and _e.png siblings supply normals and emission at unit strength.
func (s *Scene2D) Sprite(path string) (*ManagedSprite, error) {
	return s.SpriteWithMaterial(path, MaterialOptions{})
}

// SpriteWithMaterial applies explicit material settings before registration.
func (s *Scene2D) SpriteWithMaterial(path string, opts MaterialOptions) (*ManagedSprite, error) {
	m, err := s.loadSprite(path, opts)
	if err != nil {
		return nil, err
	}
	m.handle = s.World.Spawn(m)
	return m, nil
}

func (s *Scene2D) loadSprite(path string, opts MaterialOptions) (*ManagedSprite, error) {
	if s.assets == nil {
		return nil, fmt.Errorf("load sprite %q: scene must be active", path)
	}
	tex, err := s.assets.Texture(path)
	if err != nil {
		return nil, err
	}
	img := tex.image
	mat, err := s.assets.material(path, img, opts)
	if err != nil {
		return nil, err
	}
	sprite := NewSprite(img.width, img.height, 0, 0, 10, tex, mat.normal)
	sprite.SetEmission(mat.emission, 1)
	return newManagedSprite(sprite), nil
}

func (s *Scene2D) spawnSprite(sprite Sprite) *ManagedSprite {
	m := newManagedSprite(sprite)
	m.handle = s.World.Spawn(m)
	return m
}

// At sets the centre in world pixels.
func (m *ManagedSprite) At(x, y float32) { m.position = mgl32.Vec2{x, y} }

// Position returns the world-space centre.
func (m *ManagedSprite) Position() mgl32.Vec2 { return m.position }

// Remove unregisters the sprite. Shared textures remain valid until scene exit.
func (m *ManagedSprite) Remove() {
	m.clearPlayback()
	if m.handle != nil {
		m.handle.Remove()
	}
}

func (m *ManagedSprite) clearPlayback() {
	m.spriteEffects = spriteEffects{}
	m.animation = Animation{}
	m.OnFrame, m.OnComplete = nil, nil
}

func (m *ManagedSprite) Draw() {
	s := m.sprite
	s.effects = mgl32.Vec2{m.transparency.Value(), m.flash.Value()}
	if m.FlipX {
		uv := &s.texture.texCoords
		uv[0], uv[1] = uv[1], uv[0]
	}
	s.Pos = mgl32.Vec3{m.position.X(), m.position.Y(), m.Layer}
	// Transform.Scale also scales translation. Resize the local quad instead.
	s.Width *= m.Scale
	s.Height *= m.Scale
	s.SortOffset = m.SortOffset
	Renderer.PushItem(s)
}

func newManagedSprite(sprite Sprite) *ManagedSprite {
	return &ManagedSprite{sprite: sprite, Scale: 1, Layer: sprite.Pos[2]}
}
