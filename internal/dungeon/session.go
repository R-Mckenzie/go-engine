// Package dungeon implements the four-room demo game.
package dungeon

import (
	"io/fs"
	"log"

	"github.com/R-Mckenzie/go-engine/engine"
)

const width, height = 960, 640

// Options selects development tools for the demo. The zero value starts normal play.
type Options struct {
	WatchAssets, WatchShaders bool
	ProfileHall, ProfileCrypt bool
	Zoom                      float64
	Unculled                  bool
}

// Run opens the demo using files for both the UI and dungeon assets.
func Run(files fs.FS, opts Options) {
	game := engine.CreateGameFS(width, height, files)
	defer game.Close()
	if opts.WatchAssets {
		game.WatchAssets()
	} else if opts.WatchShaders {
		game.WatchShaders()
	}

	run := newSession(game)
	hall := run.rooms["hall"]
	switch {
	case opts.ProfileHall:
		hall.camera.SetZoom(float32(opts.Zoom))
		game.SetScene(hall)
		log.Printf("Hall zoom %gx, culling %t", hall.camera.Zoom(), !opts.Unculled)
		game.RunFrameProfileWithCulling(!opts.Unculled)
	case opts.ProfileCrypt:
		game.SetScene(run.rooms["crypt"])
		game.RunFrameProfile()
	default:
		hall.restoreSettings()
		game.SetScene(hall)
		game.Run()
	}
}

// A session owns everything shared across room visits.
type session struct {
	game     *engine.Game
	rooms    map[string]*room
	switchTo func(*room)

	health                   health
	inventory                map[string]bool
	settings                 settings
	playerName               string
	showDebug, inventoryOpen bool

	animator engine.Animator
	music    *engine.Sound
	torch    *engine.Prefab
}

func mustLoad[T any](asset T, err error) T {
	if err != nil {
		panic(err)
	}
	return asset
}

func newSession(game *engine.Game) *session {
	bindControls()
	run := &session{
		game:      game,
		rooms:     make(map[string]*room),
		switchTo:  func(next *room) { game.SetScene(next) },
		health:    health{hp: maxHP},
		inventory: make(map[string]bool),
		settings:  defaultSettings(),
		torch:     mustLoad(game.Assets.LoadPrefab("res/torch.json")),
		music:     mustLoad(game.Assets.Music("res/music.mp3")),
	}
	running := mustLoad(game.Assets.Image("res/hero_run.png"))
	idle := mustLoad(game.Assets.Image("res/hero_idle.png"))

	runRight := engine.NewAnimation(running, 12, 6, 1, 32, 32, false)
	runLeft := engine.NewAnimation(running, 12, 6, 1, 32, 32, true)
	idleAnim := engine.NewAnimation(idle, 5, 4, 1, 32, 32, false)

	run.animator = engine.NewAnimator()
	run.animator.Add(runRight, "run_right")
	run.animator.Add(runLeft, "run_left")
	run.animator.Add(idleAnim, "idle")
	run.animator.Add(engine.NewAnimation(idle, 5, 4, 1, 32, 32, true), "idle_left")

	game.Assets.LoadShader("shaders/postprocessVertex.glsl", "shaders/funkyEdgesFragment.glsl", "funky lines")

	attack := mustLoad(game.Assets.LoadClip("res/hero_attack.png", engine.Clip{
		FrameWidth: attackFrameWidth, FrameHeight: 32, Frames: 4, FPS: 10,
	}))

	for name, path := range roomMaps {
		s := &room{
			session: run,
			name:    name,
			tileMap: mustLoad(game.Assets.LoadTilemap(path, "res/atlas.png", "res/atlas_n.png", 2)),
		}
		s.player = newPlayer(&s.tileMap, idleAnim.Frame())
		s.player.camera = &s.camera
		s.player.health = &run.health
		s.player.attack = attack.NewSprite()
		s.player.attack.Scale = 2
		s.player.attack.OnFrame = func(index int) {
			if index == 2 {
				s.player.strike = true
			}
		}
		s.spawn = mustLoad(s.tileMap.Objects.SpawnPoint("start"))

		run.rooms[name] = s
	}
	// Doors can resolve their destinations once all rooms exist.
	for _, s := range run.rooms {
		s.entities = mustLoad(s.factories().Build(s.tileMap.Objects, "Gameplay"))
	}
	return run
}
