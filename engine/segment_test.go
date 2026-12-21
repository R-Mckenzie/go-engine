package engine_test

import (
	"math"
	"testing"

	"github.com/R-Mckenzie/go-engine/engine"
)

func TestCastSegmentStraightPath(t *testing.T) {
	const target = engine.MapLayer << 1
	targets := []engine.Solid{
		{Bounds: engine.NewCollider(1, 1, 5, 0), Layer: target}, // on the X-first walking path
		{Bounds: engine.NewCollider(1, 1, 5, 5), Layer: target},
	}
	for _, tc := range []struct {
		start, end, point, normal engine.Vec2
		index                     int
	}{
		{engine.Vec2{}, engine.Vec2{10, 10}, engine.Vec2{5, 5}, engine.Vec2{-1, 0}, 1},
		{engine.Vec2{10, 10}, engine.Vec2{}, engine.Vec2{6, 6}, engine.Vec2{1, 0}, 1},
		{engine.Vec2{}, engine.Vec2{10, 0}, engine.Vec2{5, 0}, engine.Vec2{-1, 0}, 0},
	} {
		hit, ok := engine.CastSegment(tc.start, tc.end, nil, target, targets...)
		if !ok || hit.Kind != engine.HitSolid || hit.SolidIndex != tc.index || hit.Point != tc.point || hit.Normal != tc.normal || math.Abs(float64(hit.Distance-tc.point.Sub(tc.start).Len())) > 1e-5 {
			t.Errorf("%v to %v got %+v, %v", tc.start, tc.end, hit, ok)
		}
	}
}

func TestCastSegmentFilteringAndOrder(t *testing.T) {
	const enemy = engine.MapLayer << 1
	const shooter = enemy << 1
	start, end := engine.Vec2{}, engine.Vec2{10, 0}
	self := engine.Solid{Bounds: engine.NewCollider(2, 2, 0, 0), Layer: shooter}
	near := engine.Solid{Bounds: engine.NewCollider(2, 2, 4, 0), Layer: enemy}
	far := engine.Solid{Bounds: engine.NewCollider(2, 2, 8, 0), Layer: enemy}
	for _, targets := range [][]engine.Solid{{self, far, near}, {near, self, far}} {
		hit, ok := engine.CastSegment(start, end, nil, enemy, targets...)
		if !ok || targets[hit.SolidIndex] != near || hit.Distance != 3 {
			t.Errorf("expected nearest enemy, got %+v", hit)
		}
	}
	wall := engine.Solid{Bounds: near.Bounds, Layer: engine.MapLayer}
	if hit, ok := engine.CastSegment(start, end, nil, enemy|engine.MapLayer, near, wall); !ok || hit.SolidIndex != 1 {
		t.Errorf("wall lost tie: %+v", hit)
	}
}
