package engine

import (
	"testing"
	"time"

	"github.com/go-gl/glfw/v3.3/glfw"
)

func TestSteps(t *testing.T) {
	var acc time.Duration
	if steps(&acc, targetDelta-1) != 0 || steps(&acc, 1) != 1 || acc != 0 {
		t.Fatal("lost fractional step")
	}
	if steps(&acc, time.Second) != 15 || acc >= targetDelta {
		t.Fatal("catch-up should be bounded")
	}
}

func TestInputEdges(t *testing.T) {
	i := initInput()
	i.event(KeyUnknown, glfw.Press)
	i.event(KeyLast+1, glfw.Press)
	i.event(KeyMenu, glfw.Press)
	i.event(MouseLeft, glfw.Press)
	i.event(MouseLeft, glfw.Release)
	if !i.KeyOnce(MouseLeft) || !i.KeyUp(MouseLeft) || i.KeyDown(MouseLeft) || !i.KeyDown(KeyMenu) {
		t.Fatal("lost fast tap or menu key")
	}
	i.endTick()
	if i.KeyOnce(MouseLeft) || i.KeyUp(MouseLeft) || i.KeyOnce(KeyMenu) || !i.KeyDown(KeyMenu) || !i.clicked {
		t.Fatal("tick and UI edges should be independent")
	}
	i.endFrame()
	if i.clicked {
		t.Fatal("repeated UI click")
	}
}

func TestMapBounds(t *testing.T) {
	m := Tilemap{width: 3, height: 3, tileSize: 10, collision: []int{-1, -1, -1, -1, 0, -1, -1, -1, -1}}
	for _, c := range []struct {
		x, y int
		want bool
	}{
		{-1, 0, true}, {0, -1, true}, {30, 0, true}, {0, 30, true}, {29, 29, false}, {9, 10, false}, {10, 10, true},
	} {
		if CollidesMapPoint(m, c.x, c.y) != c.want {
			t.Errorf("wrong collision at %d,%d", c.x, c.y)
		}
	}
	if !CollidesMapCollider(m, NewCollider(30, 30, 15, 15)) {
		t.Error("missed enclosed obstacle")
	}
	if CollidesMapCollider(m, NewCollider(10, 10, 25, 25)) {
		t.Error("edges touching")
	}
	m.collision = nil
	if CollidesMapPoint(m, 10, 10) {
		t.Error("missing collision layer should be empty")
	}
}

func TestAnimation(t *testing.T) {
	a := NewAnimation(Image{width: 32, height: 8}, 10, 4, 1, 8, 8, false)
	animator := NewAnimator()
	animator.Add(a, "walk")
	animator.Trigger("walk")
	animator.Update(250 * time.Millisecond)
	if a.currIndex != 2 || !a.Changed {
		t.Fatal("did not advance two frames")
	}
	animator.Frame()
	animator.Trigger("walk")
	animator.Update(50 * time.Millisecond)
	if a.currIndex != 3 || !a.Changed {
		t.Fatal("lost partial frame")
	}
	a.Stop()
	animator.Update(100 * time.Millisecond)
	if a.currIndex != 3 {
		t.Fatal("advanced while stopped")
	}
}

func TestTileAnimation(t *testing.T) {
	a := &tileAnimation{frames: []int{0, 1}, durations: []time.Duration{10 * time.Millisecond, 30 * time.Millisecond}}
	m := Tilemap{animatedTiles: map[int]*tileAnimation{1: a}, width: 2, height: 1, tileSize: 8, animatedLayers: [][]int{{1, -1}}, textures: make([]Texture, 2)}
	m.Update(35 * time.Millisecond)
	if a.index != 1 || !m.changed {
		t.Fatal("incorrect frame duration")
	}
	m.Update(5 * time.Millisecond)
	if a.index != 0 {
		t.Fatal("failed to wrap")
	}
	v, i := m.vertices(true)
	if len(v) != 20 || len(i) != 6 {
		t.Fatal("sparse layer should contain a single quad")
	}
}

func TestTextFieldCapturesKeyboard(t *testing.T) {
	i := initInput()
	var buf string
	i.fields = []textField{{x: 10, y: 10, w: 100, h: 20, buf: &buf}}
	i.event(KeyW, glfw.Press)
	i.focusAt([2]float32{10, 10})
	if i.KeyDown(KeyW) || i.KeyOnce(KeyW) {
		t.Fatal("movement carried into field")
	}
	for _, key := range []int{KeyW, KeyA, KeyS, KeyD, KeyC, KeyEscape, KeyBackspace, KeyMenu} {
		i.event(key, glfw.Press)
		if i.KeyDown(key) || i.KeyOnce(key) {
			t.Errorf("game saw press %d", key)
		}
		i.event(key, glfw.Release)
		if i.KeyUp(key) {
			t.Errorf("game saw release %d", key)
		}
	}
	if string(i.textInput) != "\b" {
		t.Fatal("backspace did not reach field")
	}
	i.event(MouseLeft, glfw.Press)
	if !i.KeyOnce(MouseLeft) {
		t.Fatal("mouse blocked")
	}
	i.event(KeyD, glfw.Press)
	i.focusAt([2]float32{0, 0})
	i.event(KeyD, glfw.Release)
	if i.KeyDown(KeyD) || i.KeyOnce(KeyD) || i.KeyUp(KeyD) {
		t.Fatal("held key leaked on blur")
	}
	i.event(KeyD, glfw.Press)
	if !i.KeyDown(KeyD) || !i.KeyOnce(KeyD) {
		t.Fatal("keyboard still blocked after blur")
	}
	i.focusAt([2]float32{10, 10})
	i.beginFrame()
	i.endFrame()
	i.event(KeyEscape, glfw.Press)
	if !i.KeyOnce(KeyEscape) {
		t.Fatal("missing field retained focus")
	}
}

func TestWaveMotion(t *testing.T) {
	const step = 150 * time.Millisecond
	m := Tilemap{width: 2, height: 1, tileSize: 64, animatedLayers: [][]int{{0, 0}}, textures: make([]Texture, 1), animatedTiles: map[int]*tileAnimation{0: waveAnimation(0, step, 2)}}
	start, _ := m.vertices(true)
	if start[20]-start[0] == 64 {
		t.Fatal("adjacent waves have identical phase")
	}
	m.Update(step)
	next, _ := m.vertices(true)
	if next[0]-start[0] != 2 || !m.changed {
		t.Fatal("expected one scaled pixel of motion")
	}
	m.Update(time.Duration(len(waveOffsets)-1) * step)
	end, _ := m.vertices(true)
	for i := range start {
		if end[i] != start[i] {
			t.Fatal("wave did not loop")
		}
	}
}
