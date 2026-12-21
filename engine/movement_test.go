package engine

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

const actorLayer = MapLayer << 1
const crateLayer = MapLayer << 2

func actor(x, y int) KinematicBody {
	return KinematicBody{Solid: Solid{Bounds: NewCollider(2, 2, x, y), Layer: actorLayer}, Mask: MapLayer | crateLayer}
}

func TestMoveAndSlide(t *testing.T) {
	tiles := Tilemap{width: 3, height: 3, tileSize: 10, collision: []int{-1, -1, -1, -1, 0, -1, -1, -1, -1}}
	for _, tc := range []struct {
		x, y               int
		delta              mgl32.Vec2
		wantX, wantY       int
		blockedX, blockedY bool
	}{
		{5, 15, mgl32.Vec2{20, 7}, 9, 22, true, false},
		{25, 15, mgl32.Vec2{-20, -7}, 21, 8, true, false},
		{15, 5, mgl32.Vec2{0, 20}, 15, 9, false, true},
		{15, 25, mgl32.Vec2{0, -20}, 15, 21, false, true},
		{5, 5, mgl32.Vec2{-100, -100}, 1, 1, true, true},
		{25, 25, mgl32.Vec2{100, 100}, 29, 29, true, true},
		{5, 15, mgl32.Vec2{4, 0}, 9, 15, false, false},
	} {
		b := actor(tc.x, tc.y)
		m := b.Move(tc.delta, &tiles)
		x, y := m.End.Center()
		if x != tc.wantX || y != tc.wantY || m.BlockedX != tc.blockedX || m.BlockedY != tc.blockedY || m.End != b.Bounds || CollidesMapCollider(tiles, b.Bounds) {
			t.Errorf("move %+v got %+v", tc, m)
		}
	}
}

func TestSolidLayers(t *testing.T) {
	b := actor(0, 0)
	ignored := Solid{Bounds: NewCollider(1, 2, 3, 0), Layer: actorLayer}
	crate := Solid{Bounds: NewCollider(1, 2, 8, 0), Layer: crateLayer}
	m := b.Move(mgl32.Vec2{100, 0}, nil, ignored, crate)
	if !m.BlockedX || m.End.X != 6 {
		t.Fatalf("missed thin solid or hit excluded layer: %+v", m)
	}
	b.Mask = 0
	m = b.Move(mgl32.Vec2{100, 0}, &Tilemap{}, crate)
	if m.BlockedX || m.End.X != 106 {
		t.Fatalf("zero mask blocked movement: %+v", m)
	}
}

func TestFractionalTravel(t *testing.T) {
	b := actor(0, 0)
	for range 2 {
		b.Move(mgl32.Vec2{.25, -.25}, nil)
	}
	before := b.Bounds
	for range 3 {
		b.Move(mgl32.Vec2{}, nil)
	}
	if b.Bounds != before {
		t.Fatal("stationary body drifted")
	}
	for range 2 {
		b.Move(mgl32.Vec2{.25, -.25}, nil)
	}
	if x, y := b.Bounds.Center(); x != 1 || y != -1 {
		t.Fatal("fractional movement lost")
	}
	b.Move(mgl32.Vec2{.4, .4}, nil)
	b.SetPos(0, 0)
	b.Move(mgl32.Vec2{.4, .4}, nil)
	if x, y := b.Bounds.Center(); x != 0 || y != 0 {
		t.Fatal("teleport retained travel")
	}
}

func TestTriggerContact(t *testing.T) {
	b := actor(0, 0)
	trigger := Trigger{Bounds: NewCollider(2, 2, 5, 0), Mask: actorLayer}
	for _, tc := range []struct {
		dx   float32
		want TriggerContact
	}{
		{3, TriggerContact{}},
		{1, TriggerContact{Entered: true, Inside: true}},
		{1, TriggerContact{Inside: true}},
		{2, TriggerContact{Exited: true}},
		{-10, TriggerContact{Entered: true, Exited: true}},
	} {
		m := b.Move(mgl32.Vec2{tc.dx, 0}, nil)
		if got := trigger.Check(m); got != tc.want {
			t.Errorf("motion %+v got %+v want %+v", m, got, tc.want)
		}
	}
}

func TestTriggerFollowsResolvedSlide(t *testing.T) {
	b := actor(0, 0)
	wall := Solid{Bounds: NewCollider(2, 40, 6, 0), Layer: crateLayer}
	m := b.Move(mgl32.Vec2{20, 20}, nil, wall)
	for _, tc := range []struct {
		x, y int
		mask CollisionLayer
		hit  bool
	}{
		{4, 10, actorLayer, true}, // vertical slide
		{4, 10, crateLayer, false},
		{10, 0, actorLayer, false}, // beyond wall
		{0, 10, actorLayer, false}, // outside both sweeps
	} {
		trigger := Trigger{Bounds: NewCollider(1, 1, tc.x, tc.y), Mask: tc.mask}
		if got := trigger.Check(m); got.Entered != tc.hit || got.Exited != tc.hit || got.Inside {
			t.Errorf("%+v got %+v", tc, got)
		}
	}
}

func TestSweepMap(t *testing.T) {
	tiles := Tilemap{width: 3, height: 3, tileSize: 10, collision: []int{-1, -1, -1, -1, 0, -1, -1, -1, -1}}
	for _, tc := range []struct{ x, y, dx, dy, wantX, wantY int }{
		{5, 5, 20, 20, 9, 9},
		{25, 25, -20, -20, 21, 21},
		{5, 5, 100, 10, 29, 7},
		{25, 25, -10, 100, 25, 29},
		{5, 5, -100, -100, 1, 1},
		{5, 9, 100, 0, 29, 9},
		{5, 15, 20, 0, 9, 15},
	} {
		b := actor(tc.x, tc.y)
		end, blocked := b.Sweep(tc.dx, tc.dy, &tiles)
		if !blocked || end != b.Bounds.SetPos(tc.wantX, tc.wantY) || !IsClear(end, &tiles, b.Mask) {
			t.Errorf("%+v got %+v, blocked %v", tc, end, blocked)
		}
	}
	b := actor(5, 5)
	b.Mask = 0
	if end, blocked := b.Sweep(50, 50, &tiles); blocked || end != b.Bounds.SetPos(55, 55) {
		t.Fatal("masked map blocked sweep")
	}
}
