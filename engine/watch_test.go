package engine

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/go-gl/gl/v4.1-core/gl"
	"github.com/go-gl/mathgl/mgl32"
	"github.com/lafriks/go-tiled"
)

func TestDefinitionReload(t *testing.T) {
	s := clipScene(t)
	a := s.assets
	files := a.files.(fstest.MapFS)
	a.edits = files
	const hero = `{"idle":{"image":"idle.png","frameWidth":32,"frameHeight":32,"fps":10},
	"run":{"image":"grid.png","frameWidth":32,"frameHeight":32,"fps":10},
	"colliderWidth":6,"colliderHeight":4,"footOffset":8,"speed":100}`
	const torch = `{"animation":{"image":"idle.png","frameWidth":32,"frameHeight":32,"fps":10},
	"light":{"radius":120,"intensity":1,"height":40},"scale":2}`
	files["hero.json"] = &fstest.MapFile{Data: []byte(hero)}
	files["torch.json"] = &fstest.MapFile{Data: []byte(torch)}
	c, err := s.LoadCharacter("hero.json")
	if err != nil {
		t.Fatal(err)
	}
	removed, err := s.LoadCharacter("hero.json")
	if err != nil {
		t.Fatal(err)
	}
	removed.Sprite.Remove()
	c.At(90, 100)
	c.Body.remainder = mgl32.Vec2{.25, -.375}
	sprite := c.Sprite
	p, err := a.LoadPrefab("torch.json")
	if err != nil {
		t.Fatal(err)
	}
	entity, err := p.Factory(MapObject{X: 30, Y: 50, Properties: tiled.Properties{&tiled.Property{Name: "color", Value: "#ff00ff"}}})
	if err != nil {
		t.Fatal(err)
	}
	v := entity.(*prefabInstance)
	original := c.opts
	clip := p.clip
	for _, bad := range []string{"{", strings.Replace(hero, "100", "0", 1), strings.Replace(hero, "idle.png", "attack.png", 1)} {
		files["hero.json"].Data = []byte(bad)
		files["torch.json"].Data = []byte(strings.Replace(torch, "120", "0", 1))
		a.reloadAssets()
		v.Update(0)
		if c.opts != original || v.clip != clip || v.light.Radius != 120 {
			t.Fatal("failed edit changed live data")
		}
	}
	delete(files, "torch.json")
	a.reloadAssets()
	files["torch.json"] = &fstest.MapFile{Data: []byte(strings.Replace(torch, "120", "140", 1))}
	files["hero.json"].Data = []byte(strings.NewReplacer("100", "150", "Offset\":8", "Offset\":6").Replace(hero))
	a.reloadAssets()
	v.Update(0)
	x, y := c.Body.Bounds.Center()
	if removed.opts.Speed != 100 || removed.Sprite.IsPlaying() || c.Body.remainder != (mgl32.Vec2{.25, -.375}) || !s.hasClip(c.opts.Idle) {
		t.Fatal("reload changed removed actor, lost movement or bypassed clip cache")
	}
	if c.opts.Speed != 150 || x != 90 || y != 106 || c.Sprite != sprite || s.World.Len() != 1 || !sprite.IsPlaying() {
		t.Fatal("character reload lost position, identity or playback")
	}
	if v.light.Radius != 140 || v.light.Colour != Hex(0xff00ff) || v.sprite.Position() != (mgl32.Vec2{30, 50}) {
		t.Fatal("prefab edit lost instance override or position")
	}
	clip = p.clip
	a.reloadAssets()
	if p.clip != clip || len(a.watches) != 2 {
		t.Fatal("unchanged files reloaded or watches duplicated")
	}
}

func TestWatchLifetime(t *testing.T) {
	g := Game{Assets: NewAssets(nil), SceneAssets: NewAssets(nil)}
	g.WatchAssets()
	g.WatchAssets()
	for _, a := range []*Assets{g.Assets, g.SceneAssets} {
		if !g.watchShaders || a.edits == nil {
			t.Fatal("development watching disabled")
		}
		a.watch("test", nil, func([]byte) error { return nil })
		a.Unload()
		if len(a.watches) != 0 || a.edits == nil {
			t.Fatal("unload should clear registrations and retain watch mode")
		}
	}
}

// Called inside TestAssetGPU's context.
func checkTextureReload(t *testing.T) {
	t.Helper()
	encode := func(width int, red byte) []byte {
		img := image.NewRGBA(image.Rect(0, 0, width, 1))
		img.SetRGBA(0, 0, color.RGBA{R: red, A: 255})
		var b bytes.Buffer
		if err := png.Encode(&b, img); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	files := fstest.MapFS{"a.png": {Data: encode(1, 0)}}
	a := NewAssets(files)
	defer a.Unload()
	a.edits = files
	tex, err := a.Texture("a.png")
	if err != nil {
		t.Fatal(err)
	}
	id := tex.image.id
	for _, tc := range []struct {
		data []byte
		want byte
	}{
		{encode(1, 255), 255}, {[]byte("broken"), 255}, {encode(2, 0), 255}, {encode(1, 0), 0},
	} {
		files["a.png"].Data = tc.data
		a.reloadAssets()
		tex.image.Use()
		var pixel [4]byte
		gl.GetTexImage(gl.TEXTURE_2D, 0, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&pixel[0]))
		if pixel[0] != tc.want || a.images["a.png"].id != id || gl.GetError() != gl.NO_ERROR {
			t.Fatalf("pixel %v want red %d on original texture", pixel, tc.want)
		}
	}
	a.Unload()
	if tex.image.gpuID() != 0 || tex.image.replacePixels(encode(1, 1)) == nil || gl.IsTexture(id) {
		t.Fatal("watched texture survived unload")
	}
}
