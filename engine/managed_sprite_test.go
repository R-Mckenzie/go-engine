package engine

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

func TestManagedSprite(t *testing.T) {
	a := NewAssets(fstest.MapFS{})
	a.images["hero.png"] = Image{id: 1, width: 32, height: 16}
	a.images["hero_n.png"] = Image{id: 2, width: 32, height: 16}
	a.images["hero_e.png"] = Image{id: 3, width: 32, height: 16}
	s := NewScene2D(nil)
	if _, err := s.Sprite("hero.png"); err == nil {
		t.Fatal("inactive scene loaded a sprite")
	}
	if err := s.enter(a); err != nil {
		t.Fatal(err)
	}
	defer s.Exit()
	m, err := s.Sprite("hero.png")
	if err != nil {
		t.Fatal(err)
	}
	if m.Layer != 10 || m.Scale != 1 || s.World.Len() != 1 {
		t.Fatal("unexpected defaults")
	}
	m.At(50, 70)
	m.Scale, m.Layer, m.SortOffset = 2, 4, 9
	old := Renderer
	defer func() { Renderer = old }()
	r := &renderer{}
	Renderer = r
	s.World.Draw()
	s.World.Draw()
	if len(r.renderBuffer) != 2 {
		t.Fatal("expected one submission per draw")
	}
	for _, item := range r.renderBuffer {
		if item.width != 64 || item.height != 32 || item.model[12] != m.Position().X() || item.model[13] != m.Position().Y() || item.model[14] != 4 || item.sortY != 79 {
			t.Fatalf("unexpected transform: %+v", item)
		}
		if !item.useNormals || item.normals.id != 2 || item.emission.id != 3 || item.strength != 1 {
			t.Fatal("missing material")
		}
	}
	m.Remove()
	m.Remove()
	if s.World.Len() != 0 || a.Len() != 3 {
		t.Fatal("unexpected sprite lifetime")
	}
}

func TestMaterialDiscovery(t *testing.T) {
	files := fstest.MapFS{}
	a := NewAssets(files)
	img := Image{width: 16, height: 16}
	a.images["a.b.png"] = img
	s := NewScene2D(nil)
	if err := s.enter(a); err != nil {
		t.Fatal(err)
	}
	defer s.Exit()
	if _, err := s.Sprite("missing.png"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	if _, err := s.Sprite("a.b.png"); err != nil {
		t.Fatal(err)
	}
	files["a.b_n.png"] = &fstest.MapFile{Data: []byte("corrupt")}
	if _, err := s.Sprite("a.b.png"); err != nil {
		t.Fatal("missing sibling not cached", err)
	}
	clear(a.images) // Synthetic images have no GPU allocation.
	a.Unload()
	a.images["a.b.png"] = img
	if _, err := s.Sprite("a.b.png"); err == nil || !strings.Contains(err.Error(), "a.b_n.png") {
		t.Fatal(err)
	}
	a.images["custom.png"] = img
	a.images["a.b_e.png"] = Image{width: 17, height: 16}
	opts := MaterialOptions{Normal: "custom.png"}
	if _, err := s.SpriteWithMaterial("a.b.png", opts); err == nil || !strings.Contains(err.Error(), "expected 16x16") {
		t.Fatal(err)
	}
	opts.NoDiscovery = true
	m, err := s.SpriteWithMaterial("a.b.png", opts)
	if err != nil || m.sprite.normal == nil || m.sprite.strength != 0 {
		t.Fatal("override", err)
	}
	opts.Emission = "missing.png"
	if _, err := s.SpriteWithMaterial("a.b.png", opts); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	if s.World.Len() != 3 {
		t.Fatal("registered a failed sprite")
	}
}
