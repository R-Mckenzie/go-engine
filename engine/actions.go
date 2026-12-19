package engine

import "slices"

type actionEdges struct {
	pressed, released bool
}

type actionBinding struct {
	keys            []int
	down            bool
	keyboard, mouse actionEdges
}

// Bind replaces the keys and mouse buttons for an action. Pass no keys to
// unbind. Held inputs take effect immediately without generating a press.
func (i *InputState) Bind(name string, keys ...int) {
	if len(keys) == 0 {
		delete(i.actions, name)
		return
	}
	if i.actions == nil {
		i.actions = make(map[string]*actionBinding)
	}
	i.actions[name] = &actionBinding{keys: slices.Clone(keys), down: slices.ContainsFunc(keys, i.KeyDown)}
}

// ActionDown reports whether any bound input is held.
func (i *InputState) ActionDown(name string) bool {
	a := i.actions[name]
	return a != nil && a.down
}

// ActionOnce reports the first press from an inactive state this tick.
func (i *InputState) ActionOnce(name string) bool {
	a := i.actions[name]
	return a != nil && (a.keyboard.pressed || a.mouse.pressed)
}

// ActionUp reports a release of the last held binding this tick.
func (i *InputState) ActionUp(name string) bool {
	a := i.actions[name]
	return a != nil && (a.keyboard.released || a.mouse.released)
}

// Record transitions as events arrive so a tap between ticks retains both edges.
func (i *InputState) updateActions(key int) {
	for _, a := range i.actions {
		if !slices.Contains(a.keys, key) {
			continue
		}
		down := slices.ContainsFunc(a.keys, i.KeyDown)
		if down == a.down {
			continue
		}
		a.down = down
		edges := &a.keyboard
		if key >= MouseLeft {
			edges = &a.mouse
		}
		if down {
			edges.pressed = true
		} else {
			edges.released = true
		}
	}
}

// Focus changes cancel held inputs without generating release events.
func (i *InputState) resetActions(keyboardOnly bool) {
	for _, a := range i.actions {
		a.down = slices.ContainsFunc(a.keys, i.KeyDown)
		a.keyboard = actionEdges{}
		if !keyboardOnly {
			a.mouse = actionEdges{}
		}
	}
}
