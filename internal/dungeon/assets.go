package dungeon

import (
	"fmt"
	"image/png"
	"io/fs"
	"path"
	"strings"

	"github.com/R-Mckenzie/go-engine/engine"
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
	a := engine.NewAssets(files)
	defer a.Unload()
	if _, err := a.Font("res/ProggyClean.ttf"); err != nil {
		return err
	}
	if err := engine.ValidatePrefab(files, "res/torch.json"); err != nil {
		return err
	}
	required := []string{"res/music.mp3", "res/shot.mp3", "res/ui9slice.png", "res/hero_idle.png", "res/hero_run.png", "res/hero_attack.png", "shaders/postprocessVertex.glsl", "shaders/funkyEdgesFragment.glsl"}
	for _, stem := range []string{"atlas", "guard", "warden", "door", "vault_door"} {
		required = append(required, "res/"+stem+".png", "res/"+stem+"_n.png")
	}
	for name, file := range roomMaps {
		m, err := tiled.LoadFile(file, tiled.WithFileSystem(files))
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if len(m.Tilesets) == 0 || m.Tilesets[0].TileCount == 0 {
			return fmt.Errorf("%s: missing atlas tileset", name)
		}
		objects, err := engine.LoadMapObjectsFS(files, file, 2)
		if err != nil {
			return err
		}
		if _, err := objects.SpawnPoint("start"); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		for _, o := range objects {
			if o.Class == "Pickup" {
				required = append(required, o.Properties.GetString("texture"))
			}
			if o.Class == "Door" && roomMaps[o.Properties.GetString("target")] == "" {
				return fmt.Errorf("%s: unknown door target on object %d", name, o.ID)
			}
		}
	}
	for _, name := range required {
		info, err := fs.Stat(files, name)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("expected an asset file: %s", name)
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
		switch strings.ToLower(path.Ext(name)) {
		case ".mp3", ".wav":
			if _, err := a.Sound(name); err != nil {
				return err
			}
		case ".png":
			if _, err := png.Decode(f); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		return nil
	})
}
