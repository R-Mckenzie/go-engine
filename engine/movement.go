package engine

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
)

// CollisionLayer is a bit set. Reserve bit zero for tilemap walls and edges.
type CollisionLayer uint32

const MapLayer CollisionLayer = 1

// Solid blocks bodies whose Mask includes its Layer.
type Solid struct {
	Bounds Collider
	Layer  CollisionLayer
}

// KinematicBody moves in whole pixels and carries fractional travel between ticks.
// Start at a clear position. Mask selects blocking layers, Layer identifies
// this body to triggers and other movers.
type KinematicBody struct {
	Solid
	Mask      CollisionLayer
	remainder mgl32.Vec2
}

// SetPos teleports the body's center and discards pending fractional travel.
func (b *KinematicBody) SetPos(x, y int) {
	b.Bounds = b.Bounds.SetPos(x, y)
	b.remainder = mgl32.Vec2{}
}

// Motion records one horizontal sweep followed by one vertical sweep.
type Motion struct {
	Start, End         Collider
	Layer              CollisionLayer
	BlockedX, BlockedY bool
}

// Move applies a displacement in pixels. Pass nil for an unbounded map.
// Only include other bodies in solids. A blocked axis loses its remainder.
func (b *KinematicBody) Move(delta mgl32.Vec2, tiles *Tilemap, solids ...Solid) Motion {
	m := Motion{Start: b.Bounds, Layer: b.Layer}
	next := b.remainder.Add(delta)
	for _, v := range next {
		if !finite(v) || math.Abs(float64(v)) >= float64(math.MaxInt) {
			panic("engine: displacement outside integer range")
		}
	}
	b.remainder = next
	dx, blockedX := b.travel(0, tiles, solids)
	b.Bounds.X += dx
	dy, blockedY := b.travel(1, tiles, solids)
	b.Bounds.Y += dy
	m.BlockedX, m.BlockedY = blockedX, blockedY
	m.End = b.Bounds
	return m
}

func (b *KinematicBody) travel(axis int, tiles *Tilemap, solids []Solid) (int, bool) {
	distance := int(math.RoundToEven(float64(b.remainder[axis])))
	b.remainder[axis] -= float32(distance)
	blocked := func(step int) bool {
		area := sweep(b.Bounds, step, axis == 0)
		if tiles != nil && b.Mask&MapLayer != 0 && CollidesMapCollider(*tiles, area) {
			return true
		}
		for _, other := range solids {
			if b.Mask&other.Layer != 0 && Collides(area, other.Bounds) {
				return true
			}
		}
		return false
	}
	if distance == 0 || !blocked(distance) {
		return distance, false
	}
	// Swept rectangles grow monotonically. Find the last clear pixel
	// without stepping through every pixel of a fast move.
	clearStep, hit := 0, distance
	for hit-clearStep > 1 || clearStep-hit > 1 {
		mid := clearStep + (hit-clearStep)/2
		if blocked(mid) {
			hit = mid
		} else {
			clearStep = mid
		}
	}
	b.remainder[axis] = 0
	return clearStep, true
}

func sweep(c Collider, step int, horizontal bool) Collider {
	if horizontal {
		c.X += min(step, 0)
		c.width += max(step, -step)
	} else {
		c.Y += min(step, 0)
		c.height += max(step, -step)
	}
	return c
}

// Trigger detects movement by matching layers without blocking it.
type Trigger struct {
	Bounds Collider
	Mask   CollisionLayer
}

type TriggerContact struct {
	Entered, Inside, Exited bool
}

// Check follows the resolved path, including slides. Crossing completely in
// one move reports both Entered and Exited. Inside describes the final position.
func (t Trigger) Check(m Motion) TriggerContact {
	if t.Mask&m.Layer == 0 {
		return TriggerContact{}
	}
	corner := m.Start
	corner.X = m.End.X
	if !Collides(t.Bounds, sweep(m.Start, m.End.X-m.Start.X, true)) &&
		!Collides(t.Bounds, sweep(corner, m.End.Y-m.Start.Y, false)) {
		return TriggerContact{}
	}
	inside := Collides(t.Bounds, m.End)
	return TriggerContact{Entered: !Collides(t.Bounds, m.Start), Inside: inside, Exited: !inside}
}
