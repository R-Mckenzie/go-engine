package engine

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"log"
	"os"
	"slices"
	"time"
)

type assetWatch struct {
	owner     *EntityHandle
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

// WatchFile reads a file and passes its contents to apply. With asset watching
// enabled, apply runs again on the game thread after each edit. Later errors are
// logged, so apply should leave the previous data in place when it fails.
// Call once per file: watches last until Unload.
func (a *Assets) WatchFile(name string, apply func([]byte) error) error {
	data, err := fs.ReadFile(a.files, name)
	if err != nil {
		return err
	}
	if err := apply(data); err != nil {
		return fmt.Errorf("load %q: %w", name, err)
	}
	if a.edits != nil {
		a.watch(name, data, apply)
	}
	return nil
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

func (a *Assets) watch(name string, data []byte, apply func([]byte) error) *assetWatch {
	w := assetWatch{name: name, apply: apply}
	if data != nil {
		w.last = sha256.Sum256(data)
	}
	a.watches = append(a.watches, w)
	return &a.watches[len(a.watches)-1]
}

func (a *Assets) reloadAssets() {
	a.watches = slices.DeleteFunc(a.watches, func(w assetWatch) bool { return w.owner != nil && w.owner.world == nil })
	type edit struct {
		data []byte
		err  error
		sum  [32]byte
	}
	reads := make(map[string]edit)
	for i := range a.watches {
		w := &a.watches[i]
		e, ok := reads[w.name]
		if !ok {
			e.data, e.err = fs.ReadFile(a.edits, w.name)
			e.sum = sha256.Sum256(e.data)
			reads[w.name] = e
		}
		data, err := e.data, e.err
		if err != nil {
			if w.readError != err.Error() {
				log.Printf("Keeping previous %s: %v", w.name, err)
				w.readError = err.Error()
			}
			continue
		}
		w.readError = ""
		sum := e.sum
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
