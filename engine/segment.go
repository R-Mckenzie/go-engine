package engine

import "math"

// HitKind identifies the geometry struck by a segment.
type HitKind uint8

const (
	HitBoundary HitKind = iota + 1
	HitTile
	HitSolid
)

// SegmentHit describes the first contact in world pixels. Normal points
// out of the obstacle (into the map for a boundary).
type SegmentHit struct {
	Kind          HitKind
	Point, Normal Vec2
	Distance      float32
	TileX, TileY  int // Cell coordinates for HitTile.
	SolidIndex    int // Index in the supplied slice for HitSolid.
}

// CastSegment traces a point from start to end without sliding. Pass nil for
// an unbounded map. The mask selects layers as in KinematicBody.Move. Omit
// the shooter or set its layer to zero in the query slice to skip it.
//
// Both endpoints, grazing contacts and rectangle edges count. Starting on
// or inside an obstacle (including on or outside the map perimeter) hits at
// distance zero with a zero normal, even for a zero-length segment.
// Corner entries prefer the X normal. Equal distances prefer the map edge,
// then tiles in row order, then solids matching MapLayer, then other solids.
// Within each group of solids the first supplied wins.
func CastSegment(start, end Vec2, tiles *Tilemap, mask CollisionLayer, solids ...Solid) (SegmentHit, bool) {
	var hit SegmentHit
	var delta [2]float64
	for axis := range 2 {
		if !finite(start[axis]) || !finite(end[axis]) {
			return hit, false
		}
		delta[axis] = float64(end[axis]) - float64(start[axis])
	}
	origin := [2]float64{float64(start[0]), float64(start[1])}
	best := math.Inf(1)
	if tiles != nil && mask&MapLayer != 0 {
		w, h := tiles.PixelSize()
		for axis, limit := range [2]int{w, h} {
			p := float64(start[axis])
			if p <= 0 || p >= float64(limit) {
				return SegmentHit{Kind: HitBoundary, Point: start}, true
			}
			if delta[axis] == 0 {
				continue
			}
			edge, sign := float64(limit), float32(-1)
			if delta[axis] < 0 {
				edge, sign = 0, 1
			}
			if t := (edge - p) / delta[axis]; t <= 1 && t < best {
				best = t
				hit = SegmentHit{Kind: HitBoundary}
				hit.Normal[axis] = sign
			}
		}

		if len(tiles.collision) > 0 {
			size := tiles.tileSize
			// Include both neighbours when the segment lies on a grid line.
			cells := func(axis, limit int) (int, int) {
				a, b := float64(start[axis]), float64(end[axis])
				lo, hi := max(0, min(a, b)), min(float64(limit), max(a, b))
				return max(0, (int(lo)-1)/size), min(limit/size-1, int(hi)/size)
			}
			left, right := cells(0, w)
			top, bottom := cells(1, h)
			for y := top; y <= bottom; y++ {
				for x := left; x <= right; x++ {
					if !tiles.blockedCell(x, y) {
						continue
					}
					cell := Collider{X: x * size, Y: y * size, width: size, height: size}
					if t, n, ok := segmentBox(origin, delta, Collider{}, cell); ok && t < best {
						best = t
						hit = SegmentHit{Kind: HitTile, TileX: x, TileY: y, Normal: n}
					}
				}
			}
		}
	}
	for i, s := range solids {
		if mask&s.Layer == 0 {
			continue
		}
		t, n, ok := segmentBox(origin, delta, Collider{}, s.Bounds)
		if !ok || t > best {
			continue
		}
		if t == best && (hit.Kind != HitSolid || mask&s.Layer&MapLayer == 0 || solids[hit.SolidIndex].Layer&MapLayer != 0) {
			continue
		}
		best = t
		hit = SegmentHit{Kind: HitSolid, SolidIndex: i, Normal: n}
	}
	if hit.Kind == 0 {
		return hit, false
	}
	for axis := range 2 {
		hit.Point[axis] = float32(float64(start[axis]) + best*delta[axis])
	}
	hit.Distance = float32(best * math.Hypot(delta[0], delta[1]))
	return hit, true
}

// Intersect the segment's [0,1] interval with each axis's slab.
// A moving rectangle tests its top left against an expanded obstacle.
// Only points count grazing contacts. Bodies may slide along a face.
func segmentBox(start, delta [2]float64, body, c Collider) (float64, Vec2, bool) {
	if c.width <= 0 || c.height <= 0 {
		return 0, Vec2{}, false
	}
	lo := [2]float64{float64(c.X), float64(c.Y)}
	hi := [2]float64{lo[0] + float64(c.width), lo[1] + float64(c.height)}
	point := body.width == 0
	lo[0] -= float64(body.width)
	lo[1] -= float64(body.height)
	enter, exit := 0.0, 1.0
	var normal Vec2
	for axis, d := range delta {
		p := start[axis]
		if d == 0 {
			if p < lo[axis] || p > hi[axis] || (!point && (p == lo[axis] || p == hi[axis])) {
				return 0, Vec2{}, false
			}
			continue
		}
		near, far := (lo[axis]-p)/d, (hi[axis]-p)/d
		sign := float32(-1)
		if d < 0 {
			near, far, sign = far, near, 1
		}
		if near > enter {
			enter = near
			normal = Vec2{}
			normal[axis] = sign
		}
		exit = min(exit, far)
		if enter > exit || (!point && enter == exit) {
			return 0, Vec2{}, false
		}
	}
	return enter, normal, true
}
