package engine

import (
	"fmt"
	"time"

	"github.com/go-gl/mathgl/mgl32"
)

// DebugOverlay batches outlines in screen pixels. Reuse one per scene.
// Entities may implement DrawDebug(*DebugOverlay) to submit their shapes.
type DebugOverlay struct {
	camera                  Camera2D
	walls, bodies, triggers renderItem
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
		batch.vertices = batch.vertices[:0]
		batch.elements = batch.elements[:0]
		batch.transform = NewTransform(0, 0, 8)
	}
	d.walls.colour = mgl32.Vec4{1, 0.4, 0.25, 0.85}
	d.bodies.colour = mgl32.Vec4{0.2, 0.9, 1, 1}
	d.triggers.colour = mgl32.Vec4{1, 0.85, 0.15, 1}
	if tiles != nil {
		size := tiles.tileSize
		for i, tile := range tiles.collision {
			if tile != -1 {
				d.outline(&d.walls, Collider{X: i % tiles.width * size, Y: i / tiles.width * size, width: size, height: size})
			}
		}
	}
	world.visit(func(e Entity) {
		if drawable, ok := e.(interface{ DrawDebug(*DebugOverlay) }); ok {
			drawable.DrawDebug(d)
		}
	})
}

// Draw submits the overlay between UI.Begin and UI.End. Pass nil for no tilemap.
func (d *DebugOverlay) Draw(camera Camera2D, world *World, tiles *Tilemap, frameTime time.Duration) {
	d.collect(camera, world, tiles)
	Renderer.PushUI(d.walls)
	Renderer.PushUI(d.bodies)
	Renderer.PushUI(d.triggers)
	stats := fmt.Sprintf("%d entities   %.2f ms   %.1fx", world.Len(), frameTime.Seconds()*1000, camera.Zoom())
	panel := renderItem{transform: NewTransform(0, 0, 8), colour: mgl32.Vec4{0.02, 0.04, 0.08, 0.9}}
	appendRect(&panel, 8, 8, 330, 32)
	Renderer.PushUI(panel)
	UI.Label(stats, 16, 14, 20, mgl32.Vec4{1, 1, 1, 1})
}
