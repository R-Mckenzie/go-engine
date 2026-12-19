package engine

import "github.com/go-gl/glfw/v3.3/glfw"

// Standard GLFW gamepad buttons for Input.Bind. Directions include the left stick.
const (
	PadA           = MouseMiddle + 1 + int(glfw.ButtonA)
	PadB           = PadA + int(glfw.ButtonB)
	PadX           = PadA + int(glfw.ButtonX)
	PadY           = PadA + int(glfw.ButtonY)
	PadBack        = PadA + int(glfw.ButtonBack)
	PadGuide       = PadA + int(glfw.ButtonGuide)
	PadLeftThumb   = PadA + int(glfw.ButtonLeftThumb)
	PadRightThumb  = PadA + int(glfw.ButtonRightThumb)
	PadStart       = PadA + int(glfw.ButtonStart)
	PadLeftBumper  = PadA + int(glfw.ButtonLeftBumper)
	PadRightBumper = PadA + int(glfw.ButtonRightBumper)
	PadUp          = PadA + int(glfw.ButtonDpadUp)
	PadDown        = PadA + int(glfw.ButtonDpadDown)
	PadLeft        = PadA + int(glfw.ButtonDpadLeft)
	PadRight       = PadA + int(glfw.ButtonDpadRight)
)

func (i *InputState) pollGamepad() {
	if i.window.win.GetAttrib(glfw.Focused) == glfw.False {
		return
	}
	for j := glfw.Joystick1; j <= glfw.JoystickLast; j++ {
		if state := j.GetGamepadState(); state != nil {
			i.updateGamepad(state)
			return
		}
	}
	i.updateGamepad(nil)
}

func (i *InputState) updateGamepad(state *glfw.GamepadState) {
	var buttons [glfw.ButtonLast + 1]glfw.Action
	if state == nil {
		i.stickActive = false
	} else {
		buttons = state.Buttons
		x, y := state.Axes[glfw.AxisLeftX], state.Axes[glfw.AxisLeftY]
		// Use a radial deadzone and separate engage/release thresholds.
		threshold := float32(.5)
		if i.stickActive {
			threshold = .4
		}
		i.stickActive = x*x+y*y > threshold*threshold
		if !i.stickActive {
			x, y = 0, 0
		}
		// Eight equal directional sectors, split at tan(22.5 degrees).
		threshold = max(abs32(x), abs32(y)) * .4142
		if x < -threshold {
			buttons[glfw.ButtonDpadLeft] = glfw.Press
		}
		if x > threshold {
			buttons[glfw.ButtonDpadRight] = glfw.Press
		}
		if y < -threshold {
			buttons[glfw.ButtonDpadUp] = glfw.Press
		}
		if y > threshold {
			buttons[glfw.ButtonDpadDown] = glfw.Press
		}
	}
	for b, action := range buttons {
		if i.KeyDown(PadA+b) != (action == glfw.Press) {
			i.event(PadA+b, action)
		}
	}
}
