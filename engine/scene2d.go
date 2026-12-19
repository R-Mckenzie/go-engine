package engine

import (
	"fmt"
	"slices"
	"time"

	"github.com/go-gl/mathgl/mgl32"
)

// Environment sets the ambient lighting and exposure for a scene.
type Environment struct {
	Ambient  mgl32.Vec3
	Exposure float32
}

// Neutral lights the whole scene without requiring a point light.
func Neutral() Environment { return Environment{Ambient: mgl32.Vec3{1, 1, 1}, Exposure: 2} }

// Scene2D owns its map, world and callbacks for one entry. Configure them
// in the setup function passed to NewScene2D. Keep persistent state outside it.
type Scene2D struct {
	transition Tween
	from, to   Environment
	Shake      CameraShake
	// HitStop freezes simulation for this much unpaused time. Input and HUD stay live.
	HitStop        time.Duration
	clips          map[clipKey]*SpriteClip
	lights         []*ManagedLight
	cameraTarget   *ManagedSprite
	cameraHalfLife time.Duration
	elapsed        time.Duration
	setup          func(*Scene2D) error
	assets         *Assets

	Camera      Camera2D
	Environment Environment
	Map         *Tilemap // Set by LoadMap. Valid until exit.
	World       World
	Lights      []Light
	Paused      bool

	// OnInput runs before the pause check, so it can resume the simulation.
	OnInput func()
	// OnUpdate runs before the map and world. AfterUpdate runs after movement
	// for following entities with a camera or light.
	OnUpdate    func(time.Duration)
	AfterUpdate func()
	// OnHUD runs inside a UI pass every draw, even while paused.
	OnHUD func()
}

// NewScene2D calls setup on each entry with a fresh scene. A nil setup
// creates an empty scene. Use Game.RunE to receive setup errors.
func NewScene2D(setup func(*Scene2D) error) *Scene2D {
	return &Scene2D{setup: setup, Environment: Neutral()}
}

func (s *Scene2D) enter(assets *Assets) error {
	s.assets = assets
	if s.setup != nil {
		return s.setup(s)
	}
	return nil
}

// LoadMap loads a single Tiled map at native scale from the scene filesystem.
// The atlas is resolved relative to the TMX or external TSX that names it.
func (s *Scene2D) LoadMap(path string) error {
	return s.LoadMapWithMaterial(path, MaterialOptions{})
}

// LoadMapWithMaterial configures normal and emission maps for the resolved atlas.
func (s *Scene2D) LoadMapWithMaterial(path string, opts MaterialOptions) error {
	if s.assets == nil {
		return fmt.Errorf("load map %q: scene must be active", path)
	}
	if s.Map != nil {
		return fmt.Errorf("load map %q: scene already has a map", path)
	}
	m, err := s.assets.LoadTilemap(path, "", "", 1)
	if err != nil {
		return err
	}
	m.material, err = s.assets.material(m.atlasPath, m.textures[0].image, opts)
	if err != nil {
		m.Close()
		return fmt.Errorf("load map %q: %w", path, err)
	}
	s.Map = &m
	return nil
}

// Track centers the camera on a sprite now and follows it after each
// AfterUpdate. The map, if present, limits the view. Pass nil to stop.
// A half-life of zero follows immediately without smoothing.
func (s *Scene2D) Track(target *ManagedSprite, halfLife time.Duration) {
	s.cameraTarget = target
	s.cameraHalfLife = halfLife
	s.followTarget(0, 0)
}

func (s *Scene2D) followTarget(dt, halfLife time.Duration) {
	target := s.cameraTarget
	if target == nil {
		return
	}
	if target.handle == nil || target.handle.world != &s.World {
		s.cameraTarget = nil
		return
	}
	w, h := -1, -1
	if s.Map != nil {
		w, h = s.Map.PixelSize()
	}
	s.Camera.FollowSmooth(target.Position(), w, h, dt, halfLife)
}

// Update advances the simulation by one fixed tick unless paused.
func (s *Scene2D) Update(dt time.Duration) {
	if s.OnInput != nil {
		s.OnInput()
	}
	if s.Paused {
		return
	}
	if s.HitStop > 0 {
		s.HitStop = max(0, s.HitStop-dt)
		return
	}
	s.Shake.Update(dt)
	s.updateEnvironment(dt)
	if s.OnUpdate != nil {
		s.OnUpdate(dt)
	}
	if s.Map != nil {
		s.Map.Update(dt)
	}
	s.World.Update(dt)
	if s.AfterUpdate != nil {
		s.AfterUpdate()
	}
	s.followTarget(dt, s.cameraHalfLife)
	s.elapsed += dt
	s.lights = slices.DeleteFunc(s.lights, func(l *ManagedLight) bool {
		if l.target != nil && (l.target.handle == nil || l.target.handle.world != &s.World) {
			l.Remove()
		}
		return l.removed
	})
}

// Draw submits the map, entities, lights and HUD without advancing time.
func (s *Scene2D) Draw() {
	view := s.Shake.View(s.Camera)
	Renderer.BeginScene(view, s.Environment.Ambient, s.Environment.Exposure)
	if s.Map != nil {
		Renderer.PushItem(s.Map)
	}
	s.World.Draw()
	for _, light := range s.Lights {
		Renderer.PushLight(light)
	}
	for _, l := range s.lights {
		if light, ok := l.submission(s.elapsed, &s.World); ok {
			Renderer.PushLight(light)
		}
	}
	UI.Begin()
	s.World.DrawSparks(view)
	if s.OnHUD != nil {
		s.OnHUD()
	}
	UI.End()
}

// Exit detaches entities and releases map geometry before scene assets unload.
func (s *Scene2D) Exit() {
	for _, h := range s.World.entities {
		if sprite, ok := h.entity.(*ManagedSprite); ok {
			sprite.clearPlayback()
		}
		h.world = nil
		h.entity = nil
	}
	for _, l := range s.lights {
		l.Remove()
	}
	s.Map.Close()
	*s = Scene2D{setup: s.setup, Environment: Neutral()}
}

// DrawSparks submits active particle batches inside a UI pass before HUD text.
func (w *World) DrawSparks(view Camera2D) {
	w.visit(func(e Entity) {
		if m, ok := e.(interface{ DrawSparks(Camera2D) }); ok {
			m.DrawSparks(view)
		}
	})
}
