package engine

import (
	"slices"
	"time"
)

// Entity receives fixed updates and submits its own drawing commands.
type Entity interface {
	Update(time.Duration)
	Draw()
}

// World visits entities in spawn order. Its zero value is ready to use.
// Changes during Update or Draw take effect when that pass finishes.
type World struct {
	entities        []*EntityHandle
	count           int
	visiting, dirty bool
}

// EntityHandle identifies one spawn, even if an entity is reused.
type EntityHandle struct {
	world  *World
	entity Entity
}

func (w *World) Spawn(e Entity) *EntityHandle {
	if e == nil {
		panic("engine: cannot spawn nil entity")
	}
	h := &EntityHandle{world: w, entity: e}
	w.entities = append(w.entities, h)
	if !w.visiting {
		w.count++
	}
	return h
}

// Remove is safe to call repeatedly, including on a pending spawn.
func (h *EntityHandle) Remove() {
	if h == nil {
		return
	}
	w := h.world
	if w == nil {
		return
	}
	h.world = nil
	w.dirty = true
	if !w.visiting {
		w.finish()
	}
}

func (w *World) Len() int { return w.count }

func (w *World) Update(dt time.Duration) {
	w.visit(func(e Entity) { e.Update(dt) })
}

func (w *World) Draw() {
	w.visit(func(e Entity) { e.Draw() })
}

func (w *World) visit(fn func(Entity)) {
	if w.visiting {
		panic("engine: recursive world iteration")
	}
	w.visiting = true
	defer w.finish()
	for _, h := range w.entities {
		fn(h.entity)
	}
}

func (w *World) finish() {
	w.visiting = false
	if w.dirty {
		w.entities = slices.DeleteFunc(w.entities, func(h *EntityHandle) bool {
			if h.world != nil {
				return false
			}
			h.entity = nil
			return true
		})
		w.dirty = false
	}
	w.count = len(w.entities)
}
