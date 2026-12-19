package engine

import (
	"fmt"
	"io/fs"

	"github.com/faiface/beep"
	"github.com/go-gl/gl/v4.1-core/gl"
	"github.com/go-gl/mathgl/mgl32"
)

// Assets caches files by path for one lifetime. Use on the game thread.
// Images, textures, fonts and sounds are valid only until Unload.
type Assets struct {
	files       fs.FS
	edits       fs.FS
	watches     []assetWatch
	images      map[string]Image
	missingMaps map[string]bool
	fonts       map[string]*Font
	sounds      map[string]*Sound
	music       map[string]*Sound
}

func NewAssets(files fs.FS) *Assets {
	return &Assets{
		files:       files,
		images:      make(map[string]Image),
		missingMaps: make(map[string]bool),
		fonts:       make(map[string]*Font),
		sounds:      make(map[string]*Sound),
		music:       make(map[string]*Sound),
	}
}

func cached[T any](cache map[string]T, files fs.FS, name string, decode func([]byte) (T, error)) (T, error) {
	if value, ok := cache[name]; ok {
		return value, nil
	}
	var zero T
	data, err := fs.ReadFile(files, name)
	if err != nil {
		return zero, err
	}
	value, err := decode(data)
	if err != nil {
		return zero, fmt.Errorf("load %q: %w", name, err)
	}
	cache[name] = value
	return value, nil
}

func (a *Assets) Image(name string) (Image, error) {
	if a.edits == nil {
		return cached(a.images, a.files, name, decodeImage)
	}
	return cached(a.images, a.files, name, func(data []byte) (Image, error) {
		img, err := decodeImage(data)
		if err == nil {
			a.watch(name, data, img.replacePixels)
		}
		return img, err
	})
}

// Texture shares its GPU allocation with Image for the same path.
func (a *Assets) Texture(name string) (Texture, error) {
	img, err := a.Image(name)
	if err != nil {
		return Texture{}, err
	}
	return Texture{image: img, texCoords: mgl32.Vec4{0, 1, 0, 1}}, nil
}

func (a *Assets) Font(name string) (*Font, error) {
	return cached(a.fonts, a.files, name, decodeFont)
}

func (a *Assets) Sound(name string) (*Sound, error) {
	return cached(a.sounds, a.files, name, func(data []byte) (*Sound, error) { return decodeSound(name, data) })
}

// Music caches a streaming source. Loop opens the decoder on first playback.
func (a *Assets) Music(name string) (*Sound, error) {
	if track := a.music[name]; track != nil {
		return track, nil
	}
	files := a.files
	if _, err := fs.Stat(files, name); err != nil {
		return nil, err
	}
	track := &Sound{open: func() (beep.StreamSeekCloser, beep.Format, error) { return openMusic(files, name) }}
	a.music[name] = track
	return track, nil
}

// Len counts cached files, including each font once regardless of size.
func (a *Assets) Len() int { return len(a.images) + len(a.fonts) + len(a.sounds) + len(a.music) }

// Unload releases all cached assets. The cache can be reused.
func (a *Assets) Unload() {
	for _, img := range a.images {
		gl.DeleteTextures(1, &img.id)
	}
	for _, font := range a.fonts {
		for _, atlas := range font.atlas {
			gl.DeleteTextures(1, &atlas.id)
		}
		*font = Font{}
	}
	for _, sound := range a.sounds {
		sound.release()
	}
	for _, track := range a.music {
		track.release()
	}
	a.watches = nil
	clear(a.music)
	clear(a.images)
	clear(a.missingMaps)
	clear(a.fonts)
	clear(a.sounds)
}
