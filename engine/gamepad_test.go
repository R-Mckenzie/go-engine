package engine

import (
	"github.com/go-gl/glfw/v3.3/glfw"
	"testing"
)

func TestGamepadActions(t *testing.T) {
	i := initInput()
	i.Bind("left", KeyA, PadLeft)
	i.Bind("attack", PadX)
	var state glfw.GamepadState
	state.Axes[glfw.AxisLeftX] = -.2
	i.updateGamepad(&state)
	if i.ActionDown("left") {
		t.Fatal("stick drift moved player")
	}
	state.Axes[glfw.AxisLeftX] = -1
	state.Buttons[glfw.ButtonX] = glfw.Press
	i.updateGamepad(&state)
	if !i.ActionOnce("attack") || !i.ActionOnce("left") {
		t.Fatal("missing press")
	}
	i.endTick()
	state.Buttons[glfw.ButtonDpadLeft] = glfw.Press
	state.Axes[glfw.AxisLeftX] = 0
	i.updateGamepad(&state)
	if i.ActionOnce("attack") || i.ActionUp("left") || !i.ActionDown("left") {
		t.Fatal("held actions retriggered or released")
	}
	i.event(KeyA, glfw.Press)
	i.updateGamepad(nil)
	if !i.ActionUp("attack") || i.ActionUp("left") || !i.ActionDown("left") {
		t.Fatal("disconnect should release only gamepad inputs")
	}
	i.event(KeyA, glfw.Release)
	if !i.ActionUp("left") {
		t.Fatal("keyboard release lost")
	}
}

func TestRadialStick(t *testing.T) {
	i := initInput()
	var state glfw.GamepadState
	state.Axes[glfw.AxisLeftX], state.Axes[glfw.AxisLeftY] = .49, .49
	i.updateGamepad(&state)
	if !i.KeyDown(PadRight) || !i.KeyDown(PadDown) {
		t.Fatal("missed diagonal")
	}
	state.Axes[glfw.AxisLeftX], state.Axes[glfw.AxisLeftY] = .45, 0
	i.updateGamepad(&state)
	if !i.KeyDown(PadRight) || i.KeyDown(PadDown) {
		t.Fatal("stick released early")
	}
	state.Axes[glfw.AxisLeftX] = .39
	i.updateGamepad(&state)
	if i.KeyDown(PadRight) {
		t.Fatal("stick remained active inside deadzone")
	}
}
