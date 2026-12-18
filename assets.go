package main

import (
	"fmt"
	"image/png"
	"io/fs"
	"path"

	"github.com/lafriks/go-tiled"
)

// checkAssets exercises the packaged filesystem without opening a window or audio device.
func checkAssets() error {
	for _, name := range []string{"test", "vault", "crypt", "sanctum"} {
		m, err := tiled.LoadFile("res/"+name+".tmx", tiled.WithFileSystem(gameFiles))
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if len(m.Tilesets) == 0 || m.Tilesets[0].TileCount == 0 {
			return fmt.Errorf("%s: missing atlas tileset", name)
		}
	}
	return fs.WalkDir(gameFiles, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		f, err := gameFiles.Open(name)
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
