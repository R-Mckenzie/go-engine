package main

import (
	"log"
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
	"github.com/go-gl/mathgl/mgl32"
)

const playerLayer = engine.MapLayer << 1

type Player struct {
	effects      hitEffects
	camera       *engine.Camera2D
	aim          mgl32.Vec2
	health       *health
	swing        *engine.Animation
	attacks      [2]*engine.Animation
	left, strike bool
	engine.Sprite
	body    engine.KinematicBody
	motion  engine.Motion
	speed   float32
	tileMap *engine.Tilemap
}

func NewPlayer(tileMap *engine.Tilemap, texture engine.Texture) Player {
	return Player{
		Sprite: engine.NewSprite(64, 64, 0, 0, 10, texture, nil),
		body: engine.KinematicBody{
			Solid: engine.Solid{Bounds: engine.NewCollider(64, 64, 0, 0), Layer: playerLayer},
			Mask:  engine.MapLayer,
		},
		speed:   300, // pixels per second
		tileMap: tileMap,
	}
}

func (p *Player) Draw() {
	engine.Renderer.PushItem(p.Sprite)
	if p.swing != nil && p.swing.FrameIndex() == 2 {
		tip := p.Pos.Vec2().Add(p.attackDirection().Mul(68))
		engine.Renderer.PushLight(engine.NewLight(tip.X(), tip.Y(), 24, 1, 0.85, 0.5, 0.3, 0.5, 0.6, 2))
	}
}

func (p *Player) aimAt(screen mgl32.Vec2) {
	p.aim = p.camera.ScreenToWorld(screen).Sub(p.Pos.Vec2())
	if p.aim.Len() > 0 {
		p.aim = p.aim.Normalize()
	}
	if p.aim.X() != 0 {
		p.left = p.aim.X() < 0
	}
}

func (p *Player) attackDirection() mgl32.Vec2 {
	if p.aim != (mgl32.Vec2{}) {
		return p.aim
	}
	if p.left {
		return mgl32.Vec2{-1, 0}
	}
	return mgl32.Vec2{1, 0}
}

func (p *Player) Update(dt time.Duration) {
	p.strike = false
	if p.swing != nil && !p.swing.IsPlaying {
		p.swing = nil
	}
	if p.swing == nil {
		if engine.Input.ActionDown("moveLeft") {
			p.left = true
		} else if engine.Input.ActionDown("moveRight") {
			p.left = false
		}
		if engine.Input.ActionOnce("attack") {
			p.aim = mgl32.Vec2{}
			if click, ok := engine.Input.MousePressPosition(engine.MouseRight); ok {
				p.aimAt(click)
			}
			p.swing = p.attacks[0]
			if p.left {
				p.swing = p.attacks[1]
			}
			p.swing.PlayOnce()
		}
	}
	if p.swing != nil {
		before := p.swing.FrameIndex()
		p.swing.Update(dt)
		p.strike = before < 2 && p.swing.FrameIndex() >= 2
		p.move(mgl32.Vec2{})
		return
	}
	move := mgl32.Vec2{}
	if engine.Input.ActionDown("moveUp") {
		move[1] -= 1
	}
	if engine.Input.ActionDown("moveLeft") {
		move[0] -= 1
	}
	if engine.Input.ActionDown("moveDown") {
		move[1] += 1
	}
	if engine.Input.ActionDown("moveRight") {
		move[0] += 1
	}
	if move.Len() > 0 {
		move = move.Normalize()
	}

	p.move(move.Mul(p.speed * float32(dt.Seconds())))
}

func (p *Player) move(delta mgl32.Vec2) {
	p.motion = p.body.Move(delta, p.tileMap)
	x, y := p.body.Bounds.Center()
	p.Pos[0], p.Pos[1] = float32(x), float32(y)
}

// =====
type testScene struct {
	name        string
	paused      bool
	menuRow     int
	settings    *settings
	notice      string
	resume      *saveGame
	inventory   map[string]bool
	overlay     engine.DebugOverlay
	game        *engine.Game
	p           Player
	camera      engine.Camera2D
	tileMap     engine.Tilemap
	music, shot *engine.Sound
	world       engine.World
	spawn       engine.MapObject
	rooms       map[string]engine.Scene
	entities    []engine.Entity
	handles     []*engine.EntityHandle
	doors       []*door
	warden      *guard
	dungeon     []*testScene
}

var animator engine.Animator

func mustLoad[T any](asset T, err error) T {
	if err != nil {
		panic(err)
	}
	return asset
}

func bindControls() {
	engine.Input.Bind("moveUp", engine.KeyW, engine.KeyUp, engine.PadUp)
	engine.Input.Bind("moveLeft", engine.KeyA, engine.KeyLeft, engine.PadLeft)
	engine.Input.Bind("moveDown", engine.KeyS, engine.KeyDown, engine.PadDown)
	engine.Input.Bind("moveRight", engine.KeyD, engine.KeyRight, engine.PadRight)
	engine.Input.Bind("playMusic", engine.KeyP)
	engine.Input.Bind("pauseMusic", engine.KeyO)
	engine.Input.Bind("stopMusic", engine.KeyM)
	engine.Input.Bind("attack", engine.KeyV, engine.MouseRight, engine.PadX)
	engine.Input.Bind("menu", engine.KeyTab, engine.PadStart)
	engine.Input.Bind("save", engine.KeyF5, engine.PadLeftBumper)
	engine.Input.Bind("load", engine.KeyF9, engine.PadRightBumper)
	engine.Input.Bind("retry", engine.KeyR, engine.PadA)
	engine.Input.Bind("inventory", engine.KeyI, engine.PadY)
	engine.Input.Bind("toggleShader", engine.KeyC)
	engine.Input.Bind("interact", engine.KeyE, engine.PadA)
	engine.Input.Bind("clickDoor", engine.MouseLeft)
	engine.Input.Bind("confirm", engine.KeyEnter, engine.PadA)
	engine.Input.Bind("cancel", engine.PadB)
	engine.Input.Bind("debug", engine.KeyF3)
	engine.Input.Bind("zoomIn", engine.KeyEqual, engine.KeyKPAdd)
	engine.Input.Bind("zoomOut", engine.KeyMinus, engine.KeyKPSubtract)
	engine.Input.Bind("zoomReset", engine.Key0, engine.KeyKP0)
}

func newRooms(game *engine.Game) map[string]engine.Scene {
	bindControls()

	music := mustLoad(game.Assets.Music("res/music.mp3"))
	run := mustLoad(game.Assets.Image("res/3 Dude_Monster/Dude_Monster_Run_6.png"))
	idle := mustLoad(game.Assets.Image("res/3 Dude_Monster/Dude_Monster_Idle_4.png"))

	runRight := engine.NewAnimation(run, 7, 6, 1, 32, 32, false)
	runLeft := engine.NewAnimation(run, 7, 6, 1, 32, 32, true)
	idleAnim := engine.NewAnimation(idle, 7, 4, 1, 32, 32, false)

	animator = engine.NewAnimator()
	animator.Add(runRight, "run_right")
	animator.Add(runLeft, "run_left")
	animator.Add(idleAnim, "idle")
	animator.Add(engine.NewAnimation(idle, 7, 4, 1, 32, 32, true), "idle_left")

	game.Assets.LoadShader("shaders/postprocessVertex.glsl", "shaders/funkyEdgesFragment.glsl", "funky lines")

	attack := mustLoad(game.Assets.Image("res/3 Dude_Monster/Dude_Monster_Attack1_4.png"))
	attacks := [2]*engine.Animation{engine.NewAnimation(attack, 10, 4, 1, 32, 32, false), engine.NewAnimation(attack, 10, 4, 1, 32, 32, true)}
	prefs := defaultSettings()
	life := &health{hp: maxHP}
	inventory := make(map[string]bool)
	rooms := make(map[string]engine.Scene)
	var dungeon []*testScene
	for name, path := range map[string]string{"hall": "res/test.tmx", "vault": "res/vault.tmx", "crypt": "res/crypt.tmx", "sanctum": "res/sanctum.tmx"} {
		s := &testScene{
			settings: &prefs, name: name, inventory: inventory, game: game, rooms: rooms, music: music, camera: engine.NewCamera2D(0, 0),
			tileMap: game.Assets.LoadTilemap(path, "res/atlas.png", "res/atlas_n.png", 2),
		}
		s.p = NewPlayer(&s.tileMap, idleAnim.Frame())
		s.p.camera = &s.camera
		s.p.health = life
		s.p.attacks = attacks
		s.spawn = mustLoad(s.tileMap.Objects.SpawnPoint("start"))
		rooms[name] = s
		dungeon = append(dungeon, s)
	}
	// Resolve door destinations only once every room is available.
	for _, s := range dungeon {
		s.dungeon = dungeon
		s.entities = mustLoad(s.factories().Build(s.tileMap.Objects, "Gameplay"))
	}
	return rooms
}

type pickup struct {
	name      string
	inventory map[string]bool
	sprite    engine.Sprite
	player    *Player
	handle    *engine.EntityHandle
}

func (p *pickup) trigger() engine.Trigger {
	bounds := engine.NewCollider(int(p.sprite.Width), int(p.sprite.Height), int(p.sprite.Pos[0]), int(p.sprite.Pos[1]))
	return engine.Trigger{Bounds: bounds, Mask: playerLayer}
}

func (p *pickup) DrawDebug(d *engine.DebugOverlay) { d.Trigger(p.trigger()) }
func (p *Player) DrawDebug(d *engine.DebugOverlay) { d.Collider(p.body.Bounds) }

func (p *pickup) Update(time.Duration) {
	contact := p.trigger().Check(p.player.motion)
	if contact.Entered || contact.Inside {
		p.inventory[p.name] = true
		p.handle.Remove()
	}
}

func (p *pickup) Draw() { engine.Renderer.PushItem(p.sprite) }

func (s *testScene) Enter() {
	for _, e := range s.entities {
		if item, ok := e.(*pickup); ok && !item.inventory[item.name] {
			norm := mustLoad(s.game.SceneAssets.Texture("res/figurine_n.png"))
			item.sprite.SetNormal(&norm)
		}
	}
	s.shot = mustLoad(s.game.SceneAssets.Sound("res/shot.mp3"))
	s.spawnEntities()
}

func (s *testScene) spawnEntities() {
	s.p.swing = nil
	s.p.strike = false
	animator.Current = nil
	s.paused = s.resume != nil
	s.notice = ""
	if s.resume != nil {
		s.p.body.SetPos(s.resume.X, s.resume.Y)
		s.p.left = s.resume.Left
		s.resume = nil
		s.notice = "Game loaded"
	} else {
		s.p.body.SetPos(s.spawn.X, s.spawn.Y)
	}
	s.p.move(mgl32.Vec2{})
	s.followPlayer()
	s.handles = append(s.handles, s.world.Spawn(&s.p))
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

func (s *testScene) Exit() {
	s.p.effects = hitEffects{}
	for _, e := range s.entities {
		if item, ok := e.(*pickup); ok {
			item.sprite.SetNormal(nil)
		}
	}
	s.shot = nil
	for _, h := range s.handles {
		h.Remove()
	}
	s.handles = s.handles[:0]
}

var showDebug bool
var invOpen bool = false

var r, g, b float32 = 0.3, 0.3, 0.3
var f1, f2, f3 float32 = 0.3, 0.3, 0.3
var intensity float32 = 2
var exposure float32 = 1

var playerName string

func (s *testScene) won() bool { return s.warden != nil && s.warden.hp == 0 }

func (s *testScene) restart() {
	clear(s.inventory)
	*s.p.health = health{hp: maxHP}
	for _, room := range s.dungeon {
		room.p.left = false
		for _, e := range room.entities {
			if g, ok := e.(*guard); ok {
				g.reset()
			}
		}
	}
	invOpen = false
	s.game.SetScene(s.rooms["hall"])
}

func (s *testScene) Update(dt time.Duration) {
	if engine.Input.ActionOnce("menu") {
		s.menuRow = 0
		s.paused = !s.paused
		s.notice = ""
		return
	}
	if s.paused {
		s.updateMenu()
		return
	}
	s.p.effects.update(dt)
	if s.won() {
		if engine.Input.ActionOnce("retry") {
			s.restart()
		}
		return
	}
	if engine.Input.ActionOnce("debug") {
		showDebug = !showDebug
	}
	if s.p.health.hp == 0 {
		if engine.Input.ActionOnce("retry") {
			*s.p.health = health{hp: maxHP}
			s.p.effects = hitEffects{}
			s.p.body.SetPos(s.spawn.X, s.spawn.Y)
			s.p.move(mgl32.Vec2{})
			s.p.swing = nil
			animator.Current = nil
			for _, e := range s.entities {
				if g, ok := e.(*guard); ok && g.hp > 0 {
					g.reset()
				}
			}
			s.followPlayer()
		}
		return
	}
	s.p.health.cooldown -= dt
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

	if engine.Input.ActionOnce("playMusic") {
		if err := s.music.Loop(-1); err != nil {
			log.Print(err)
		}
	}
	if engine.Input.ActionOnce("pauseMusic") {
		s.music.PauseLoop()
	}
	if engine.Input.ActionOnce("stopMusic") {
		s.music.StopLoop()
	}
	if s.p.strike {
		if err := s.shot.Play(1); err != nil {
			log.Print(err)
		}
	}

	if engine.Input.ActionOnce("inventory") {
		invOpen = !invOpen
	}

	if engine.Input.ActionOnce("toggleShader") {
		s.adjustSetting(menuEdges, 1)
	}

	if s.p.swing != nil {
		animator.Current = nil
		if s.p.swing.Changed {
			s.p.SetTexture(s.p.swing.Frame())
		}
		return
	}
	if engine.Input.ActionDown("moveLeft") {
		animator.Trigger("run_left")
	} else if engine.Input.ActionDown("moveRight") {
		animator.Trigger("run_right")
	} else {
		if s.p.left {
			animator.Trigger("idle_left")
		} else {
			animator.Trigger("idle")
		}
	}

	animator.Update(dt)
	if animator.Current.Changed {
		s.p.Sprite.SetTexture(animator.Frame())
	}
}

func (s *testScene) followPlayer() {
	w, h := s.tileMap.PixelSize()
	s.camera.Follow(s.p.Pos.Vec2(), w, h)
}

func (s *testScene) Draw() {
	view := s.p.effects.shake.View(s.camera)
	engine.Renderer.BeginScene(view, mgl32.Vec3{r, g, b}, exposure)
	engine.Renderer.PushItem(&s.tileMap)
	s.world.Draw()
	engine.Renderer.PushLight(engine.NewLight(s.p.Pos[0], s.p.Pos[1], 50, 1, 1, 1, f1, f2, f3, intensity))

	engine.UI.Begin()
	s.p.effects.strikes.Draw(view, mgl32.Vec4{1, 0.81, 0.26, 1})
	s.p.effects.damage.Draw(view, mgl32.Vec4{1, 0.16, 0.12, 1})
	if s.paused {
		s.drawMenu()
		engine.UI.End()
		return
	}
	s.drawHUD(view)

	if showDebug {
		s.overlay.Draw(view, &s.world, &s.tileMap, s.game.FrameTime())
	}
	engine.UI.End()
}
