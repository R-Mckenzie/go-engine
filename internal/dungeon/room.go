package dungeon

import (
	"errors"
	"io/fs"
	"log"
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
	"github.com/go-gl/mathgl/mgl32"
)

type room struct {
	*session
	name     string
	paused   bool
	menuRow  int
	notice   string
	resume   *saveGame
	overlay  engine.DebugOverlay
	player   player
	camera   engine.Camera2D
	tileMap  engine.Tilemap
	shot     *engine.Sound
	fire     *engine.Sound
	world    engine.World
	spawn    engine.MapObject
	entities []engine.Entity
	handles  []*engine.EntityHandle
	doors    []*door
	warden   *guard
}

func (s *room) Enter() {
	for _, e := range s.entities {
		if item, ok := e.(*pickup); ok && !item.inventory[item.name] {
			normal, err := s.game.SceneAssets.Texture(item.normalPath)
			if err == nil {
				item.sprite.SetNormal(&normal)
			} else if !errors.Is(err, fs.ErrNotExist) {
				panic(err)
			}
		}
	}
	s.shot = mustLoad(s.game.SceneAssets.Sound("res/shot.mp3"))
	s.spawnEntities()
	s.syncFire()
}

func (s *room) setPaused(paused bool) {
	s.paused = paused
	if !paused {
		s.notice = ""
	}
	s.syncFire()
}

func (s *room) syncFire() {
	if s.fire == nil {
		return
	}
	if s.paused {
		s.fire.PauseLoop()
		return
	}
	if err := s.fire.Loop(0.25); err != nil {
		log.Print(err)
	}
}

func (s *room) spawnEntities() {
	s.player.swinging = false
	s.player.strike = false
	s.animator.Current = nil
	s.paused = s.resume != nil
	s.notice = ""
	if s.resume != nil {
		s.player.body.SetPos(s.resume.X, s.resume.Y)
		s.player.left = s.resume.Left
		s.resume = nil
		s.notice = "Game loaded"
	} else {
		s.player.body.SetPos(s.spawn.X, s.spawn.Y)
	}
	s.player.move(mgl32.Vec2{})
	s.followPlayer()
	s.handles = append(s.handles, s.world.Spawn(&s.player))
	for _, e := range s.entities {
		if item, ok := e.(*pickup); ok && item.inventory[item.name] {
			continue
		}
		if g, ok := e.(*guard); ok && g.hp == 0 {
			continue
		}
		h := s.world.Spawn(e)
		if g, ok := e.(*guard); ok {
			g.handle = h
		}
		s.handles = append(s.handles, h)
		if item, ok := e.(*pickup); ok {
			item.handle = h
		}
	}
}

func (s *room) Exit() {
	s.player.effects = hitEffects{}
	for _, e := range s.entities {
		if item, ok := e.(*pickup); ok {
			item.sprite.SetNormal(nil)
		}
	}
	if s.fire != nil {
		s.fire.StopLoop()
	}
	s.shot = nil
	for _, h := range s.handles {
		h.Remove()
	}
	s.handles = s.handles[:0]
}

func (s *room) won() bool { return s.warden != nil && s.warden.hp == 0 }

func (s *room) restart() {
	clear(s.inventory)
	*s.player.health = health{hp: maxHP}
	for _, room := range s.rooms {
		room.player.left = false
		for _, e := range room.entities {
			if g, ok := e.(*guard); ok {
				g.reset()
			}
		}
	}
	s.inventoryOpen = false
	s.switchTo(s.rooms["hall"])
}

func (s *room) retry() {
	*s.player.health = health{hp: maxHP}
	s.player.effects = hitEffects{}
	s.player.body.SetPos(s.spawn.X, s.spawn.Y)
	s.player.move(mgl32.Vec2{})
	s.player.swinging = false
	s.player.strike = false
	s.animator.Current = nil
	for _, e := range s.entities {
		if g, ok := e.(*guard); ok && g.hp > 0 {
			g.reset()
		}
	}
	s.followPlayer()
}

func (s *room) Update(dt time.Duration) {
	if engine.Input.ActionOnce("menu") {
		s.menuRow = 0
		s.setPaused(!s.paused)
		return
	}
	if s.paused {
		s.updateMenu()
		return
	}
	s.player.effects.update(dt)
	if s.won() {
		if engine.Input.ActionOnce("retry") {
			s.restart()
		}
		return
	}
	if engine.Input.ActionOnce("debug") {
		s.showDebug = !s.showDebug
	}
	if s.player.health.hp == 0 {
		if engine.Input.ActionOnce("retry") {
			s.retry()
		}
		return
	}
	s.player.health.cooldown -= dt
	s.tileMap.Update(dt)
	s.world.Update(dt)
	switch {
	case engine.Input.ActionOnce("zoomReset"):
		s.camera.SetZoom(1)
	case engine.Input.ActionOnce("zoomIn"):
		s.camera.SetZoom(min(4, s.camera.Zoom()*2))
	case engine.Input.ActionOnce("zoomOut"):
		s.camera.SetZoom(max(0.5, s.camera.Zoom()/2))
	}
	s.followPlayer()

	s.updateAudio()

	if engine.Input.ActionOnce("inventory") {
		s.inventoryOpen = !s.inventoryOpen
	}

	if engine.Input.ActionOnce("toggleShader") {
		s.adjustSetting(menuEdges, 1)
	}

	s.player.animate(&s.animator, dt)
}

func (s *room) updateAudio() {
	if engine.Input.ActionOnce("playMusic") {
		if err := s.music.Loop(0.5); err != nil {
			log.Print(err)
		}
	}
	if engine.Input.ActionOnce("pauseMusic") {
		s.music.PauseLoop()
	}
	if engine.Input.ActionOnce("stopMusic") {
		s.music.StopLoop()
	}
	if s.player.strike {
		if err := s.shot.Play(2); err != nil {
			log.Print(err)
		}
	}
}

func (s *room) followPlayer() {
	w, h := s.tileMap.PixelSize()
	s.camera.Follow(s.player.Pos.Vec2(), w, h)
}

func (s *room) Draw() {
	view := s.player.effects.shake.View(s.camera)
	engine.Renderer.BeginScene(view, mgl32.Vec3{0.3, 0.3, 0.3}, 1)
	engine.Renderer.PushItem(&s.tileMap)
	s.world.Draw()
	engine.Renderer.PushLight(engine.NewLight(s.player.Pos[0], s.player.Pos[1], 50, 1, 1, 1, 0.3, 0.3, 0.3, 2))

	engine.UI.Begin()
	s.world.DrawSparks(view)
	s.player.effects.strikes.Draw(view, mgl32.Vec4{1, 0.81, 0.26, 1})
	s.player.effects.damage.Draw(view, mgl32.Vec4{1, 0.16, 0.12, 1})
	if s.paused {
		s.drawMenu()
	} else {
		s.drawHUD(view)
		if s.showDebug {
			s.overlay.Draw(view, &s.world, &s.tileMap, s.game.FrameTime())
		}
	}
	engine.UI.End()
}
