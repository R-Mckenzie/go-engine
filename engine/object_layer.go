package engine

import (
	"fmt"
	"io/fs"
	"maps"
	"math"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/go-gl/mathgl/mgl32"
)

// SpawnLayer builds Light, Sprite and Emitter objects from the loaded map.
// Custom factories take precedence and should return unregistered entities.
// Each call spawns another copy, only after all constructors succeed.
func (s *Scene2D) SpawnLayer(layer string, custom ObjectFactories) error {
	if s.Map == nil {
		return fmt.Errorf("layer %q: load a map first", layer)
	}
	factories := ObjectFactories{"Light": makeMapLight, "Sprite": s.makeMapSprite, "Emitter": makeMapEmitter}
	maps.Copy(factories, custom)
	entities, err := factories.Build(s.Map.Objects, layer)
	if err != nil {
		return err
	}
	for _, entity := range entities {
		h := s.World.Spawn(entity)
		if m, ok := entity.(*ManagedSprite); ok {
			m.handle = h
		}
	}
	return nil
}

func objectNumber(name, value string) (float32, error) {
	n, err := strconv.ParseFloat(value, 32)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, fmt.Errorf("property %q: expected a finite number, got %q", name, value)
	}
	return float32(n), nil
}

func objectColour(value string) (mgl32.Vec4, error) {
	digits, ok := strings.CutPrefix(value, "#")
	v, err := strconv.ParseUint(digits, 16, 32)
	if !ok || err != nil || (len(digits) != 6 && len(digits) != 8) {
		return mgl32.Vec4{}, fmt.Errorf("property %q: expected #RRGGBB or #AARRGGBB, got %q", "color", value)
	}
	if len(digits) == 6 {
		v |= 0xff000000
	}
	return Hex(uint32(v)).Vec4(float32(v>>24) / 255), nil
}

type mapLight struct {
	PointLight
	x, y    float32
	elapsed time.Duration
}

func (l *mapLight) Update(dt time.Duration) { l.elapsed += dt }
func (l *mapLight) Draw() {
	if light, ok := l.AtTime(l.x, l.y, l.elapsed); ok {
		Renderer.PushLight(light)
	}
}

func makeMapLight(o MapObject) (Entity, error) {
	phase := time.Duration(o.ID%1000) * 137 * time.Millisecond
	l := &mapLight{PointLight: Lantern(), x: float32(o.X), y: float32(o.Y), elapsed: phase}
	for _, p := range o.Properties {
		if p.Name == "color" {
			c, err := objectColour(p.Value)
			if err != nil {
				return nil, err
			}
			l.Colour = c.Vec3()
			continue
		}
		var dst *float32
		switch p.Name {
		case "radius":
			dst = &l.Radius
		case "height":
			dst = &l.Height
		case "intensity":
			dst = &l.Intensity
		case "flicker":
			dst = &l.Flicker
		default:
			return nil, fmt.Errorf("unknown property %q", p.Name)
		}
		n, err := objectNumber(p.Name, p.Value)
		if err != nil {
			return nil, err
		}
		if p.Name == "flicker" {
			if n < 0 || n > 1 {
				return nil, fmt.Errorf("property %q: expected 0 to 1", p.Name)
			}
		} else if n <= 0 {
			return nil, fmt.Errorf("property %q: expected a positive value", p.Name)
		}
		*dst = n
	}
	return l, nil
}

func (s *Scene2D) makeMapSprite(o MapObject) (Entity, error) {
	var file string
	scale, layer := float32(1), float32(10)
	for _, p := range o.Properties {
		switch p.Name {
		case "image":
			file = p.Value
		case "scale", "layer":
			n, err := objectNumber(p.Name, p.Value)
			if err != nil {
				return nil, err
			}
			if p.Name == "layer" {
				layer = n
			} else {
				scale = n
			}
		default:
			return nil, fmt.Errorf("unknown property %q", p.Name)
		}
	}
	if scale <= 0 {
		return nil, fmt.Errorf("property %q: expected a positive value", "scale")
	}
	name := path.Join(path.Dir(s.Map.mapPath), file)
	if file == "" || path.IsAbs(file) || !fs.ValidPath(name) {
		return nil, fmt.Errorf("property %q: expected a map-relative file within the asset filesystem", "image")
	}
	m, err := s.loadSprite(name, MaterialOptions{})
	if err != nil {
		return nil, fmt.Errorf("property %q: %w", "image", err)
	}
	m.Scale, m.Layer = scale, layer
	m.At(float32(o.X), float32(o.Y))
	return m, nil
}

type mapEmitter struct {
	particles emitter
	position  mgl32.Vec2
	colour    mgl32.Vec4
}

func (e *mapEmitter) Update(dt time.Duration)  { e.particles.advance(dt, e.position) }
func (e *mapEmitter) Draw()                    {} // Sparks are submitted in the UI pass.
func (e *mapEmitter) DrawSparks(view Camera2D) { e.particles.Draw(view, e.colour) }

func makeMapEmitter(o MapObject) (Entity, error) {
	e := &mapEmitter{position: mgl32.Vec2{float32(o.X), float32(o.Y)}, colour: mgl32.Vec4{1, 0.81, 0.26, 1}}
	e.particles.rate = 12
	for _, p := range o.Properties {
		switch p.Name {
		case "color":
			c, err := objectColour(p.Value)
			if err != nil {
				return nil, err
			}
			e.colour = c
		case "rate":
			n, err := strconv.Atoi(p.Value)
			if err != nil || n < 1 || n > MaxSparks {
				return nil, fmt.Errorf("property %q: expected an integer from 1 to %d", p.Name, MaxSparks)
			}
			e.particles.rate = n
		default:
			return nil, fmt.Errorf("unknown property %q", p.Name)
		}
	}
	return e, nil
}
