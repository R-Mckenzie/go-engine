package engine

import (
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/go-gl/mathgl/mgl32"
)

type input struct {
	presses                    [3]mgl32.Vec2
	actions                    map[string]*actionBinding
	window                     *window
	keysDown, keysOnce, keysUp [KeyLast + 1]bool
	// Immediate-mode UI consumes clicks and text once per draw, independently of simulation ticks.
	clicked   bool
	textInput []rune
	focused   *string
	fields    []textField
}

func initInput() *input { return &input{} }

func (i *input) event(key int, action glfw.Action) {
	if key < 0 || key > KeyLast {
		return
	}
	if key < MouseLeft && i.focused != nil {
		if key == KeyBackspace && (action == glfw.Press || action == glfw.Repeat) {
			i.textInput = append(i.textInput, '\b')
		}
		return
	}
	switch action {
	case glfw.Press:
		i.keysDown[key], i.keysOnce[key] = true, true
		if key == MouseLeft {
			i.clicked = true
		}
	case glfw.Release:
		if i.keysDown[key] {
			i.keysDown[key], i.keysUp[key] = false, true
		}
	}
	i.updateActions(key)
}

// Hit-test the last drawn fields during polling, before the next game update.
func (i *input) focusAt(pos mgl32.Vec2) {
	i.focused = nil
	for _, field := range i.fields {
		if field.contains(pos) {
			i.focused = field.buf
		}
	}
	if i.focused != nil {
		clear(i.keysDown[:MouseLeft])
		clear(i.keysOnce[:MouseLeft])
		clear(i.keysUp[:MouseLeft])
		i.resetActions(true)
	}
	i.textInput = i.textInput[:0]
}

func (i *input) setWindow(w *window) {
	i.window = w
	w.win.SetMouseButtonCallback(func(_ *glfw.Window, b glfw.MouseButton, a glfw.Action, _ glfw.ModifierKey) {
		if b >= 0 && b <= glfw.MouseButtonMiddle {
			pos, inside := i.Pointer()
			i.mouseButton(b, a, pos, inside)
		}
	})
	w.win.SetKeyCallback(func(_ *glfw.Window, k glfw.Key, _ int, a glfw.Action, _ glfw.ModifierKey) {
		if k >= 0 && k <= glfw.KeyLast {
			i.event(int(k), a)
		}
	})
	w.win.SetCharCallback(func(_ *glfw.Window, c rune) {
		if i.focused != nil {
			i.textInput = append(i.textInput, c)
		}
	})
	w.win.SetFocusCallback(func(_ *glfw.Window, focused bool) {
		if !focused {
			i.loseFocus()
		}
	})
}

func (i *input) mouseButton(b glfw.MouseButton, a glfw.Action, pos mgl32.Vec2, inside bool) {
	if a == glfw.Press {
		if !inside {
			return
		}
		i.presses[b] = pos
		if b == glfw.MouseButtonLeft {
			i.focusAt(pos)
		}
	}
	// A drag can end in a bar. Always release a previously held button.
	i.event(MouseLeft+int(b), a)
}

func (i *input) loseFocus() {
	*i = input{window: i.window, actions: i.actions}
	i.resetActions(false)
}

func (i *input) KeyDown(k int) bool { return k >= 0 && k <= KeyLast && i.keysDown[k] }
func (i *input) KeyOnce(k int) bool { return k >= 0 && k <= KeyLast && i.keysOnce[k] }
func (i *input) KeyUp(k int) bool   { return k >= 0 && k <= KeyLast && i.keysUp[k] }

// MousePressPosition returns the logical position of a button press this tick.
func (i *input) MousePressPosition(button int) (mgl32.Vec2, bool) {
	if button < MouseLeft || button > MouseMiddle || !i.KeyOnce(button) {
		return mgl32.Vec2{}, false
	}
	return i.presses[button-MouseLeft], true
}

// MousePosition returns unclamped logical coordinates. Use Pointer to check bounds.
func (i *input) MousePosition() mgl32.Vec2 {
	pos, _ := i.Pointer()
	return pos
}

// Pointer returns logical screen coordinates and whether the cursor is inside
// the game image. Presses in the surrounding bars are ignored.
func (i *input) Pointer() (mgl32.Vec2, bool) {
	x, y := i.window.win.GetCursorPos()
	w, h := i.window.win.GetSize()
	return i.window.display().pointer(x, y, w, h)
}

func (i *input) endTick() {
	clear(i.keysOnce[:])
	clear(i.keysUp[:])
	for _, a := range i.actions {
		a.keyboard = actionEdges{}
		a.mouse = actionEdges{}
	}
}
func (i *input) beginFrame() {
	clear(i.fields)
	i.fields = i.fields[:0]
}

func (i *input) endFrame() {
	if i.focused != nil {
		found := false
		for _, field := range i.fields {
			if field.buf == i.focused {
				found = true
				break
			}
		}
		if !found {
			i.focused = nil
		}
	}
	i.textInput = i.textInput[:0]
	i.clicked = false
}

// List of all keyboard buttons.
const (
	KeyUnknown      = int(glfw.KeyUnknown)
	KeySpace        = int(glfw.KeySpace)
	KeyApostrophe   = int(glfw.KeyApostrophe)
	KeyComma        = int(glfw.KeyComma)
	KeyMinus        = int(glfw.KeyMinus)
	KeyPeriod       = int(glfw.KeyPeriod)
	KeySlash        = int(glfw.KeySlash)
	Key0            = int(glfw.Key0)
	Key1            = int(glfw.Key1)
	Key2            = int(glfw.Key2)
	Key3            = int(glfw.Key3)
	Key4            = int(glfw.Key4)
	Key5            = int(glfw.Key5)
	Key6            = int(glfw.Key6)
	Key7            = int(glfw.Key7)
	Key8            = int(glfw.Key8)
	Key9            = int(glfw.Key9)
	KeySemicolon    = int(glfw.KeySemicolon)
	KeyEqual        = int(glfw.KeyEqual)
	KeyA            = int(glfw.KeyA)
	KeyB            = int(glfw.KeyB)
	KeyC            = int(glfw.KeyC)
	KeyD            = int(glfw.KeyD)
	KeyE            = int(glfw.KeyE)
	KeyF            = int(glfw.KeyF)
	KeyG            = int(glfw.KeyG)
	KeyH            = int(glfw.KeyH)
	KeyI            = int(glfw.KeyI)
	KeyJ            = int(glfw.KeyJ)
	KeyK            = int(glfw.KeyK)
	KeyL            = int(glfw.KeyL)
	KeyM            = int(glfw.KeyM)
	KeyN            = int(glfw.KeyN)
	KeyO            = int(glfw.KeyO)
	KeyP            = int(glfw.KeyP)
	KeyQ            = int(glfw.KeyQ)
	KeyR            = int(glfw.KeyR)
	KeyS            = int(glfw.KeyS)
	KeyT            = int(glfw.KeyT)
	KeyU            = int(glfw.KeyU)
	KeyV            = int(glfw.KeyV)
	KeyW            = int(glfw.KeyW)
	KeyX            = int(glfw.KeyX)
	KeyY            = int(glfw.KeyY)
	KeyZ            = int(glfw.KeyZ)
	KeyLeftBracket  = int(glfw.KeyLeftBracket)
	KeyBackslash    = int(glfw.KeyBackslash)
	KeyRightBracket = int(glfw.KeyRightBracket)
	KeyGraveAccent  = int(glfw.KeyGraveAccent)
	KeyWorld1       = int(glfw.KeyWorld1)
	KeyWorld2       = int(glfw.KeyWorld2)
	KeyEscape       = int(glfw.KeyEscape)
	KeyEnter        = int(glfw.KeyEnter)
	KeyTab          = int(glfw.KeyTab)
	KeyBackspace    = int(glfw.KeyBackspace)
	KeyInsert       = int(glfw.KeyInsert)
	KeyDelete       = int(glfw.KeyDelete)
	KeyRight        = int(glfw.KeyRight)
	KeyLeft         = int(glfw.KeyLeft)
	KeyDown         = int(glfw.KeyDown)
	KeyUp           = int(glfw.KeyUp)
	KeyPageUp       = int(glfw.KeyPageUp)
	KeyPageDown     = int(glfw.KeyPageDown)
	KeyHome         = int(glfw.KeyHome)
	KeyEnd          = int(glfw.KeyEnd)
	KeyCapsLock     = int(glfw.KeyCapsLock)
	KeyScrollLock   = int(glfw.KeyScrollLock)
	KeyNumLock      = int(glfw.KeyNumLock)
	KeyPrintScreen  = int(glfw.KeyPrintScreen)
	KeyPause        = int(glfw.KeyPause)
	KeyF1           = int(glfw.KeyF1)
	KeyF2           = int(glfw.KeyF2)
	KeyF3           = int(glfw.KeyF3)
	KeyF4           = int(glfw.KeyF4)
	KeyF5           = int(glfw.KeyF5)
	KeyF6           = int(glfw.KeyF6)
	KeyF7           = int(glfw.KeyF7)
	KeyF8           = int(glfw.KeyF8)
	KeyF9           = int(glfw.KeyF9)
	KeyF10          = int(glfw.KeyF10)
	KeyF11          = int(glfw.KeyF11)
	KeyF12          = int(glfw.KeyF12)
	KeyF13          = int(glfw.KeyF13)
	KeyF14          = int(glfw.KeyF14)
	KeyF15          = int(glfw.KeyF15)
	KeyF16          = int(glfw.KeyF16)
	KeyF17          = int(glfw.KeyF17)
	KeyF18          = int(glfw.KeyF18)
	KeyF19          = int(glfw.KeyF19)
	KeyF20          = int(glfw.KeyF20)
	KeyF21          = int(glfw.KeyF21)
	KeyF22          = int(glfw.KeyF22)
	KeyF23          = int(glfw.KeyF23)
	KeyF24          = int(glfw.KeyF24)
	KeyF25          = int(glfw.KeyF25)
	KeyKP0          = int(glfw.KeyKP0)
	KeyKP1          = int(glfw.KeyKP1)
	KeyKP2          = int(glfw.KeyKP2)
	KeyKP3          = int(glfw.KeyKP3)
	KeyKP4          = int(glfw.KeyKP4)
	KeyKP5          = int(glfw.KeyKP5)
	KeyKP6          = int(glfw.KeyKP6)
	KeyKP7          = int(glfw.KeyKP7)
	KeyKP8          = int(glfw.KeyKP8)
	KeyKP9          = int(glfw.KeyKP9)
	KeyKPDecimal    = int(glfw.KeyKPDecimal)
	KeyKPDivide     = int(glfw.KeyKPDivide)
	KeyKPMultiply   = int(glfw.KeyKPMultiply)
	KeyKPSubtract   = int(glfw.KeyKPSubtract)
	KeyKPAdd        = int(glfw.KeyKPAdd)
	KeyKPEnter      = int(glfw.KeyKPEnter)
	KeyKPEqual      = int(glfw.KeyKPEqual)
	KeyLeftShift    = int(glfw.KeyLeftShift)
	KeyLeftControl  = int(glfw.KeyLeftControl)
	KeyLeftAlt      = int(glfw.KeyLeftAlt)
	KeyLeftSuper    = int(glfw.KeyLeftSuper)
	KeyRightShift   = int(glfw.KeyRightShift)
	KeyRightControl = int(glfw.KeyRightControl)
	KeyRightAlt     = int(glfw.KeyRightAlt)
	KeyRightSuper   = int(glfw.KeyRightSuper)
	KeyMenu         = int(glfw.KeyMenu)
	KeyLast         = PadA + int(glfw.ButtonLast)

	MouseLeft   = int(glfw.KeyLast) + 1
	MouseRight  = MouseLeft + 1
	MouseMiddle = MouseLeft + 2
)

var mouseNames = map[int]string{
	MouseLeft:   "LMB",
	MouseRight:  "RMB",
	MouseMiddle: "MMB",
}

var buttonNames = map[int]string{
	KeyUnknown:      "Unknown",
	KeySpace:        "Space",
	KeyApostrophe:   "Apostrophe",
	KeyComma:        "Comma",
	KeyMinus:        "Minus",
	KeyPeriod:       "Period",
	KeySlash:        "Slash",
	Key0:            "0",
	Key1:            "1",
	Key2:            "2",
	Key3:            "3",
	Key4:            "4",
	Key5:            "5",
	Key6:            "6",
	Key7:            "7",
	Key8:            "8",
	Key9:            "9",
	KeySemicolon:    "Semicolon",
	KeyEqual:        "Equal",
	KeyA:            "A",
	KeyB:            "B",
	KeyC:            "C",
	KeyD:            "D",
	KeyE:            "E",
	KeyF:            "F",
	KeyG:            "G",
	KeyH:            "H",
	KeyI:            "I",
	KeyJ:            "J",
	KeyK:            "K",
	KeyL:            "L",
	KeyM:            "M",
	KeyN:            "N",
	KeyO:            "O",
	KeyP:            "P",
	KeyQ:            "Q",
	KeyR:            "R",
	KeyS:            "S",
	KeyT:            "T",
	KeyU:            "U",
	KeyV:            "V",
	KeyW:            "W",
	KeyX:            "X",
	KeyY:            "Y",
	KeyZ:            "Z",
	KeyLeftBracket:  "LeftBracket",
	KeyBackslash:    "Backslash",
	KeyRightBracket: "RightBracket",
	KeyGraveAccent:  "GraveAccent",
	KeyWorld1:       "World1",
	KeyWorld2:       "World2",
	KeyEscape:       "Escape",
	KeyEnter:        "Enter",
	KeyTab:          "Tab",
	KeyBackspace:    "Backspace",
	KeyInsert:       "Insert",
	KeyDelete:       "Delete",
	KeyRight:        "Right",
	KeyLeft:         "Left",
	KeyDown:         "Down",
	KeyUp:           "Up",
	KeyPageUp:       "PageUp",
	KeyPageDown:     "PageDown",
	KeyHome:         "Home",
	KeyEnd:          "End",
	KeyCapsLock:     "CapsLock",
	KeyScrollLock:   "ScrollLock",
	KeyNumLock:      "NumLock",
	KeyPrintScreen:  "PrintScreen",
	KeyPause:        "Pause",
	KeyF1:           "F1",
	KeyF2:           "F2",
	KeyF3:           "F3",
	KeyF4:           "F4",
	KeyF5:           "F5",
	KeyF6:           "F6",
	KeyF7:           "F7",
	KeyF8:           "F8",
	KeyF9:           "F9",
	KeyF10:          "F10",
	KeyF11:          "F11",
	KeyF12:          "F12",
	KeyF13:          "F13",
	KeyF14:          "F14",
	KeyF15:          "F15",
	KeyF16:          "F16",
	KeyF17:          "F17",
	KeyF18:          "F18",
	KeyF19:          "F19",
	KeyF20:          "F20",
	KeyF21:          "F21",
	KeyF22:          "F22",
	KeyF23:          "F23",
	KeyF24:          "F24",
	KeyF25:          "F25",
	KeyKP0:          "KP0",
	KeyKP1:          "KP1",
	KeyKP2:          "KP2",
	KeyKP3:          "KP3",
	KeyKP4:          "KP4",
	KeyKP5:          "KP5",
	KeyKP6:          "KP6",
	KeyKP7:          "KP7",
	KeyKP8:          "KP8",
	KeyKP9:          "KP9",
	KeyKPDecimal:    "KPDecimal",
	KeyKPDivide:     "KPDivide",
	KeyKPMultiply:   "KPMultiply",
	KeyKPSubtract:   "KPSubtract",
	KeyKPAdd:        "KPAdd",
	KeyKPEnter:      "KPEnter",
	KeyKPEqual:      "KPEqual",
	KeyLeftShift:    "LeftShift",
	KeyLeftControl:  "LeftControl",
	KeyLeftAlt:      "LeftAlt",
	KeyLeftSuper:    "LeftSuper",
	KeyRightShift:   "RightShift",
	KeyRightControl: "RightControl",
	KeyRightAlt:     "RightAlt",
	KeyRightSuper:   "RightSuper",
	KeyMenu:         "Menu",
}
