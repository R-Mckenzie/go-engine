package engine

import (
	"fmt"
	"time"

	"github.com/go-gl/mathgl/mgl32"
)

// DebugOverlay batches outlines in screen pixels. Reuse one per scene.
// Entities may implement DrawDebug(*DebugOverlay) to submit their shapes.
type DebugOverlay struct {
	camera                         Camera2D
	walls, bodies, triggers, panel renderItem
	panelWidth                     float32
}

func (d *DebugOverlay) Collider(c Collider) { d.outline(&d.bodies, c) }
func (d *DebugOverlay) Trigger(t Trigger)   { d.outline(&d.triggers, t.Bounds) }

func (d *DebugOverlay) outline(batch *renderItem, c Collider) {
	p := d.camera.WorldToScreen(mgl32.Vec2{float32(c.X), float32(c.Y)})
	x, y := p.X(), p.Y()
	w, h := float32(c.width)*d.camera.Zoom(), float32(c.height)*d.camera.Zoom()
	if w <= 0 || h <= 0 || x >= ScreenW || y >= ScreenH || x+w <= 0 || y+h <= 0 {
		return
	}
	line := min(float32(2), w/2, h/2)
	appendRect(batch, x, y, w, line)
	appendRect(batch, x, y+h-line, w, line)
	if h <= 2*line {
		return
	}
	appendRect(batch, x, y+line, line, h-2*line)
	appendRect(batch, x+w-line, y+line, line, h-2*line)
}

func appendRect(batch *renderItem, x, y, w, h float32) {
	base := uint32(len(batch.vertices) / 5)
	batch.vertices = append(batch.vertices,
		x, y, 0, 0, 0, x+w, y, 0, 0, 0, x+w, y+h, 0, 0, 0, x, y+h, 0, 0, 0)
	batch.elements = append(batch.elements, base, base+1, base+3, base+1, base+2, base+3)
}

func (d *DebugOverlay) collect(camera Camera2D, world *World, tiles *Tilemap) {
	d.camera = camera
	for _, batch := range []*renderItem{&d.walls, &d.bodies, &d.triggers} {
		batch.reusable = true
		batch.vertices = batch.vertices[:0]
		batch.elements = batch.elements[:0]
		batch.transform = NewTransform(0, 0, 8)
	}
	d.walls.colour = mgl32.Vec4{1, 0.4, 0.25, 0.85}
	d.bodies.colour = mgl32.Vec4{0.2, 0.9, 1, 1}
	d.triggers.colour = mgl32.Vec4{1, 0.85, 0.15, 1}
	if tiles != nil && tiles.tileSize > 0 && tiles.width > 0 {
		size := tiles.tileSize
		bounds := cameraBounds(camera)
		firstX, firstY := max(0, int(bounds.left)/size), max(0, int(bounds.top)/size)
		lastX, lastY := min(tiles.width, int(bounds.right)/size+1), min(tiles.height, int(bounds.bottom)/size+1)
		for y := firstY; y < lastY; y++ {
			for x := firstX; x < lastX; x++ {
				i := y*tiles.width + x
				if i < len(tiles.collision) && tiles.collision[i] != -1 {
					d.outline(&d.walls, Collider{X: x * size, Y: y * size, width: size, height: size})
				}
			}
		}
	}
	world.visit(func(e Entity) {
		if drawable, ok := e.(interface{ DrawDebug(*DebugOverlay) }); ok {
			drawable.DrawDebug(d)
		}
	})
}

// Draw submits the overlay for a non-nil world between UI.Begin and UI.End. Pass nil for no tilemap.
func (d *DebugOverlay) Draw(camera Camera2D, world *World, tiles *Tilemap, frameTime time.Duration) {
	d.collect(camera, world, tiles)
	Renderer.PushUI(d.walls)
	Renderer.PushUI(d.bodies)
	Renderer.PushUI(d.triggers)
	stats := fmt.Sprintf("%d entities   %.2f ms   %.1fx", world.Len(), frameTime.Seconds()*1000, camera.Zoom())
	width := max(float32(330), UI.Measure(stats, 20).X()+16)
	if len(d.panel.elements) == 0 || width != d.panelWidth {
		d.panelWidth = width
		d.panel = renderItem{reusable: true, transform: NewTransform(0, 0, 8), colour: mgl32.Vec4{0.02, 0.04, 0.08, 0.9}}
		appendRect(&d.panel, 8, 8, width, 32)
	}
	Renderer.PushUI(d.panel)
	UI.Label(stats, 16, 14, 20, mgl32.Vec4{1, 1, 1, 1})
}
