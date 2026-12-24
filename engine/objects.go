package engine

import (
	"fmt"
	"io/fs"
	"math"
	"path/filepath"
	"slices"

	"github.com/lafriks/go-tiled"
)

// MapObject describes an orthogonal Tiled point or axis-aligned rectangle.
// X and Y are its center in world pixels, including layer and group offsets.
type MapObject struct {
	ID                  uint32
	Name, Class, Layer  string
	X, Y, Width, Height int
	// Image is the asset path of a tile object's own image, from a
	// collection-of-images tileset. It is empty for other objects.
	Image      string
	Properties tiled.Properties
}

func (o MapObject) Bounds() Collider { return NewCollider(o.Width, o.Height, o.X, o.Y) }

// String returns the named Tiled property as a string, or "" if absent.
func (o MapObject) String(name string) string { return o.Properties.GetString(name) }

// Int returns the named Tiled property as an int, or 0 if absent.
func (o MapObject) Int(name string) int { return o.Properties.GetInt(name) }

// Float returns the named Tiled property as a float64, or 0 if absent.
func (o MapObject) Float(name string) float64 { return o.Properties.GetFloat(name) }

// Bool returns the named Tiled property as a bool, or false if absent.
func (o MapObject) Bool(name string) bool { return o.Properties.GetBool(name) }

type MapObjects []MapObject

// LoadMapObjects reads gameplay metadata without creating a graphics context.
func LoadMapObjects(path string, scale float32) (MapObjects, error) {
	return loadMapObjects(path, scale)
}

// LoadMapObjectsFS reads object coordinates from an asset filesystem.
func LoadMapObjectsFS(files fs.FS, path string, scale float32) (MapObjects, error) {
	return loadMapObjects(path, scale, tiled.WithFileSystem(files))
}

func loadMapObjects(path string, scale float32, opts ...tiled.LoaderOption) (MapObjects, error) {
	if !finite(scale) || scale <= 0 {
		return nil, fmt.Errorf("scale must be finite and positive")
	}
	m, err := tiled.LoadFile(path, opts...)
	if err != nil {
		return nil, err
	}
	return mapObjects(m, scale)
}

func mapObjects(m *tiled.Map, scale float32) (MapObjects, error) {
	var objects MapObjects
	pixel := func(v float64) int { return int(math.Round(v * float64(scale))) }
	var visit func([]*tiled.ObjectGroup, []*tiled.Group, float64, float64) error
	visit = func(layers []*tiled.ObjectGroup, groups []*tiled.Group, x, y float64) error {
		for _, l := range layers {
			for _, o := range l.Objects {
				if o.Rotation != 0 {
					return fmt.Errorf("layer %q object %d: rotated objects are unsupported", l.Name, o.ID)
				}
				left, top := x+l.OffsetX+o.X, y+l.OffsetY+o.Y
				var image string
				if o.GID != 0 {
					top -= o.Height
					var err error
					if image, err = objectImage(m, o.GID); err != nil {
						return fmt.Errorf("layer %q object %d: %w", l.Name, o.ID, err)
					}
				}
				objects = append(objects, MapObject{
					ID: o.ID, Name: o.Name, Class: o.Class, Layer: l.Name,
					X: pixel(left + o.Width/2), Y: pixel(top + o.Height/2),
					Width: pixel(o.Width), Height: pixel(o.Height), Image: image, Properties: o.Properties,
				})
			}
		}
		for _, g := range groups {
			if err := visit(g.ObjectGroups, g.Groups, x+g.OffsetX, y+g.OffsetY); err != nil {
				return err
			}
		}
		return nil
	}
	if err := visit(m.ObjectGroups, m.Groups, 0, 0); err != nil {
		return nil, err
	}
	return objects, nil
}

// objectImage returns the image path of a tile from a collection-of-images
// tileset, or "" for a tile cut from an atlas.
func objectImage(m *tiled.Map, gid uint32) (string, error) {
	tile, err := m.TileGIDToTile(gid)
	if err != nil {
		return "", err
	}
	if !isImageCollection(tile.Tileset) {
		return "", nil
	}
	if tile.HorizontalFlip || tile.VerticalFlip || tile.DiagonalFlip {
		return "", fmt.Errorf("flipped image objects are unsupported")
	}
	for _, t := range tile.Tileset.Tiles {
		if t.ID == tile.ID && t.Image != nil {
			return filepath.ToSlash(tile.Tileset.GetFileFullPath(t.Image.Source)), nil
		}
	}
	return "", fmt.Errorf("tileset %q has no image for tile %d", tile.Tileset.Name, tile.ID)
}

// isImageCollection reports whether each tile of set has its own image.
func isImageCollection(set *tiled.Tileset) bool {
	return set != nil && set.Image == nil && slices.ContainsFunc(set.Tiles, func(t *tiled.TilesetTile) bool {
		return t != nil && t.Image != nil
	})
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
		seen := make(map[string]bool)
		for _, p := range o.Properties {
			if seen[p.Name] {
				return nil, fmt.Errorf("layer %q object %d: duplicate property %q", layer, o.ID, p.Name)
			}
			seen[p.Name] = true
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
