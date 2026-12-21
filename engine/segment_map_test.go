package engine

import "testing"

func TestCastSegmentMap(t *testing.T) {
	tiles := &Tilemap{width: 3, height: 3, tileSize: 10, collision: []int{-1, -1, -1, -1, 0, -1, -1, -1, -1}}
	const target = MapLayer << 1
	obj := Solid{Bounds: NewCollider(2, 2, 11, 15), Layer: target}
	for _, tc := range []struct {
		start, end, point, normal Vec2
		kind                      HitKind
	}{
		{Vec2{5, 15}, Vec2{40, 15}, Vec2{10, 15}, Vec2{-1, 0}, HitTile},
		{Vec2{25, 20}, Vec2{20, 20}, Vec2{20, 20}, Vec2{1, 0}, HitTile},
		{Vec2{15, 25}, Vec2{15, 5}, Vec2{15, 20}, Vec2{0, 1}, HitTile},
		{Vec2{15, 15}, Vec2{15, 15}, Vec2{15, 15}, Vec2{}, HitTile},
		{Vec2{5, 5}, Vec2{5, 30}, Vec2{5, 30}, Vec2{0, -1}, HitBoundary},
		{Vec2{5, 5}, Vec2{-5, -5}, Vec2{0, 0}, Vec2{1, 0}, HitBoundary},
		{Vec2{-2, 5}, Vec2{5, 5}, Vec2{-2, 5}, Vec2{}, HitBoundary},
	} {
		hit, ok := CastSegment(tc.start, tc.end, tiles, MapLayer|target, obj)
		if !ok || hit.Kind != tc.kind || hit.Point != tc.point || hit.Normal != tc.normal || (hit.Kind == HitTile && (hit.TileX != 1 || hit.TileY != 1)) {
			t.Errorf("%v to %v got %+v, %v", tc.start, tc.end, hit, ok)
		}
	}
	if hit, ok := CastSegment(Vec2{5, 15}, Vec2{40, 15}, tiles, target, obj); !ok || hit.Kind != HitSolid {
		t.Fatalf("map mask ignored: %+v", hit)
	}
	for _, end := range []Vec2{{5, 5}, {9.99, 9.99}, {29, 9}} {
		if hit, ok := CastSegment(Vec2{5, 5}, end, tiles, MapLayer); ok {
			t.Errorf("unexpected hit to %v: %+v", end, hit)
		}
	}
	tiles.collision = nil
	if hit, ok := CastSegment(Vec2{5, 15}, Vec2{40, 15}, tiles, MapLayer); !ok || hit.Kind != HitBoundary || hit.Distance != 25 {
		t.Errorf("missing boundary without collision cells: %+v", hit)
	}
}
