package engine

type Collider struct {
	width  int
	height int
	X      int
	Y      int
}

func NewCollider(width, height, x, y int) Collider {
	return Collider{
		width:  width,
		height: height,
		X:      x - width/2,
		Y:      y - height/2,
	}
}

// Width returns the collider width in world pixels.
func (c Collider) Width() int { return c.width }

// Height returns the collider height in world pixels.
func (c Collider) Height() int { return c.height }

// Size returns the collider width and height in world pixels.
func (c Collider) Size() (int, int) { return c.width, c.height }

// Center returns the pixel coordinates used by NewCollider and SetPos.
func (c Collider) Center() (int, int) { return c.X + c.width/2, c.Y + c.height/2 }

func (c Collider) SetPos(x, y int) Collider {
	return Collider{
		c.width,
		c.height,
		x - c.width/2,
		y - c.height/2,
	}
}

// Contains tests a world point, excluding the right and bottom edges.
func (c Collider) Contains(x, y float32) bool {
	return x >= float32(c.X) && x < float32(c.X+c.width) && y >= float32(c.Y) && y < float32(c.Y+c.height)
}

// Returns true if a and b intersect
func Collides(a, b Collider) bool {
	return a.width > 0 && a.height > 0 && b.width > 0 && b.height > 0 &&
		a.X < b.X+b.width && a.X+a.width > b.X && a.Y < b.Y+b.height && a.Y+a.height > b.Y
}

func CollidesMapPoint(t Tilemap, x, y int) bool {
	return CollidesMapCollider(t, Collider{width: 1, height: 1, X: x, Y: y})
}

// Map edges are solid. A rectangle occupies [X,X+width) and [Y,Y+height).
func CollidesMapCollider(t Tilemap, c Collider) bool {
	w, h := t.PixelSize()
	if c.width <= 0 || c.height <= 0 {
		return false
	}
	if c.X < 0 || c.Y < 0 || c.X > w-c.width || c.Y > h-c.height {
		return true
	}
	if len(t.collision) == 0 {
		return false
	}
	for y := c.Y / t.tileSize; y <= (c.Y+c.height-1)/t.tileSize; y++ {
		for x := c.X / t.tileSize; x <= (c.X+c.width-1)/t.tileSize; x++ {
			if t.blockedCell(x, y) {
				return true
			}
		}
	}
	return false
}

// blockedCell expects an in-bounds cell and a non-empty collision layer.
func (t *Tilemap) blockedCell(x, y int) bool {
	i := y*t.width + x
	return i >= len(t.collision) || t.collision[i] != -1
}
