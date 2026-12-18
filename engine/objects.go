package engine

import (
	"fmt"
	"math"

	"github.com/lafriks/go-tiled"
)

// MapObject describes an orthogonal Tiled point or axis-aligned rectangle.
// X and Y are its center in world pixels, including layer and group offsets.
type MapObject struct {
	ID                  uint32
	Name, Class, Layer  string
	X, Y, Width, Height int
	Properties          tiled.Properties
}

func (o MapObject) Bounds() Collider { return NewCollider(o.Width, o.Height, o.X, o.Y) }

type MapObjects []MapObject

// LoadMapObjects reads gameplay metadata without creating a graphics context.
func LoadMapObjects(path string, scale float32) (MapObjects, error) {
	m, err := tiled.LoadFile(path)
	if err != nil {
		return nil, err
	}
	return mapObjects(m, scale), nil
}

func mapObjects(m *tiled.Map, scale float32) MapObjects {
	var objects MapObjects
	pixel := func(v float64) int { return int(math.Round(v * float64(scale))) }
	var visit func([]*tiled.ObjectGroup, []*tiled.Group, float64, float64)
	visit = func(layers []*tiled.ObjectGroup, groups []*tiled.Group, x, y float64) {
		for _, l := range layers {
			for _, o := range l.Objects {
				left, top := x+l.OffsetX+o.X, y+l.OffsetY+o.Y
				if o.GID != 0 {
					top -= o.Height
				}
				objects = append(objects, MapObject{
					ID: o.ID, Name: o.Name, Class: o.Class, Layer: l.Name,
					X: pixel(left + o.Width/2), Y: pixel(top + o.Height/2),
					Width: pixel(o.Width), Height: pixel(o.Height), Properties: o.Properties,
				})
			}
		}
		for _, g := range groups {
			visit(g.ObjectGroups, g.Groups, x+g.OffsetX, y+g.OffsetY)
		}
	}
	visit(m.ObjectGroups, m.Groups, 0, 0)
	return objects
}

// SpawnPoint finds a unique object of class Spawn by name across all layers.
func (objects MapObjects) SpawnPoint(name string) (MapObject, error) {
	var spawn MapObject
	for _, o := range objects {
		if o.Class == "Spawn" && o.Name == name {
			if spawn.Class != "" {
				return MapObject{}, fmt.Errorf("duplicate spawn point %q", name)
			}
			spawn = o
		}
	}
	if spawn.Class == "" {
		return MapObject{}, fmt.Errorf("missing spawn point %q", name)
	}
	return spawn, nil
}

// ObjectFactories maps Tiled class names to game-defined entity constructors.
type ObjectFactories map[string]func(MapObject) (Entity, error)

// Build constructs entities for one layer, leaving spawn markers and untyped
// annotations out. The caller controls when the entities join a World.
func (f ObjectFactories) Build(objects MapObjects, layer string) ([]Entity, error) {
	var entities []Entity
	for _, o := range objects {
		if o.Layer != layer || o.Class == "" || o.Class == "Spawn" {
			continue
		}
		makeEntity := f[o.Class]
		if makeEntity == nil {
			return nil, fmt.Errorf("layer %q object %d: unknown class %q", layer, o.ID, o.Class)
		}
		entity, err := makeEntity(o)
		if err != nil {
			return nil, fmt.Errorf("layer %q object %d (%s): %w", layer, o.ID, o.Class, err)
		}
		if entity == nil {
			return nil, fmt.Errorf("layer %q object %d (%s): nil entity", layer, o.ID, o.Class)
		}
		entities = append(entities, entity)
	}
	return entities, nil
}
