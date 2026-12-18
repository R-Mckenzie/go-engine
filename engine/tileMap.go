package engine

import (
	"image"
	"time"

	"github.com/go-gl/gl/v4.1-core/gl"
	"github.com/lafriks/go-tiled"
)

// Tilemap holds tile layers, animated cells, collision data and Tiled objects.
type Tilemap struct {
	Objects        MapObjects
	width          int
	height         int
	tileSize       int
	staticLayers   [][]int                // first index for layer, second for which tile
	animatedLayers [][]int                // first index for layer, second for which tile
	animatedTiles  map[int]*tileAnimation // Key is tile index, value is slice of frames
	collision      []int                  // Anything not -1 represents a collider
	textures       []Texture
	normals        []Texture
	useNormals     bool
	chunks         []tileChunk
	changed        bool
}

const chunkSize = 16

type tileChunk struct {
	cells                               image.Rectangle
	staticVAO, animatedVAO, animatedVBO uint32
	staticCount, animatedCount          int32
	dirty                               bool
}

type tileAnimation struct {
	frames    []int
	durations []time.Duration
	elapsed   time.Duration
	index     int
}

// Update advances animated tiles using the frame durations from Tiled.
func (t *Tilemap) Update(dt time.Duration) {
	for _, a := range t.animatedTiles {
		a.elapsed += dt
		for a.elapsed >= a.durations[a.index] {
			a.elapsed -= a.durations[a.index]
			a.index = (a.index + 1) % len(a.frames)
			t.changed = true
		}
	}
}

// LoadTilemap loads a map from disk. See [Assets.LoadTilemap] for the format.
func LoadTilemap(tmxPath, atlasPath string, normalPath string, scale float32) Tilemap {
	return loadTilemap(tmxPath, atlasPath, normalPath, scale, NewImage)
}

// LoadTilemap reads the map and its tilesets from the asset filesystem and shares cached atlas images.
// Use a finite orthogonal map with square tiles and a single square atlas.
// Pass an empty normalPath for flat lighting. Scale multiplies tile and object
// coordinates. The Collision layer supplies walls and is excluded from drawing.
// Call after graphics initialization. Loading errors panic.
func (a *Assets) LoadTilemap(tmxPath, atlasPath, normalPath string, scale float32) Tilemap {
	return loadTilemap(tmxPath, atlasPath, normalPath, scale, a.Image, tiled.WithFileSystem(a.files))
}

func loadTilemap(tmxPath, atlasPath, normalPath string, scale float32, loadImage func(string) (Image, error), options ...tiled.LoaderOption) Tilemap {
	m, err := tiled.LoadFile(tmxPath, options...)
	if err != nil {
		panic(err)
	}

	// Load the textures from the given atlas
	textures := atlasToTextures(loadImage, atlasPath, m.TileHeight, m.Tilesets[0].Columns, m.Tilesets[0].Columns, m.Tilesets[0].TileCount)

	var normals []Texture = nil
	if normalPath != "" {
		normals = atlasToTextures(loadImage, normalPath, m.TileHeight, m.Tilesets[0].Columns, m.Tilesets[0].Columns, m.Tilesets[0].TileCount)
	}

	// Build up a list of all animated tile IDs and their frames.
	animatedTiles := make(map[int]*tileAnimation)
	for _, t := range m.Tilesets[0].Tiles {
		if t.Animation != nil && len(t.Animation) > 0 {
			anim := &tileAnimation{}
			for _, f := range t.Animation {
				anim.frames = append(anim.frames, int(f.TileID))
				anim.durations = append(anim.durations, max(time.Millisecond, time.Duration(f.Duration)*time.Millisecond))
			}
			animatedTiles[int(t.ID)] = anim
		}
	}

	// Load the tilemap layers
	static := [][]int{}
	animated := [][]int{}
	var collisionLayer []int = nil
	for _, l := range m.Layers {
		layerTiles := make([]int, m.Width*m.Height)
		animTiles := make([]int, m.Width*m.Height)

		for j, t := range l.Tiles {
			if t.IsNil() {
				layerTiles[j] = -1
				animTiles[j] = -1
			} else if _, ok := animatedTiles[int(t.ID)]; ok && l.Name != "Collision" {
				layerTiles[j] = -1
				animTiles[j] = int(t.ID)
			} else {
				layerTiles[j] = int(t.ID)
				animTiles[j] = -1
			}
		}

		if l.Name == "Collision" {
			collisionLayer = layerTiles
		} else {
			static = append(static, layerTiles)
			animated = append(animated, animTiles)
		}
	}

	tileMap := Tilemap{
		Objects:        mapObjects(m, scale),
		width:          m.Width,
		height:         m.Height,
		tileSize:       int(float32(m.TileHeight) * scale),
		animatedTiles:  animatedTiles,
		animatedLayers: animated,
		staticLayers:   static,
		textures:       textures,
		normals:        normals,
		useNormals:     normals != nil,
		collision:      collisionLayer,
	}
	for y := 0; y < m.Height; y += chunkSize {
		for x := 0; x < m.Width; x += chunkSize {
			c := tileChunk{cells: image.Rect(x, y, min(x+chunkSize, m.Width), min(y+chunkSize, m.Height))}
			v, i := tileMap.chunkVertices(false, c.cells)
			if len(i) > 0 {
				c.staticVAO, _, c.staticCount = genVAO(v, i)
			}
			v, i = tileMap.chunkVertices(true, c.cells)
			if len(i) > 0 {
				c.animatedVAO, c.animatedVBO, c.animatedCount = genVAO(v, i)
			}
			if c.staticCount+c.animatedCount > 0 {
				tileMap.chunks = append(tileMap.chunks, c)
			}
		}
	}
	return tileMap
}

func atlasToTextures(loadImage func(string) (Image, error), filepath string, tileSize, atlasWidth, atlasHeight, tileCount int) []Texture {
	image, err := loadImage(filepath)
	if err != nil {
		panic(err)
	}

	textures := make([]Texture, 0, tileCount)
	for i := 0; i < tileCount; i++ {
		col := float32((i % atlasWidth))
		row := float32(i / atlasWidth)

		texture := NewTextureFromAtlas(image, col*float32(tileSize), row*float32(tileSize), float32(tileSize), float32(tileSize), false)
		textures = append(textures, texture)
	}

	return textures
}

func (t *Tilemap) appendItems(items []renderItem, bounds viewport) []renderItem {
	base := renderItem{image: t.textures[0].image, transform: NewTransform(0, 0, 0)}
	if t.useNormals {
		base.normals = t.normals[0].image
		base.useNormals = true
	}
	for i := range t.chunks {
		c := &t.chunks[i]
		c.dirty = c.dirty || t.changed
		lo, hi := c.cells.Min.Mul(t.tileSize), c.cells.Max.Mul(t.tileSize)
		if !bounds.intersects(float32(lo.X), float32(lo.Y), float32(hi.X), float32(hi.Y)) {
			continue
		}
		if c.staticCount > 0 {
			base.vao, base.indices = c.staticVAO, c.staticCount
			items = append(items, base)
		}
		if c.animatedCount > 0 {
			if c.dirty {
				v, _ := t.chunkVertices(true, c.cells)
				gl.BindBuffer(gl.ARRAY_BUFFER, c.animatedVBO)
				gl.BufferData(gl.ARRAY_BUFFER, 4*len(v), gl.Ptr(v), gl.DYNAMIC_DRAW)
				c.dirty = false
			}
			base.vao, base.indices = c.animatedVAO, c.animatedCount
			items = append(items, base)
		}
	}
	t.changed = false
	return items
}

func (t *Tilemap) vertices(animated bool) ([]float32, []uint32) {
	return t.chunkVertices(animated, image.Rect(0, 0, t.width, t.height))
}

func (t *Tilemap) chunkVertices(animated bool, cells image.Rectangle) ([]float32, []uint32) {
	var layers [][]int
	if animated {
		layers = t.animatedLayers
	} else {
		layers = t.staticLayers
	}

	tiles := cells.Dx() * cells.Dy()
	vertices := make([]float32, 0, tiles*5*4*len(layers)) // tiles * 4 vertices * 5 data points per vertex (x,y,z,u,v) * layers
	indices := make([]uint32, 0, tiles*6*len(layers))     // For every tile we have 2 tris, 3 vertices each for total 6 * layers

	offset := uint32(0)
	for l := 0; l < len(layers); l++ {
		for row := cells.Min.Y; row < cells.Max.Y; row++ {
			for col := cells.Min.X; col < cells.Max.X; col++ {
				i := row*t.width + col
				tile := layers[l][i]
				if tile == -1 {
					continue
				}

				// get tile position in pixels
				halfTile := (t.tileSize / 2)

				x := col*t.tileSize + halfTile
				y := row*t.tileSize + halfTile

				xf := float32(x)
				yf := float32(y)
				ht := float32(halfTile)

				tex := t.textures[tile]
				if animated {
					anim, ok := t.animatedTiles[tile]
					if !ok {
						continue
					}
					textureIdx := anim.index
					tex = t.textures[anim.frames[textureIdx]]
				}

				vertices = append(vertices,
					xf-ht, yf-ht, float32(l), tex.texCoords[0], tex.texCoords[2],
					xf+ht, yf-ht, float32(l), tex.texCoords[1], tex.texCoords[2],
					xf+ht, yf+ht, float32(l), tex.texCoords[1], tex.texCoords[3],
					xf-ht, yf+ht, float32(l), tex.texCoords[0], tex.texCoords[3],
				)

				indices = append(indices,
					0+offset, 1+offset, 3+offset,
					1+offset, 2+offset, 3+offset,
				)
				offset += 4
			}
		}
	}
	return vertices, indices
}

// PixelSize returns the scaled map width and height in world pixels.
func (t Tilemap) PixelSize() (int, int) {
	return t.width * t.tileSize, t.height * t.tileSize
}
