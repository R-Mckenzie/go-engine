package engine

import (
	"crypto/sha256"
	"io/fs"
	"log"
	"os"
	"time"
)

type assetWatch struct {
	name      string
	last      [32]byte
	readError string
	apply     func([]byte) error
}

// WatchAssets enables development reloads from the working directory, including
// shaders. Call before loading scenes, prefabs or character definitions.
func (g *Game) WatchAssets() {
	g.WatchShaders()
	for _, a := range []*Assets{g.Assets, g.SceneAssets} {
		if a.edits != nil {
			continue
		}
		a.edits = os.DirFS(".")
		for name, img := range a.images {
			a.watch(name, nil, img.replacePixels)
		}
	}
}

func (g *Game) pollEdits(now time.Time) {
	if !g.watchShaders || now.Before(g.nextEditCheck) {
		return
	}
	g.nextEditCheck = now.Add(500 * time.Millisecond)
	g.Assets.reloadAssets()
	g.SceneAssets.reloadAssets()
	reloadShaders()
}

func (a *Assets) watch(name string, data []byte, apply func([]byte) error) {
	w := assetWatch{name: name, apply: apply}
	if data != nil {
		w.last = sha256.Sum256(data)
	}
	a.watches = append(a.watches, w)
}

func (a *Assets) reloadAssets() {
	for i := range a.watches {
		w := &a.watches[i]
		data, err := fs.ReadFile(a.edits, w.name)
		if err != nil {
			if w.readError != err.Error() {
				log.Printf("Keeping previous %s: %v", w.name, err)
				w.readError = err.Error()
			}
			continue
		}
		w.readError = ""
		sum := sha256.Sum256(data)
		if w.last == sum {
			continue
		}
		w.last = sum
		if err := w.apply(data); err != nil {
			log.Printf("Keeping previous %s: %v", w.name, err)
			continue
		}
		log.Printf("Reloaded %s", w.name)
	}
}
