package engine

import (
	"testing"

	"github.com/go-gl/glfw/v3.3/glfw"
)

func TestActionTransitions(t *testing.T) {
	i := initInput()
	i.Bind("attack", KeyV, MouseRight)
	i.event(KeyV, glfw.Press)
	if !i.ActionOnce("attack") || !i.ActionDown("attack") {
		t.Fatal("missing initial press")
	}
	i.endTick()
	i.event(KeyV, glfw.Repeat)
	i.event(MouseRight, glfw.Press)
	i.event(KeyV, glfw.Release)
	if i.ActionOnce("attack") || i.ActionUp("attack") || !i.ActionDown("attack") {
		t.Fatal("overlapping bindings retriggered action")
	}
	i.event(MouseRight, glfw.Release)
	if !i.ActionUp("attack") || i.ActionDown("attack") {
		t.Fatal("missing final release")
	}
	i.endTick()
	i.event(MouseRight, glfw.Press)
	i.event(MouseRight, glfw.Release)
	if !i.ActionOnce("attack") || !i.ActionUp("attack") || i.ActionDown("attack") {
		t.Fatal("lost quick tap")
	}
	i.endTick()
	if i.ActionOnce("attack") || i.ActionUp("attack") {
		t.Fatal("tap repeated")
	}
}

func TestActionRebinding(t *testing.T) {
	i := initInput()
	keys := []int{KeyE, KeyUnknown, KeyLast + 1}
	i.Bind("use", keys...)
	keys[0] = KeyP
	i.event(KeyE, glfw.Press)
	if !i.ActionOnce("use") {
		t.Fatal("binding retained caller's slice")
	}
	i.Bind("use", KeyP)
	if i.ActionOnce("use") || i.ActionDown("use") || i.ActionUp("use") {
		t.Fatal("old binding leaked")
	}
	i.Bind("use", KeyE)
	if !i.ActionDown("use") || i.ActionOnce("use") {
		t.Fatal("rebinding a held key generated an edge or lost state")
	}
	i.Bind("use")
	i.event(KeyE, glfw.Release)
	if i.ActionOnce("use") || i.ActionDown("use") || i.ActionUp("use") {
		t.Fatal("unbound action active")
	}
}

func TestActionFocus(t *testing.T) {
	i := initInput()
	i.Bind("use", KeyE, MouseRight)
	i.fields = []textField{{w: 10, h: 10, buf: new(string)}}
	i.event(KeyE, glfw.Press)
	i.focusAt([2]float32{})
	i.event(KeyE, glfw.Press)
	if i.ActionDown("use") || i.ActionOnce("use") || i.ActionUp("use") {
		t.Fatal("text field did not suppress keyboard")
	}
	i.event(MouseRight, glfw.Press)
	if !i.ActionOnce("use") {
		t.Fatal("text field blocked mouse")
	}
	i.loseFocus()
	if i.ActionDown("use") || i.ActionOnce("use") || i.ActionUp("use") {
		t.Fatal("window focus loss retained action state")
	}
	i.event(KeyE, glfw.Press)
	if !i.ActionOnce("use") {
		t.Fatal("window focus loss erased bindings")
	}
}
