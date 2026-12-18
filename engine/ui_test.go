package engine

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

func TestUIRectPaintOrder(t *testing.T) {
	var r renderer
	red, blue := mgl32.Vec4{1, 0, 0, 1}, mgl32.Vec4{0, 0, 1, 1}
	r.pushRect(0, 0, 3, 3, red)
	r.pushRect(3, 0, 3, 3, red)
	r.pushRect(0, 0, 6, 1, blue)
	r.PushUI(renderItem{colour: blue})
	r.pushRect(0, 1, 6, 1, blue)
	if len(r.uiBuffer) != 4 {
		t.Fatalf("got %d batches, want 4", len(r.uiBuffer))
	}
	for i, want := range []int{12, 6, 0, 6} {
		if got := len(r.uiBuffer[i].elements); got != want {
			t.Errorf("batch %d has %d indices, want %d", i, got, want)
		}
	}
	r.beginUI()
	r.pushRect(0, 0, 1, 1, blue)
	if len(r.uiBuffer) != 1 || len(r.uiBuffer[0].elements) != 6 {
		t.Fatal("rectangle geometry carried over between frames")
	}
}
