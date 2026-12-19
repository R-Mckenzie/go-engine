package engine

import (
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/lafriks/go-tiled"
)

func TestCharacterManifest(t *testing.T) {
	s := clipScene(t)
	files := s.assets.files.(fstest.MapFS)
	const data = `{"idle":{"image":"idle.png","frameWidth":32,"frameHeight":32,"fps":10},
 "run":{"image":"grid.png","frameWidth":32,"frameHeight":32,"fps":10},
 "colliderWidth":6,"colliderHeight":4,"footOffset":8,"speed":100}`
	for _, tc := range []struct{ old, value, field string }{
		{"100", "0", "Speed"}, {":6", ":0", "ColliderWidth"}, {"grid.png", "missing.png", "run"}, {"32", "19", "FrameWidth"}, {"speed", "speeed", "speeed"}, {data, data + "{}", "trailing"},
	} {
		files["hero.json"] = &fstest.MapFile{Data: []byte(strings.Replace(data, tc.old, tc.value, 1))}
		_, err := s.LoadCharacter("hero.json")
		if err == nil || !strings.Contains(err.Error(), "hero.json") || !strings.Contains(err.Error(), tc.field) || s.World.Len() != 0 {
			t.Fatalf("%s: %v", tc.field, err)
		}
	}
	files["hero.json"] = &fstest.MapFile{Data: []byte(data)}
	hero, err := s.LoadCharacter("hero.json")
	if err != nil {
		t.Fatal(err)
	}
	if hero.opts != characterOptions(t, s) || s.World.Len() != 1 || !hero.Sprite.IsPlaying() {
		t.Fatal("manifest differs from Go setup")
	}
}

func TestPrefab(t *testing.T) {
	s := clipScene(t)
	files := s.assets.files.(fstest.MapFS)
	const def = `{"animation":{"image":"idle.png","frameWidth":32,"frameHeight":32,"fps":10},"scale":2,
 "light":{"radius":120,"intensity":1,"height":40,"flicker":0.1},"color":"#ffaa22","embers":10,"sound":"fire.wav"}`
	files["torch.json"] = &fstest.MapFile{Data: []byte(def)}
	if _, err := s.assets.LoadPrefab("torch.json"); err == nil || !strings.Contains(err.Error(), "fire.wav") {
		t.Fatal(err)
	}
	s.assets.sounds["fire.wav"] = &Sound{}
	p, err := s.assets.LoadPrefab("torch.json")
	if err != nil {
		t.Fatal(err)
	}
	if p.Sound != s.assets.sounds["fire.wav"] {
		t.Fatal("sound was not shared")
	}
	s.Map = &Tilemap{Objects: MapObjects{
		{ID: 1, Class: "Torch", Layer: "FX", X: 20, Y: 30, Properties: tiled.Properties{&tiled.Property{Name: "color", Value: "#ff33ccff"}}},
		{ID: 2, Class: "Torch", Layer: "FX", X: 50, Y: 60},
	}}
	f := ObjectFactories{"Torch": p.Factory}
	if err := s.SpawnLayer("FX", f); err != nil {
		t.Fatal(err)
	}
	a := s.World.entities[0].entity.(*prefabInstance)
	b := s.World.entities[1].entity.(*prefabInstance)
	if a.light.Colour != Hex(0x33ccff) || a.embers.colour != a.light.Colour.Vec4(1) || b.light.Colour != Hex(0xffaa22) || a.sprite.Position() != (mgl32.Vec2{20, 30}) || a.sprite.Scale != 2 {
		t.Fatal("incorrect placement or leaked override")
	}
	initial := a.sprite.FrameIndex()
	if initial == b.sprite.FrameIndex() {
		t.Fatal("synchronised torches")
	}
	s.Update(100 * time.Millisecond)
	if a.sprite.FrameIndex() == initial || a.embers.particles.Len() != 1 {
		t.Fatal("expected animation and embers")
	}
	pos := a.embers.particles.live[0].position
	elapsed := a.light.elapsed
	s.Paused = true
	s.Update(time.Second)
	if a.light.elapsed != elapsed || a.embers.particles.Len() != 1 || a.embers.particles.live[0].position != pos {
		t.Fatal("advanced during pause")
	}
	s.Paused = false
	s.Update(time.Millisecond)
	if a.embers.particles.live[0].position.Y() >= pos.Y() {
		t.Fatal("ember did not rise")
	}
	s.Map.Objects[0].Properties[0].Value = "invalid"
	if err := s.SpawnLayer("FX", f); err == nil || !strings.Contains(err.Error(), `layer "FX" object 1 (Torch): property "color"`) || s.World.Len() != 2 {
		t.Fatal(err)
	}
}

func TestPrefabValidation(t *testing.T) {
	s := clipScene(t)
	files := s.assets.files.(fstest.MapFS)
	for _, field := range []string{`"scale":0`, `"embers":257`, `"light":{"radius":0}`, `"color":"invalid"`, `"unknown":false`} {
		files["bad.json"] = &fstest.MapFile{Data: []byte(`{"animation":{"image":"idle.png","frameWidth":32,"frameHeight":32,"fps":10},` + field + "}")}
		if _, err := s.assets.LoadPrefab("bad.json"); err == nil || !strings.Contains(err.Error(), "bad.json") {
			t.Fatalf("%s: %v", field, err)
		}
	}
}
