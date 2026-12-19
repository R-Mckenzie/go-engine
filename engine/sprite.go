package engine

import (
	"log"
	"time"

	"github.com/go-gl/mathgl/mgl32"
)

type Sprite struct {
	effects mgl32.Vec2
	Transform
	Width  float32
	Height float32
	// SortOffset moves the Y-sort anchor down from the sprite center in world pixels.
	SortOffset float32
	texture    Texture
	normal     *Texture
	emission   Image
	strength   float32
}

// NewSprite centers a textured rectangle at (x, y) with depth z. Width and
// height are in world pixels. Pass nil for a flat surface.
func NewSprite(width, height, x, y, z float32, texture Texture, normal *Texture) Sprite {
	return Sprite{
		Width:     width,
		Height:    height,
		Transform: NewTransform(x, y, z),
		texture:   texture,
		normal:    normal,
	}
}

func (s *Sprite) SetTexture(texture Texture) {
	s.texture = texture
}

func (s *Sprite) SetNormal(texture *Texture) {
	s.normal = texture
}

// SetEmission samples a glow map using the diffuse atlas coordinates.
// Pass nil or zero strength to disable emission.
func (s *Sprite) SetEmission(texture *Texture, strength float32) {
	s.emission, s.strength = Image{}, 0
	if texture != nil && strength > 0 && finite(strength) {
		s.emission, s.strength = texture.image, strength
	}
}

func (s Sprite) appendItems(items []renderItem, bounds viewport) []renderItem {
	model := GetMatrix(s.Transform)
	if !bounds.seesSprite(model, s.Width, s.Height) {
		return items
	}
	ri := renderItem{
		model: model, effects: s.effects,
		emission: s.emission, strength: s.strength,
		sprite: true, width: s.Width, height: s.Height, uv: s.texture.texCoords,
		transform: s.Transform, image: s.texture.image,
		sortY: s.Pos[1] + s.SortOffset,
	}
	if s.normal != nil {
		ri.normals = s.normal.image
		ri.useNormals = true
	}
	return append(items, ri)
}

type Animator struct {
	Current    *Animation
	animations map[string]*Animation
}

func NewAnimator() Animator {
	animator := Animator{
		animations: make(map[string]*Animation),
	}
	return animator
}

func (a *Animator) Add(animation *Animation, name string) {
	if a.animations == nil {
		a.animations = make(map[string]*Animation)
	}
	a.animations[name] = animation
}

func (a *Animator) Trigger(name string) {
	anim, ok := a.animations[name]
	if !ok {
		log.Println("animation does not exist: ", name)
		return
	}
	// If we're already playing this animation, return
	if a.Current == anim {
		return
	}
	a.Current = anim
	a.Current.Play()
}

func (a *Animator) Frame() Texture {
	if a.Current == nil {
		return Texture{}
	}
	return a.Current.Frame()
}

// Animation tracks playback of a sprite sheet. Use separate instances for
// independently timed sprites, even when they share the same image.
type Animation struct {
	once      bool
	frameTime time.Duration
	IsPlaying bool
	elapsed   time.Duration
	// Spritesheet info
	textures  []Texture
	frames    int
	currIndex int
	Changed   bool
}

// NewAnimation slices a sheet in row-major order. sheetWidth and sheetHeight
// count cells, while spriteWidth and spriteHeight measure one cell in pixels.
// Use positive dimensions and fps. flipX mirrors each frame horizontally.
// Call [Animation.Play] or [Animation.PlayOnce] to start playback.
func NewAnimation(sheet Image, fps, sheetWidth, sheetHeight, spriteWidth, spriteHeight int, flipX bool) *Animation {
	if fps <= 0 || fps > int(time.Second) || sheetWidth <= 0 || sheetHeight <= 0 || spriteWidth <= 0 || spriteHeight <= 0 || sheetWidth > int(^uint(0)>>1)/sheetHeight {
		panic("engine: invalid animation dimensions or frame rate")
	}
	frames := sheetWidth * sheetHeight
	textures := make([]Texture, frames)
	for i := range textures {
		col := float32((i % sheetWidth))
		row := float32(i / sheetWidth)
		textures[i] = NewTextureFromAtlas(sheet, col*float32(spriteWidth), row*float32(spriteHeight), float32(spriteWidth), float32(spriteHeight), flipX)
	}

	animation := &Animation{
		IsPlaying: false,
		frameTime: time.Second / time.Duration(fps),

		textures:  textures,
		frames:    sheetWidth * sheetHeight,
		currIndex: 0,
	}

	return animation
}

func (a *Animator) Update(dt time.Duration) {
	if a.Current != nil {
		a.Current.Update(dt)
	}
}

// Update advances playback by dt, retaining fractional frame time.
func (a *Animation) Update(dt time.Duration) {
	if !a.IsPlaying || dt <= 0 {
		return
	}
	a.elapsed += dt
	if a.elapsed >= a.frameTime {
		next := a.currIndex + int(a.elapsed/a.frameTime)
		if a.once && next >= a.frames {
			a.currIndex = a.frames - 1
			a.Stop()
		} else {
			a.currIndex = next % a.frames
		}
		a.elapsed %= a.frameTime
		a.Changed = true
	}
}

// PlayOnce restarts playback and holds the last frame after completion.
func (a *Animation) PlayOnce() { a.Play(); a.once = true }

// FrameIndex returns the zero-based current frame.
func (a *Animation) FrameIndex() int { return a.currIndex }

// Play restarts a looping clip at frame zero.
func (a *Animation) Play() {
	a.once = false
	a.currIndex = 0
	a.elapsed = 0
	a.IsPlaying = true
	a.Changed = true
}

// Stop freezes playback on the current frame.
func (a *Animation) Stop() {
	a.IsPlaying = false
}

// Frame returns the current texture and clears Changed.
func (a *Animation) Frame() Texture {
	a.Changed = false
	return a.textures[a.currIndex]
}
