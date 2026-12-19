package engine

type Atlas struct {
	texture    Image // The atlas itself
	tileSize   int   // Pixel size of each individual sprite
	atlasWidth int   // Number of columns
}

// Deprecated: Use [Scene2D.LoadClip], [Assets.LoadClip] or [Assets.LoadTilemap] instead.
// NewAtlas panics on error and cannot be released until shutdown.
func NewAtlas(filepath string, tileSize, atlasWidth int) Atlas {
	if tileSize <= 0 || atlasWidth <= 0 {
		panic("engine: invalid atlas dimensions")
	}
	tex, err := NewImage(filepath)
	if err != nil {
		panic(err)
	}
	if tex.width != float32(atlasWidth)*float32(tileSize) || int(tex.height)%tileSize != 0 {
		tex.cleanup.release()
		panic("engine: image does not match atlas dimensions")
	}
	return Atlas{
		texture:    tex,
		tileSize:   tileSize,
		atlasWidth: atlasWidth,
	}
}

func (a Atlas) offset(index int) (float32, float32) {
	xOff := float32((index % a.atlasWidth)) / float32(a.atlasWidth)
	row := index / a.atlasWidth
	yOff := float32(row) * float32(a.tileSize) / a.texture.height
	return float32(xOff), float32(yOff)
}
