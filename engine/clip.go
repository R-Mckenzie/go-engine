package engine

import (
	"fmt"
	"time"
)

// Clip describes a row-major sprite sheet. FrameWidth and FrameHeight are
// pixels per cell. Frames defaults to all cells. FPS must be positive.
type Clip struct {
	FrameWidth, FrameHeight int
	Frames, FPS             int
	Material                MaterialOptions
}

type clipKey struct {
	path string
	clip Clip
}

// SpriteClip holds shared frame textures and material for the lifetime of its assets.
// Load clips during setup and switch them with [ManagedSprite.SetClip].
type SpriteClip struct {
	sprite    Sprite
	animation Animation
}

// LoadClip validates and caches a sheet without spawning an actor.
func (s *Scene2D) LoadClip(path string, clip Clip) (*SpriteClip, error) {
	if s.assets == nil {
		return nil, fmt.Errorf("load clip %q: scene must be active", path)
	}
	key := clipKey{path, clip}
	if cached := s.clips[key]; cached != nil {
		return cached, nil
	}
	result, err := s.assets.LoadClip(path, clip)
	if err != nil {
		return nil, err
	}
	if s.clips == nil {
		s.clips = make(map[clipKey]*SpriteClip)
	}
	s.clips[key] = result
	return result, nil
}

// LoadClip builds a reusable clip for caller-owned sprites. Keep it only
// while these assets are loaded. Scene2D.LoadClip also caches the clip.
func (assets *Assets) LoadClip(path string, clip Clip) (*SpriteClip, error) {
	w, h := clip.FrameWidth, clip.FrameHeight
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("load clip %q: FrameWidth and FrameHeight must be positive, got %dx%d", path, w, h)
	}
	if clip.FPS <= 0 || clip.FPS > int(time.Second) {
		return nil, fmt.Errorf("load clip %q: FPS must be between 1 and %d, got %d", path, int(time.Second), clip.FPS)
	}
	img, err := assets.Image(path)
	if err != nil {
		return nil, err
	}
	width, height := int(img.width), int(img.height)
	if width <= 0 || height <= 0 || width%w != 0 || height%h != 0 {
		return nil, fmt.Errorf("load clip %q: FrameWidth %d and FrameHeight %d must divide the %dx%d sheet exactly", path, w, h, width, height)
	}
	cols, rows := width/w, height/h
	if clip.Frames < 0 || clip.Frames > cols*rows {
		return nil, fmt.Errorf("load clip %q: Frames must be 0 (all) or 1 to %d, got %d", path, cols*rows, clip.Frames)
	}
	mat, err := assets.material(path, img, clip.Material)
	if err != nil {
		return nil, err
	}
	a := NewAnimation(img, clip.FPS, cols, rows, w, h, false)
	if clip.Frames > 0 {
		a.frames = clip.Frames
	}
	sprite := NewSprite(float32(w), float32(h), 0, 0, 10, a.Frame(), mat.normal)
	sprite.SetEmission(mat.emission, 1)
	return &SpriteClip{sprite: sprite, animation: *a}, nil
}

// NewSprite creates an unregistered sprite stopped on frame zero.
// Its owner calls Update and Draw. Use Scene2D.AnimatedSprite for automatic
// updates, drawing, camera tracking and attached lights.
func (c *SpriteClip) NewSprite() *ManagedSprite {
	m := &ManagedSprite{Scale: 1, Layer: c.sprite.Pos[2]}
	m.SetClip(c)
	return m
}

// SpawnClip registers a sprite from a clip loaded with [Scene2D.LoadClip],
// stopped on frame zero. Call Play or PlayOnce to start playback.
func (s *Scene2D) SpawnClip(clip *SpriteClip) *ManagedSprite {
	if clip == nil {
		panic("engine: nil clip")
	}
	m := s.spawnSprite(clip.sprite)
	m.SetClip(clip)
	return m
}

// AnimatedSprite registers a sprite stopped on frame zero. Call Play to loop
// or PlayOnce to hold the last frame after a single pass.
func (s *Scene2D) AnimatedSprite(path string, clip Clip) (*ManagedSprite, error) {
	data, err := s.LoadClip(path, clip)
	if err != nil {
		return nil, err
	}
	return s.SpawnClip(data), nil
}

// SetClip selects frame zero and stops playback. The centre, scale, facing,
// layer, sort offset and callbacks survive the change. Use a clip loaded
// during the current scene entry.
func (m *ManagedSprite) SetClip(clip *SpriteClip) {
	m.sprite = clip.sprite
	m.animation = clip.animation
	m.revision++
}

// PlayClip switches to clip and starts looping playback at frame zero.
func (m *ManagedSprite) PlayClip(clip *SpriteClip) *ManagedSprite {
	m.SetClip(clip)
	m.Play()
	return m
}

// PlayClipOnce switches to clip and starts a single pass at frame zero.
func (m *ManagedSprite) PlayClipOnce(clip *SpriteClip) *ManagedSprite {
	m.SetClip(clip)
	m.PlayOnce()
	return m
}

// Play restarts looping playback at frame zero.
func (m *ManagedSprite) Play() { m.start(false) }

// PlayOnce restarts a single pass at frame zero.
func (m *ManagedSprite) PlayOnce() { m.start(true) }

// Restart starts the current clip again with the same looping mode.
func (m *ManagedSprite) Restart() { m.start(m.animation.once) }

func (m *ManagedSprite) start(once bool) {
	a := &m.animation
	if a.frames == 0 {
		return
	}
	m.revision++
	if once {
		a.PlayOnce()
	} else {
		a.Play()
	}
	m.sprite.SetTexture(a.Frame())
}

// Stop freezes the current frame without firing OnComplete.
func (m *ManagedSprite) Stop() { m.animation.Stop() }

// FrameIndex returns the current zero-based cell index.
func (m *ManagedSprite) FrameIndex() int { return m.animation.FrameIndex() }

// IsPlaying reports whether fixed updates advance this sprite.
func (m *ManagedSprite) IsPlaying() bool { return m.animation.IsPlaying }

// Update advances playback. With a frame listener, visit each boundary
// separately so a callback can interrupt playback before the next event.
func (m *ManagedSprite) Update(dt time.Duration) {
	m.updateEffects(dt)
	a := &m.animation
	revision := m.revision
	for dt > 0 && a.IsPlaying && (m.handle == nil || m.handle.world != nil) {
		step := dt
		if m.OnFrame != nil {
			step = min(dt, a.frameTime-a.elapsed)
		}
		a.Update(step)
		dt -= step
		if !a.Changed {
			return
		}
		m.sprite.SetTexture(a.Frame())
		if !a.IsPlaying {
			if m.OnComplete != nil {
				m.OnComplete()
			}
			return
		}
		if m.OnFrame != nil {
			m.OnFrame(a.FrameIndex())
		}
		if revision != m.revision {
			return
		}
	}
}
