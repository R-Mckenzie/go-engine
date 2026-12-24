package engine

import (
	"fmt"
	"image"
	"math"
	"path/filepath"
	"slices"
	"strconv"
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
	layers         []tileLayer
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

type tileLayer struct {
	name    string
	visible bool
	layer   float32 // draw order; 0 sits beneath actors, higher values draw later
}

// tileLayerOrder reads the optional numeric "layer" property from a Tiled
// tile layer. Missing properties use layer zero.
func tileLayerOrder(name string, props tiled.Properties) (float32, error) {
	p := props.Get("layer")
	if p == nil {
		return 0, nil
	}
	v, err := strconv.ParseFloat(p.Value, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || !finite(float32(v)) {
		return 0, fmt.Errorf("layer %q: property \"layer\" must be a finite number, got %q", name, p.Value)
	}
	return float32(v), nil
}

type tileChunk struct {
	layer                      int
	padding                    float32
	vertices                   []float32
	animations                 []*tileAnimation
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
	advanced  bool
	waveScale float32
	frames    []int
	durations []time.Duration
	elapsed   time.Duration
	index     int
}

// Update advances animated tiles using the frame durations from Tiled.
func (t *Tilemap) Update(dt time.Duration) {
	if t.closed || dt <= 0 {
		return
	}
	for _, a := range t.animatedTiles {
		var cycle time.Duration
		for _, d := range a.durations {
			cycle += d
		}
		if cycle <= 0 {
			continue
		}
		remaining := dt % cycle
		for remaining >= a.durations[a.index]-a.elapsed {
			remaining -= a.durations[a.index] - a.elapsed
			a.elapsed = 0
			a.index = (a.index + 1) % len(a.frames)
			a.advanced = true
			t.changed = true
		}
		a.elapsed += remaining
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
// Use a finite orthogonal map with square tiles and a single rectangular atlas.
// Extra collection-of-images tilesets may supply tile objects; those are not
// drawn, and [MapObject].Image names their image.
// Pass an empty normalPath for flat lighting. Scale multiplies tile and object
// coordinates. The Collision layer supplies walls and is excluded from drawing.
// A visual layer's optional numeric "layer" property sets its draw layer
// (default 0), matching sprite layers; values above the actor layer draw in front.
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

	objects, err := mapObjects(m, scale)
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
			animatedTiles[int(t.ID)] = waveAnimation(int(t.ID), max(time.Millisecond, time.Duration(ms)*time.Millisecond), scale)
		}
	}

	// Load the tilemap layers
	var layers []tileLayer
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
			order, err := tileLayerOrder(l.Name, l.Properties)
			if err != nil {
				return Tilemap{}, fmt.Errorf("load tilemap %q: %w", tmxPath, err)
			}
			layers = append(layers, tileLayer{name: l.Name, visible: l.Visible, layer: order})
			static = append(static, layerTiles)
			animated = append(animated, animTiles)
		}
	}

	tileMap := Tilemap{
		Objects:        objects,
		layers:         layers,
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
	// Keep all chunks of a layer together, including animated cells.
	for layer := range static {
		for y := 0; y < m.Height; y += chunkSize {
			for x := 0; x < m.Width; x += chunkSize {
				c := tileChunk{layer: layer, cells: image.Rect(x, y, min(x+chunkSize, m.Width), min(y+chunkSize, m.Height))}
				v, i := tileMap.layerVertices(false, c.cells, static[layer:layer+1], nil, true)
				if len(i) > 0 {
					c.staticMesh, c.staticCount = genMesh(v, i)
				}
				v, i = tileMap.layerVertices(true, c.cells, animated[layer:layer+1], nil, true)
				if len(i) > 0 {
					c.animatedMesh, c.animatedCount = genMesh(v, i)
					c.vertices = v
					for row := c.cells.Min.Y; row < c.cells.Max.Y; row++ {
						for col := c.cells.Min.X; col < c.cells.Max.X; col++ {
							if a := animatedTiles[animated[layer][row*m.Width+col]]; a != nil && !slices.Contains(c.animations, a) {
								c.animations = append(c.animations, a)
								c.padding = max(c.padding, 3*a.waveScale)
							}
						}
					}
				}
				if c.staticCount+c.animatedCount > 0 {
					tileMap.chunks = append(tileMap.chunks, c)
				}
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
	var set *tiled.Tileset
	atlases := 0
	for _, ts := range m.Tilesets {
		if ts == nil {
			return nil, 0, fmt.Errorf("map contains a nil tileset")
		}
		// An external tileset stays unread until one of its tiles is looked up.
		if _, err := m.TileGIDToTile(ts.FirstGID); err != nil {
			return nil, 0, fmt.Errorf("tileset %q: %w", ts.Source, err)
		}
		if !isImageCollection(ts) {
			set = ts
			atlases++
		}
	}
	if atlases != 1 {
		return nil, 0, fmt.Errorf("requires exactly one atlas tileset, got %d", atlases)
	}
	if set.TileWidth != m.TileWidth || set.TileHeight != m.TileHeight || set.Spacing != 0 || set.Margin != 0 {
		return nil, 0, fmt.Errorf("tileset %q must use map tile size %dx%d with zero spacing and margin", set.Name, m.TileWidth, m.TileHeight)
	}
	if set.Columns <= 0 || set.TileCount <= 0 || uint64(set.TileCount) > uint64(^uint32(0)) {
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
		} else if _, err := tileLayerOrder(layer.Name, layer.Properties); err != nil {
			return nil, 0, err
		}
		for i, tile := range layer.Tiles {
			if tile != nil && !tile.IsNil() && isImageCollection(tile.Tileset) {
				return nil, 0, fmt.Errorf("layer %q cell %d uses tileset %q; its images can only be placed as objects", layer.Name, i, tile.Tileset.Name)
			}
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
	rows := (tileCount-1)/atlasWidth + 1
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

// SetLayerVisible changes a visual tile layer for subsequent draws. Names
// are exact and must be unique. Collision is never a visual layer. Hidden
// layers retain their geometry and follow the map's animation clock.
func (t *Tilemap) SetLayerVisible(name string, visible bool) error {
	if t == nil || t.closed {
		return fmt.Errorf("set layer %q: tilemap is closed", name)
	}
	var match *tileLayer
	for i := range t.layers {
		if t.layers[i].name == name {
			if match != nil {
				return fmt.Errorf("tilemap %q: ambiguous visual layer %q", t.mapPath, name)
			}
			match = &t.layers[i]
		}
	}
	if match == nil {
		return fmt.Errorf("tilemap %q: unknown visual layer %q", t.mapPath, name)
	}
	match.visible = visible
	return nil
}

// SetCollision sets a wall at zero-based tile coordinates, independent of
// visual layers. All collision queries see the change immediately. Maps
// without a Collision layer start empty and allocate a grid on the first
// solid edit. Map edges remain solid.
func (t *Tilemap) SetCollision(x, y int, solid bool) error {
	if t == nil || t.closed {
		return fmt.Errorf("set collision (%d, %d): tilemap is closed", x, y)
	}
	if x < 0 || y < 0 || x >= t.width || y >= t.height {
		return fmt.Errorf("tilemap %q: collision cell (%d, %d) outside %dx%d map", t.mapPath, x, y, t.width, t.height)
	}
	if len(t.collision) == 0 {
		if !solid {
			return nil
		}
		t.collision = make([]int, t.width*t.height)
		for i := range t.collision {
			t.collision[i] = -1
		}
	}
	i := y*t.width + x
	if solid {
		t.collision[i] = 0
	} else {
		t.collision[i] = -1
	}
	return nil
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
		base.transform.Pos[2] = t.layers[c.layer].layer
		if t.changed {
			for _, a := range c.animations {
				c.dirty = c.dirty || a.advanced
			}
		}
		// Hidden chunks, like off-screen chunks, need the latest frame on return.
		if !t.layers[c.layer].visible {
			continue
		}
		lo, hi := c.cells.Min.Mul(t.tileSize), c.cells.Max.Mul(t.tileSize)
		if !bounds.intersects(float32(lo.X)-c.padding, float32(lo.Y)-c.padding, float32(hi.X)+c.padding, float32(hi.Y)+c.padding) {
			continue
		}
		if c.staticCount > 0 {
			base.vao, base.indices = c.staticMesh.vao, c.staticCount
			items = append(items, base)
		}
		if c.animatedCount > 0 {
			if c.dirty {
				v, _ := t.layerVertices(true, c.cells, t.animatedLayers[c.layer:c.layer+1], c.vertices[:0], false)
				gl.BindBuffer(gl.ARRAY_BUFFER, c.animatedMesh.vbo)
				gl.BufferSubData(gl.ARRAY_BUFFER, 0, 4*len(v), gl.Ptr(v))
				c.dirty = false
			}
			base.vao, base.indices = c.animatedMesh.vao, c.animatedCount
			items = append(items, base)
		}
	}
	for _, a := range t.animatedTiles {
		a.advanced = false
	}
	t.changed = false
	return items
}

func (t *Tilemap) vertices(animated bool) ([]float32, []uint32) {
	var layers [][]int
	if animated {
		layers = t.animatedLayers
	} else {
		layers = t.staticLayers
	}

	return t.layerVertices(animated, image.Rect(0, 0, t.width, t.height), layers, nil, true)
}

func (t *Tilemap) layerVertices(animated bool, cells image.Rectangle, layers [][]int, vertices []float32, buildIndices bool) ([]float32, []uint32) {
	var indices []uint32
	offset := uint32(0)
	for _, layer := range layers {
		for row := cells.Min.Y; row < cells.Max.Y; row++ {
			for col := cells.Min.X; col < cells.Max.X; col++ {
				i := row*t.width + col
				tile := layer[i]
				if tile == -1 {
					continue
				}

				xf, yf := float32(col*t.tileSize), float32(row*t.tileSize)
				size := float32(t.tileSize)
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
					xf, yf, 0, tex.texCoords[0], tex.texCoords[2],
					xf+size, yf, 0, tex.texCoords[1], tex.texCoords[2],
					xf+size, yf+size, 0, tex.texCoords[1], tex.texCoords[3],
					xf, yf+size, 0, tex.texCoords[0], tex.texCoords[3],
				)

				if buildIndices {
					indices = append(indices,
						0+offset, 1+offset, 3+offset,
						1+offset, 2+offset, 3+offset,
					)
					offset += 4
				}
			}
		}
	}
	return vertices, indices
}

// PixelSize returns the scaled map width and height in world pixels.
func (t Tilemap) PixelSize() (int, int) {
	return t.width * t.tileSize, t.height * t.tileSize
}
