package engine

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"io"
	"io/fs"
	"time"

	"github.com/go-gl/mathgl/mgl32"
)

func decodeDefinition(data []byte, name string, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		if err != nil {
			return fmt.Errorf("%s: unexpected trailing data: %w", name, err)
		}
		return fmt.Errorf("%s: unexpected trailing data", name)
	}
	return nil
}

type sheetDefinition struct {
	Image string
	Clip
}

func (d sheetDefinition) sameFiles(other sheetDefinition) bool {
	return d.Image == other.Image && d.Material == other.Material
}

type characterDefinition struct {
	Idle, Run                                 sheetDefinition
	ColliderWidth, ColliderHeight, FootOffset int
	Speed                                     float32
}

// LoadCharacter registers a character from a JSON manifest. Image paths
// use the same asset filesystem root as LoadClip.
func (s *Scene2D) LoadCharacter(name string) (*Character, error) {
	if s.assets == nil {
		return nil, fmt.Errorf("load character %q: scene must be active", name)
	}
	data, err := fs.ReadFile(s.assets.files, name)
	if err != nil {
		return nil, err
	}
	var d characterDefinition
	if err := decodeDefinition(data, name, &d); err != nil {
		return nil, err
	}
	c, err := s.buildCharacter(name, d)
	if err == nil && s.assets.edits != nil {
		watch := s.assets.watch(name, data, func(data []byte) error {
			var next characterDefinition
			if err := decodeDefinition(data, name, &next); err != nil {
				return err
			}
			if !d.Idle.sameFiles(next.Idle) || !d.Run.sameFiles(next.Run) {
				return fmt.Errorf("changing image or material paths requires a restart")
			}
			// Validate with the normal constructors without registering another live actor.
			preview := Scene2D{assets: s.assets, clips: s.clips}
			fresh, err := preview.buildCharacter(name, next)
			if err != nil {
				return err
			}
			x, y := c.Body.Bounds.Center()
			c.Body.Bounds = fresh.Body.Bounds.SetPos(x, y-c.opts.FootOffset+next.FootOffset)
			c.opts = fresh.opts
			c.Sprite.SortOffset = float32(next.FootOffset)
			clip := c.opts.Idle
			if c.running {
				clip = c.opts.Run
			}
			c.Sprite.SetClip(clip)
			c.Sprite.Play()
			return nil
		})
		watch.owner = c.Sprite.handle
	}
	return c, err
}

func (s *Scene2D) buildCharacter(name string, d characterDefinition) (*Character, error) {
	idle, err := s.LoadClip(d.Idle.Image, d.Idle.Clip)
	if err != nil {
		return nil, fmt.Errorf("%s: idle: %w", name, err)
	}
	run, err := s.LoadClip(d.Run.Image, d.Run.Clip)
	if err != nil {
		return nil, fmt.Errorf("%s: run: %w", name, err)
	}
	c, err := s.Character(CharacterOptions{Idle: idle, Run: run, ColliderWidth: d.ColliderWidth, ColliderHeight: d.ColliderHeight, FootOffset: d.FootOffset, Speed: d.Speed})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return c, nil
}

// Prefab shares an animated clip and optional effects between placements.
// The room owns playback of the shared ambient Sound, if present.
type Prefab struct {
	clip   *SpriteClip
	scale  float32
	light  *PointLight
	colour mgl32.Vec4
	embers int
	Sound  *Sound
}

type prefabDefinition struct {
	Animation sheetDefinition
	Scale     *float32
	Color     string
	Light     *struct{ Radius, Intensity, Height, Flicker float32 }
	Embers    int
	Sound     string
}

// ValidatePrefab checks a manifest, image dimensions, material references
// and audio without creating GPU resources or starting playback.
func ValidatePrefab(files fs.FS, name string) error {
	a := NewAssets(files)
	defer a.Unload()
	a.decodeImage = func(data []byte) (Image, error) {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		return Image{width: float32(cfg.Width), height: float32(cfg.Height)}, err
	}
	_, err := a.LoadPrefab(name)
	return err
}

// LoadPrefab reads a looping sprite definition from the asset filesystem.
// Keep the result only until Assets.Unload.
func (a *Assets) LoadPrefab(name string) (*Prefab, error) {
	data, err := fs.ReadFile(a.files, name)
	if err != nil {
		return nil, err
	}
	var d prefabDefinition
	if err := decodeDefinition(data, name, &d); err != nil {
		return nil, err
	}
	p, err := a.buildPrefab(name, d)
	if err == nil && a.edits != nil {
		a.watch(name, data, func(data []byte) error {
			var next prefabDefinition
			if err := decodeDefinition(data, name, &next); err != nil {
				return err
			}
			if !d.Animation.sameFiles(next.Animation) || d.Sound != next.Sound {
				return fmt.Errorf("changing image, material or sound paths requires a restart")
			}
			fresh, err := a.buildPrefab(name, next)
			if err != nil {
				return err
			}
			*p = *fresh
			return nil
		})
	}
	return p, err
}

func (a *Assets) buildPrefab(name string, d prefabDefinition) (*Prefab, error) {
	p := &Prefab{scale: 1, colour: mgl32.Vec4{1, 1, 1, 1}, embers: d.Embers}
	if d.Scale != nil {
		if *d.Scale <= 0 {
			return nil, fmt.Errorf("%s: scale must be positive", name)
		}
		p.scale = *d.Scale
	}
	if d.Embers < 0 || d.Embers > MaxSparks {
		return nil, fmt.Errorf("%s: embers must be between 0 and %d", name, MaxSparks)
	}
	if d.Color != "" {
		c, err := objectColour(d.Color)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		p.colour = c
	}
	if l := d.Light; l != nil {
		if l.Radius <= 0 || l.Intensity <= 0 || l.Height <= 0 || l.Flicker < 0 || l.Flicker > 1 {
			return nil, fmt.Errorf("%s: light requires positive radius, intensity and height and flicker from 0 to 1", name)
		}
		p.light = &PointLight{Colour: p.colour.Vec3(), Radius: l.Radius, Intensity: l.Intensity, Height: l.Height, Flicker: l.Flicker}
	}
	clip, err := a.LoadClip(d.Animation.Image, d.Animation.Clip)
	if err != nil {
		return nil, fmt.Errorf("%s: animation: %w", name, err)
	}
	p.clip = clip
	if d.Sound != "" {
		p.Sound, err = a.Sound(d.Sound)
		if err != nil {
			return nil, fmt.Errorf("%s: sound: %w", name, err)
		}
	}
	return p, nil
}

type prefabInstance struct {
	source   *Prefab
	clip     *SpriteClip
	id       uint32
	x, y     float32
	override *mgl32.Vec4
	sprite   *ManagedSprite
	light    *mapLight
	embers   *mapEmitter
}

// Factory is an ObjectFactories constructor. A Tiled color property
// overrides the light and ember colour for this instance only.
func (p *Prefab) Factory(o MapObject) (Entity, error) {
	if p == nil || p.clip == nil {
		return nil, fmt.Errorf("prefab requires a loaded clip")
	}
	var override *mgl32.Vec4
	for _, prop := range o.Properties {
		if prop.Name != "color" {
			return nil, fmt.Errorf("unknown property %q", prop.Name)
		}
		c, err := objectColour(prop.Value)
		if err != nil {
			return nil, err
		}
		override = &c
	}
	v := &prefabInstance{source: p, id: o.ID, x: float32(o.X), y: float32(o.Y), override: override}
	v.refresh()
	return v, nil
}

func (v *prefabInstance) refresh() {
	p := v.source
	v.clip = p.clip
	v.light, v.embers = nil, nil
	colour := p.colour
	if v.override != nil {
		colour = *v.override
	}
	x, y := v.x, v.y
	v.sprite = p.clip.NewSprite()
	v.sprite.At(x, y)
	v.sprite.Scale = p.scale
	v.sprite.Play()
	phase := time.Duration(v.id%1000) * 137 * time.Millisecond
	v.sprite.Update(phase)
	if p.light != nil {
		v.light = &mapLight{PointLight: *p.light, x: x, y: y, elapsed: phase}
		v.light.Colour = colour.Vec3()
	}
	if p.embers > 0 {
		v.embers = &mapEmitter{position: mgl32.Vec2{x, y - p.scale*p.clip.sprite.Height/3}, colour: colour}
		v.embers.particles = emitter{rate: p.embers, next: int(v.id % 1000), rising: true, fraction: phase % time.Second}
	}
}

func (v *prefabInstance) Update(dt time.Duration) {
	if v.clip != v.source.clip {
		v.refresh()
	}
	v.sprite.Update(dt)
	if v.light != nil {
		v.light.Update(dt)
	}
	if v.embers != nil {
		v.embers.Update(dt)
	}
}
func (v *prefabInstance) Draw() {
	v.sprite.Draw()
	if v.light != nil {
		v.light.Draw()
	}
}
func (v *prefabInstance) clearPlayback() {
	if v.sprite != nil {
		v.sprite.clearPlayback()
	}
	if v.embers != nil {
		v.embers.particles.Cancel()
	}
}

func (v *prefabInstance) DrawSparks(view Camera2D) {
	if v.embers != nil {
		v.embers.DrawSparks(view)
	}
}
