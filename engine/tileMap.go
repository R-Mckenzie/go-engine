package engine

import (
	"fmt"
	"image"
	"math"
	"path/filepath"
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
	mapPath        string
	atlasPath      string
	material       material
	chunks         []tileChunk
	ownedImages    []Image
	closed         bool
	changed        bool
}

const chunkSize = 16

type tileChunk struct {
	cells                      image.Rectangle
	staticMesh, animatedMesh   *mesh
	staticCount, animatedCount int32
	dirty                      bool
}

// Wave offsets trace a small loop in source pixels.
var waveOffsets = [...]image.Point{
	{0, 0}, {1, 0}, {2, -1}, {3, -1}, {3, 0}, {2, 0},
	{1, 1}, {0, 1}, {-1, 1}, {-2, 0}, {-2, -1}, {-1, -1},
}

func waveAnimation(tile int, step time.Duration, scale float32) *tileAnimation {
	a := &tileAnimation{waveScale: scale}
	for range waveOffsets {
		a.frames = append(a.frames, tile)
		a.durations = append(a.durations, step)
	}
	return a
}

type tileAnimation struct {
	waveScale float32
	frames    []int
	durations []time.Duration
	elapsed   time.Duration
	index     int
}

// Update advances animated tiles using the frame durations from Tiled.
func (t *Tilemap) Update(dt time.Duration) {
	if t.closed {
		return
	}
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
// The returned map owns its atlas images and GPU geometry; call [Tilemap.Close]
// when it is no longer needed. Loading errors are returned with context.
func LoadTilemap(tmxPath, atlasPath, normalPath string, scale float32) (Tilemap, error) {
	return loadTilemap(tmxPath, atlasPath, normalPath, scale, NewImage, true)
}

// LoadTilemap reads the map and its tilesets from the asset filesystem and shares cached atlas images.
// An empty atlasPath uses the image relative to the TMX or TSX file.
// Use a finite orthogonal map with square tiles and a single square atlas.
// Pass an empty normalPath for flat lighting. Scale multiplies tile and object
// coordinates. The Collision layer supplies walls and is excluded from drawing.
// Call after graphics initialization. The returned map owns GPU geometry, which
// [Tilemap.Close] releases. Its atlas images remain owned by a and are released
// by [Assets.Unload]. Loading errors are returned with context.
func (a *Assets) LoadTilemap(tmxPath, atlasPath, normalPath string, scale float32) (Tilemap, error) {
	return loadTilemap(tmxPath, atlasPath, normalPath, scale, a.Image, false, tiled.WithFileSystem(a.files))
}

func loadTilemap(tmxPath, atlasPath, normalPath string, scale float32, loadImage func(string) (Image, error), ownsImages bool, options ...tiled.LoaderOption) (Tilemap, error) {
	m, err := tiled.LoadFile(tmxPath, options...)
	if err != nil {
		return Tilemap{}, fmt.Errorf("load tilemap %q: %w", tmxPath, err)
	}
	set, tileSize, err := validateTilemap(m, scale)
	if err != nil {
		return Tilemap{}, fmt.Errorf("load tilemap %q: %w", tmxPath, err)
	}

	if atlasPath == "" {
		if set.Image == nil || set.Image.Source == "" {
			return Tilemap{}, fmt.Errorf("load tilemap %q: tileset %q requires a single atlas image source", tmxPath, set.Name)
		}
		atlasPath = filepath.ToSlash(set.GetFileFullPath(set.Image.Source))
	}

	var ownedImages []Image
	complete := false
	defer func() {
		if !complete && ownsImages {
			releaseImages(ownedImages)
		}
	}()

	// Load the textures from the given atlas
	textures, atlas, err := atlasToTextures(loadImage, atlasPath, m.TileHeight, set.Columns, set.TileCount)
	if ownsImages && atlas.id != 0 {
		ownedImages = append(ownedImages, atlas)
	}
	if err != nil {
		return Tilemap{}, fmt.Errorf("load tilemap %q: %w", tmxPath, err)
	}

	var normal *Texture
	if normalPath != "" {
		normals, atlas, err := atlasToTextures(loadImage, normalPath, m.TileHeight, set.Columns, set.TileCount)
		if ownsImages && atlas.id != 0 {
			ownedImages = append(ownedImages, atlas)
		}
		if err != nil {
			return Tilemap{}, fmt.Errorf("load tilemap %q: %w", tmxPath, err)
		}
		normal = &normals[0]
	}

	// Build up a list of all animated tile IDs and their frames.
	animatedTiles := make(map[int]*tileAnimation)
	for _, t := range set.Tiles {
		if t.Animation != nil && len(t.Animation) > 0 {
			anim := &tileAnimation{}
			for _, f := range t.Animation {
				anim.frames = append(anim.frames, int(f.TileID))
				anim.durations = append(anim.durations, max(time.Millisecond, time.Duration(f.Duration)*time.Millisecond))
			}
			animatedTiles[int(t.ID)] = anim
		} else if ms := t.Properties.GetInt("waveStepMS"); ms > 0 {
			animatedTiles[int(t.ID)] = waveAnimation(int(t.ID), time.Duration(ms)*time.Millisecond, scale)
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
			if t == nil || t.IsNil() {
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
		tileSize:       tileSize,
		animatedTiles:  animatedTiles,
		animatedLayers: animated,
		staticLayers:   static,
		textures:       textures,
		mapPath:        tmxPath,
		atlasPath:      atlasPath,
		material:       material{normal: normal},
		collision:      collisionLayer,
		ownedImages:    ownedImages,
	}
	for y := 0; y < m.Height; y += chunkSize {
		for x := 0; x < m.Width; x += chunkSize {
			c := tileChunk{cells: image.Rect(x, y, min(x+chunkSize, m.Width), min(y+chunkSize, m.Height))}
			v, i := tileMap.chunkVertices(false, c.cells)
			if len(i) > 0 {
				c.staticMesh, c.staticCount = genMesh(v, i)
			}
			v, i = tileMap.chunkVertices(true, c.cells)
			if len(i) > 0 {
				c.animatedMesh, c.animatedCount = genMesh(v, i)
			}
			if c.staticCount+c.animatedCount > 0 {
				tileMap.chunks = append(tileMap.chunks, c)
			}
		}
	}
	complete = true
	return tileMap, nil
}

func validateTilemap(m *tiled.Map, scale float32) (*tiled.Tileset, int, error) {
	if m == nil {
		return nil, 0, fmt.Errorf("map loader returned no map")
	}
	if math.IsNaN(float64(scale)) || math.IsInf(float64(scale), 0) || scale <= 0 {
		return nil, 0, fmt.Errorf("scale must be finite and positive, got %v", scale)
	}
	if m.Orientation != "orthogonal" || m.Infinite {
		return nil, 0, fmt.Errorf("requires a finite orthogonal map (orientation %q, infinite %t)", m.Orientation, m.Infinite)
	}
	if m.Width <= 0 || m.Height <= 0 || m.Width > int(^uint(0)>>1)/m.Height {
		return nil, 0, fmt.Errorf("invalid map dimensions %dx%d", m.Width, m.Height)
	}
	if m.TileWidth <= 0 || m.TileHeight <= 0 || m.TileWidth != m.TileHeight {
		return nil, 0, fmt.Errorf("requires positive square map tiles, got %dx%d", m.TileWidth, m.TileHeight)
	}
	scaledTileSize := float32(m.TileHeight) * scale
	maxInt := int(^uint(0) >> 1)
	if math.IsInf(float64(scaledTileSize), 0) || float64(scaledTileSize) >= float64(maxInt) {
		return nil, 0, fmt.Errorf("scale %v overflows the tile size", scale)
	}
	tileSize := int(scaledTileSize)
	if tileSize <= 0 {
		return nil, 0, fmt.Errorf("scale %v produces a tile smaller than one pixel", scale)
	}
	if m.Width > maxInt/tileSize || m.Height > maxInt/tileSize {
		return nil, 0, fmt.Errorf("scale %v overflows the map's pixel dimensions", scale)
	}
	if len(m.Tilesets) != 1 || m.Tilesets[0] == nil {
		return nil, 0, fmt.Errorf("requires exactly one tileset, got %d", len(m.Tilesets))
	}
	set := m.Tilesets[0]
	if set.TileWidth != m.TileWidth || set.TileHeight != m.TileHeight || set.Spacing != 0 || set.Margin != 0 {
		return nil, 0, fmt.Errorf("tileset %q must use map tile size %dx%d with zero spacing and margin", set.Name, m.TileWidth, m.TileHeight)
	}
	if set.Columns <= 0 || set.TileCount <= 0 || set.Columns > int(^uint(0)>>1)/set.Columns || set.TileCount > set.Columns*set.Columns || uint64(set.TileCount) > uint64(^uint32(0)) {
		return nil, 0, fmt.Errorf("tileset %q has invalid atlas dimensions: %d columns, %d tiles", set.Name, set.Columns, set.TileCount)
	}
	if set.Columns > maxInt/m.TileWidth {
		return nil, 0, fmt.Errorf("tileset %q atlas width overflows pixel dimensions", set.Name)
	}
	rows := (set.TileCount-1)/set.Columns + 1
	if rows > maxInt/m.TileHeight {
		return nil, 0, fmt.Errorf("tileset %q atlas height overflows pixel dimensions", set.Name)
	}
	cellCount := m.Width * m.Height
	collisionLayers := 0
	for _, layer := range m.Layers {
		if layer == nil {
			return nil, 0, fmt.Errorf("map contains a nil tile layer")
		}
		if len(layer.Tiles) != cellCount {
			return nil, 0, fmt.Errorf("layer %q has %d cells; map requires %d", layer.Name, len(layer.Tiles), cellCount)
		}
		if layer.Name == "Collision" {
			collisionLayers++
		}
		for i, tile := range layer.Tiles {
			if tile != nil && !tile.IsNil() && tile.ID >= uint32(set.TileCount) {
				return nil, 0, fmt.Errorf("layer %q cell %d references tile %d; tileset has %d tiles", layer.Name, i, tile.ID, set.TileCount)
			}
		}
	}
	if collisionLayers > 1 {
		return nil, 0, fmt.Errorf("map has %d layers named Collision; only one is supported", collisionLayers)
	}
	for _, tile := range set.Tiles {
		if tile == nil {
			return nil, 0, fmt.Errorf("tileset %q contains nil tile metadata", set.Name)
		}
		if tile.ID >= uint32(set.TileCount) {
			return nil, 0, fmt.Errorf("tileset %q animation metadata references tile %d; tileset has %d tiles", set.Name, tile.ID, set.TileCount)
		}
		if tile.Animation != nil {
			for _, frame := range tile.Animation {
				if frame.TileID >= uint32(set.TileCount) {
					return nil, 0, fmt.Errorf("tileset %q animation for tile %d references frame %d; tileset has %d tiles", set.Name, tile.ID, frame.TileID, set.TileCount)
				}
			}
		}
	}
	return set, tileSize, nil
}

func atlasToTextures(loadImage func(string) (Image, error), filepath string, tileSize, atlasWidth, tileCount int) ([]Texture, Image, error) {
	image, err := loadImage(filepath)
	if err != nil {
		return nil, Image{}, fmt.Errorf("load atlas %q: %w", filepath, err)
	}
	rows := (tileCount + atlasWidth - 1) / atlasWidth
	if image.width < float32(atlasWidth*tileSize) || image.height < float32(rows*tileSize) {
		return nil, image, fmt.Errorf("atlas %q is %gx%g pixels; needs at least %dx%d for %d tiles of %d pixels", filepath, image.width, image.height, atlasWidth*tileSize, rows*tileSize, tileCount, tileSize)
	}

	textures := make([]Texture, 0, tileCount)
	for i := 0; i < tileCount; i++ {
		col := float32((i % atlasWidth))
		row := float32(i / atlasWidth)

		texture := NewTextureFromAtlas(image, col*float32(tileSize), row*float32(tileSize), float32(tileSize), float32(tileSize), false)
		textures = append(textures, texture)
	}
	return textures, image, nil
}

func releaseImages(images []Image) {
	seen := make(map[*gpuCleanupEntry]struct{}, len(images))
	for _, image := range images {
		if image.cleanup == nil {
			continue
		}
		if _, ok := seen[image.cleanup]; ok {
			continue
		}
		seen[image.cleanup] = struct{}{}
		image.cleanup.release()
	}
}

// Close releases a tilemap's chunk buffers and any atlas images loaded by
// [LoadTilemap]. Atlas images loaded through [Assets.LoadTilemap] remain owned
// by that asset cache. Call Close on the game thread when the map is no longer
// used; calling it more than once is safe.
func (t *Tilemap) Close() {
	if t == nil || t.closed {
		return
	}
	t.closed = true
	for i := range t.chunks {
		chunk := &t.chunks[i]
		chunk.staticMesh.Close()
		chunk.animatedMesh.Close()
		chunk.staticMesh = nil
		chunk.animatedMesh = nil
		chunk.staticCount = 0
		chunk.animatedCount = 0
	}
	releaseImages(t.ownedImages)
	t.ownedImages = nil
	t.chunks = nil
	t.textures = nil
	t.material = material{}
}

func (t *Tilemap) appendItems(items []renderItem, bounds viewport) []renderItem {
	if t.closed || len(t.textures) == 0 {
		return items
	}
	base := renderItem{image: t.textures[0].image, transform: NewTransform(0, 0, 0)}
	if t.material.emission != nil {
		base.emission, base.strength = t.material.emission.image, 1
	}
	if t.material.normal != nil {
		base.normals = t.material.normal.image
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
			base.vao, base.indices = c.staticMesh.vao, c.staticCount
			items = append(items, base)
		}
		if c.animatedCount > 0 {
			if c.dirty {
				v, _ := t.chunkVertices(true, c.cells)
				gl.BindBuffer(gl.ARRAY_BUFFER, c.animatedMesh.vbo)
				gl.BufferData(gl.ARRAY_BUFFER, 4*len(v), gl.Ptr(v), gl.DYNAMIC_DRAW)
				c.dirty = false
			}
			base.vao, base.indices = c.animatedMesh.vao, c.animatedCount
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
					if anim.waveScale != 0 {
						// Use map coordinates so the phase stays stable across chunk boundaries.
						delta := waveOffsets[(anim.index+3*col+5*row)%len(waveOffsets)]
						xf += float32(delta.X) * anim.waveScale
						yf += float32(delta.Y) * anim.waveScale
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
