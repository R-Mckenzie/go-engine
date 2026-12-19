package engine

import (
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/go-gl/gl/v4.1-core/gl"
	"github.com/go-gl/mathgl/mgl32"
)

type debugEntity struct{ World }

func (*debugEntity) DrawDebug(d *DebugOverlay) {
	d.Collider(NewCollider(10, 10, 55, 55))
	d.Trigger(Trigger{Bounds: NewCollider(10, 10, 85, 55)})
}

func TestDebugGeometry(t *testing.T) {
	oldW, oldH := ScreenW, ScreenH
	defer func() { ScreenW, ScreenH = oldW, oldH }()
	ScreenW, ScreenH = 200, 200
	camera := NewCamera2D(10, 20)
	camera.SetZoom(2)
	var world World
	h := world.Spawn(&debugEntity{})
	tiles := Tilemap{width: 3, height: 1, tileSize: 60, collision: []int{0, -1, 1}}
	var overlay DebugOverlay
	overlay.collect(camera, &world, &tiles)
	if len(overlay.walls.elements) != 24 || len(overlay.triggers.elements) != 24 || len(overlay.bodies.elements) != 24 {
		t.Fatal("expected one visible outline per batch")
	}
	if v := overlay.bodies.vertices; v[0] != 80 || v[1] != 60 || v[5] != 100 || v[11] != 62 {
		t.Fatal("body outline misaligned or zoom scaled the line width")
	}
	h.Remove()
	overlay.collect(camera, &world, nil)
	if len(overlay.bodies.elements)+len(overlay.triggers.elements)+len(overlay.walls.elements) != 0 {
		t.Fatal("stale overlay geometry")
	}
}

func TestDebugGPU(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL")
	}
	game := CreateGameFS(400, 200, os.DirFS(".."))
	defer runtime.UnlockOSThread()
	defer game.window.Terminate()
	defer releaseGPU()
	defer game.Assets.Unload()
	var world World
	h := world.Spawn(&debugEntity{})
	camera := NewCamera2D(10, 20)
	camera.SetZoom(2)
	var overlay DebugOverlay
	draw := func() {
		Renderer.BeginScene(camera, mgl32.Vec3{}, 1)
		UI.Begin()
		overlay.Draw(camera, &world, nil, 16*time.Millisecond)
		UI.End()
		Renderer.render(game.window.display())
	}
	sample := func(x, y float32) [4]byte {
		var pixel [4]byte
		display := game.window.display()
		dispW, dispH := float32(display.fbWidth), float32(display.fbHeight)
		gl.ReadPixels(int32(x*dispW/ScreenW), int32((ScreenH-y)*dispH/ScreenH), 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&pixel[0]))
		return pixel
	}
	draw()
	if p := sample(81, 70); p[2] < 220 || p[0] > 80 {
		t.Fatalf("expected cyan body, got %v", p)
	}
	if p := sample(141, 70); p[0] < 220 || p[2] > 80 {
		t.Fatalf("expected yellow trigger, got %v", p)
	}
	h.Remove()
	draw()
	if p := sample(81, 70); p[2] != 0 {
		t.Fatalf("removed body still visible: %v", p)
	}
	if err := gl.GetError(); err != gl.NO_ERROR {
		t.Fatalf("OpenGL error %#x", err)
	}
}
