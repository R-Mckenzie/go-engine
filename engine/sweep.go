package engine

import "math"

// IsClear reports whether a rectangle fits without overlapping a selected
// layer. Touching faces are clear. As with Move, omit the body itself and
// pass nil for an unbounded map.
func IsClear(area Collider, tiles *Tilemap, mask CollisionLayer, solids ...Solid) bool {
	if tiles != nil && mask&MapLayer != 0 && CollidesMapCollider(*tiles, area) {
		return false
	}
	for _, s := range solids {
		if mask&s.Layer != 0 && Collides(area, s.Bounds) {
			return false
		}
	}
	return true
}

// Sweep probes a straight displacement in whole pixels without changing
// the body or its fractional travel. It returns the last safe bounds and
// whether travel was blocked. At impact each component is truncated toward
// the start. A flush destination is clear. An overlapping start returns
// the original bounds and true. Pass only other bodies in solids.
func (b KinematicBody) Sweep(dx, dy int, tiles *Tilemap, solids ...Solid) (Collider, bool) {
	c := b.Bounds
	if c.width <= 0 || c.height <= 0 || !IsClear(c, tiles, b.Mask, solids...) {
		return c, true
	}
	start := [2]float64{float64(c.X), float64(c.Y)}
	delta := [2]float64{float64(dx), float64(dy)}
	limit := 1.0
	test := func(obstacle Collider) {
		if t, _, ok := segmentBox(start, delta, c, obstacle); ok {
			limit = min(limit, t)
		}
	}
	if tiles != nil && b.Mask&MapLayer != 0 {
		w, h := tiles.PixelSize()
		// Clip to map edges before enumerating the covered cells.
		edgeX := max(-c.X, min(dx, w-c.width-c.X))
		edgeY := max(-c.Y, min(dy, h-c.height-c.Y))
		if edgeX != dx {
			limit = min(limit, float64(edgeX)/float64(dx))
		}
		if edgeY != dy {
			limit = min(limit, float64(edgeY)/float64(dy))
		}
		if len(tiles.collision) > 0 {
			area := sweep(sweep(c, edgeX, true), edgeY, false)
			size := tiles.tileSize
			for y := area.Y / size; y <= (area.Y+area.height-1)/size; y++ {
				for x := area.X / size; x <= (area.X+area.width-1)/size; x++ {
					if tiles.blockedCell(x, y) {
						test(Collider{X: x * size, Y: y * size, width: size, height: size})
					}
				}
			}
		}
	}
	for _, s := range solids {
		if b.Mask&s.Layer != 0 {
			test(s.Bounds)
		}
	}
	if limit == 1 {
		c.X += dx
		c.Y += dy
		return c, false
	}
	// Recover an exact pixel contact rounded down by division and multiplication.
	travel := func(d float64) int { return int(math.Nextafter(d*limit, d)) }
	c.X += travel(delta[0])
	c.Y += travel(delta[1])
	return c, true
}
