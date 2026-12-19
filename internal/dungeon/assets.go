package dungeon

import (
	"fmt"
	"image/png"
	"io/fs"
	"path"

	"github.com/lafriks/go-tiled"
)

var roomMaps = map[string]string{
	"hall":    "res/test.tmx",
	"vault":   "res/vault.tmx",
	"crypt":   "res/crypt.tmx",
	"sanctum": "res/sanctum.tmx",
}

// CheckAssets validates the packaged files without opening a window or audio device.
func CheckAssets(files fs.FS) error {
	for name, file := range roomMaps {
		m, err := tiled.LoadFile(file, tiled.WithFileSystem(files))
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if len(m.Tilesets) == 0 || m.Tilesets[0].TileCount == 0 {
			return fmt.Errorf("%s: missing atlas tileset", name)
		}
	}
	return fs.WalkDir(files, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		f, err := files.Open(name)
		if err != nil {
			return err
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil {
			return err
		}
		if info.Size() == 0 {
			return fmt.Errorf("empty asset: %s", name)
		}
		if path.Ext(name) == ".png" {
			if _, err := png.Decode(f); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		return nil
	})
}
