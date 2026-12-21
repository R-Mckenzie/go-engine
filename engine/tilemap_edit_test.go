package engine

import (
	"image"
	"testing"
	"time"
)

func TestLayerVisibility(t *testing.T) {
	a := &tileAnimation{frames: []int{0, 1}, durations: []time.Duration{time.Second, time.Second}}
	m := Tilemap{layers: []tileLayer{{"floor", true}, {"neon", false}, {"floor", false}},
		textures: []Texture{{}}, tileSize: 10,
		animatedTiles: map[int]*tileAnimation{0: a},
		chunks:        []tileChunk{{layer: 1, cells: image.Rect(0, 0, 1, 1), animations: []*tileAnimation{a}, staticMesh: &mesh{}, staticCount: 6}}}
	for _, name := range []string{"floor", "Collision", "Neon", "missing"} {
		if m.SetLayerVisible(name, false) == nil {
			t.Fatalf("accepted %q", name)
		}
	}
	if !m.layers[0].visible {
		t.Fatal("ambiguous edit changed first layer")
	}
	m.Update(time.Second)
	if len(m.appendItems(nil, viewport{})) != 0 || !m.chunks[0].dirty {
		t.Fatal("hidden layer should skip rendering and retain pending frame")
	}
	m.material.emission = &Texture{image: Image{id: 42}}
	for _, visible := range []bool{true, true, false, true} {
		if err := m.SetLayerVisible("neon", visible); err != nil {
			t.Fatal(err)
		}
		items := m.appendItems(nil, viewport{})
		if visible {
			if len(items) != 1 || items[0].emission.id != 42 || items[0].strength != 1 {
				t.Fatal("missing visible layer or emission")
			}
		} else if len(items) != 0 {
			t.Fatal("hidden layer rendered")
		}
	}
	m.Close()
	if m.SetLayerVisible("neon", false) == nil {
		t.Fatal("edited closed map")
	}
}

func TestSetCollision(t *testing.T) {
	m := Tilemap{width: 4, height: 2, tileSize: 10}
	for _, p := range []image.Point{{-1, 1}, {4, 0}, {1, -1}, {0, 2}} {
		if m.SetCollision(p.X, p.Y, true) == nil {
			t.Fatalf("accepted %v", p)
		}
	}
	if err := m.SetCollision(2, 1, false); err != nil || m.collision != nil {
		t.Fatal("clearing empty map should be a no-op")
	}
	for _, solid := range []bool{true, true, false, true, false} {
		if err := m.SetCollision(2, 1, solid); err != nil {
			t.Fatal(err)
		}
		if IsClear(NewCollider(2, 2, 25, 15), &m, MapLayer) == solid || CollidesMapPoint(m, 25, 5) || !CollidesMapPoint(m, 40, 15) {
			t.Fatalf("bad clearance for solid=%v", solid)
		}
		hit, ok := CastSegment(Vec2{5, 15}, Vec2{35, 15}, &m, MapLayer)
		if ok != solid || ok && (hit.Kind != HitTile || hit.TileX != 2 || hit.TileY != 1) {
			t.Fatalf("solid=%v: %+v", solid, hit)
		}
		b := KinematicBody{Solid: Solid{Bounds: NewCollider(2, 2, 5, 15)}, Mask: MapLayer}
		end, blocked := b.Sweep(30, 0, &m)
		motion := b.Move(Vec2{30, 0}, &m)
		wantX := 34
		if solid {
			wantX = 18
		}
		if blocked != solid || motion.BlockedX != solid || motion.End != end || end.X != wantX {
			t.Fatalf("solid=%v: sweep %v, motion %+v", solid, end, motion)
		}
	}
	m.Close()
	if m.SetCollision(2, 1, true) == nil {
		t.Fatal("edited closed map")
	}
}
