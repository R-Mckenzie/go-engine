package engine_test

import (
	"testing"

	"github.com/R-Mckenzie/go-engine/engine"
)

func TestStraightSweep(t *testing.T) {
	const wall = engine.MapLayer << 1
	obstacle := engine.Solid{Bounds: engine.NewCollider(1, 10, 10, 5), Layer: wall}
	for _, tc := range []struct {
		name                       string
		x, y, dx, dy, wantX, wantY int
		blocked                    bool
	}{
		{"fast right", 0, 5, 1000, 0, 8, 5, true},
		{"fast left", 20, 5, -1000, 0, 13, 5, true},
		{"diagonal", 0, 0, 20, 10, 8, 4, true},
		{"flush endpoint", 0, 5, 8, 0, 8, 5, false},
		{"along edge", 8, 5, 0, 20, 8, 25, false},
		{"away", 8, 5, -1, 0, 7, 5, false},
		{"into face", 8, 5, 1, 0, 8, 5, true},
		{"stationary", 8, 5, 0, 0, 8, 5, false},
		{"overlap", 10, 5, 20, 0, 10, 5, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := engine.KinematicBody{Mask: wall}
			b.Bounds = engine.NewCollider(4, 3, tc.x, tc.y)
			end, blocked := b.Sweep(tc.dx, tc.dy, nil, obstacle)
			if x, y := end.Center(); x != tc.wantX || y != tc.wantY || blocked != tc.blocked {
				t.Fatalf("got (%d,%d) blocked %v", x, y, blocked)
			}
		})
	}
}

func TestSweepPreservesFractionAndMask(t *testing.T) {
	b := engine.KinematicBody{Mask: engine.MapLayer}
	b.Bounds = engine.NewCollider(1, 1, 0, 0)
	b.Move(engine.Vec2{.4, -.4}, nil)
	before := b
	wall := engine.Solid{Layer: engine.MapLayer, Bounds: engine.NewCollider(1, 1, 5, 5)}
	ignored := engine.Solid{Layer: engine.MapLayer << 1, Bounds: engine.NewCollider(1, 1, 2, 2)}
	end, blocked := b.Sweep(10, 10, nil, ignored, wall)
	if !blocked || end != b.Bounds.SetPos(4, 4) || !engine.IsClear(end, nil, b.Mask, wall) || engine.IsClear(wall.Bounds, nil, b.Mask, wall) || b != before {
		t.Fatalf("unexpected probe %+v, blocked %v, body %+v", end, blocked, b)
	}
	b.Move(engine.Vec2{.2, -.2}, nil)
	if x, y := b.Bounds.Center(); x != 1 || y != -1 {
		t.Fatal("probe lost fractional travel")
	}
}
