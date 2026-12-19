package engine

import (
	"io/fs"
	"log"
	"os"
	"runtime"
	"time"

	"github.com/go-gl/gl/v4.1-core/gl"
)

const (
	updatesPS   = 60
	targetDelta = time.Second / updatesPS
)

// Scene separates fixed simulation steps from rendering. Optional Enter and Exit
// methods run at scene boundaries. See [Game.SetScene].
type Scene interface {
	Update(dt time.Duration)
	Draw()
}

// Game owns the window, active scene and shared and scene-local asset caches.
type Game struct {
	Assets, SceneAssets *Assets
	window              *window
	scene               Scene
	pending             Scene

	watchShaders  bool
	nextEditCheck time.Time
	frameTime     time.Duration
	quit          bool
}

// Engine Systems
var Renderer Renderer2D
var Input *input
var UI *ui

var ScreenW, ScreenH float32

// CreateGame opens a window with the given logical pixel size and reads assets
// from the working directory. Call it on the main thread.
func CreateGame(width, height float32) *Game {
	return CreateGameFS(width, height, os.DirFS("."))
}

// CreateGameFS uses files for UI assets and both game and scene caches.
func CreateGameFS(width, height float32, files fs.FS) *Game {
	runtime.LockOSThread()

	// Create GLFW window and input
	win := createWindow(int(width), int(height))
	Input = initInput()
	Input.setWindow(win)

	// Init OpenGL
	if err := gl.Init(); err != nil {
		panic(err)
	}
	log.Println(gl.GoStr(gl.GetString(gl.VERSION)))
	gl.Viewport(0, 0, int32(width), int32(height))
	gl.Enable(gl.DEPTH_TEST)
	gl.Enable(gl.BLEND)
	gl.DepthFunc(gl.LESS)
	gl.ClearColor(0.5, 0.5, 1, 1)

	Renderer = Renderer2DInit(width, height)
	assets := NewAssets(files)
	uifont, err := assets.Font("res/ProggyClean.ttf")
	if err != nil {
		panic(err)
	}

	skin, err := assets.Texture("res/ui9slice.png")
	if err != nil {
		panic(err)
	}
	UI = &ui{
		font:  uifont,
		input: Input,
		skin:  skin,
	}

	ScreenW, ScreenH = width, height

	return &Game{
		Assets:      assets,
		SceneAssets: NewAssets(files),
		window:      win,
	}
}

// Bound catch-up work after a stall, such as dragging the window.
func steps(acc *time.Duration, elapsed time.Duration) int {
	*acc += min(elapsed, time.Second/4)
	n := int(*acc / targetDelta)
	*acc %= targetDelta
	return n
}

// FrameTime returns the interval between the two most recent draws, including vsync.
func (g *Game) FrameTime() time.Duration { return g.frameTime }

// Run processes updates and draws until Escape, window close or [Game.Quit].
// It releases scene and GPU resources before returning.
func (g *Game) Run() {
	if err := g.RunE(); err != nil {
		log.Print(err)
	}
}

// RunE runs the game like Run and returns scene setup errors after cleanup.
func (g *Game) RunE() error { return g.run(nil) }

func (g *Game) shutdown() {
	defer runtime.UnlockOSThread()
	defer g.window.Terminate()
	defer releaseGPU()
	defer g.Assets.Unload()
	g.exitScene()
}

func (g *Game) tick() error {
	g.scene.Update(targetDelta)
	Input.endTick()
	if g.quit {
		return nil
	}
	return g.applyScene()
}

// draw submits and renders one frame before presentation or readback.
func (g *Game) draw(display displayRect) int {
	Input.beginFrame()
	g.scene.Draw()
	Input.endFrame()
	return Renderer.render(display)
}

func (g *Game) run(profile *frameProfile) error {
	defer g.shutdown()
	if err := g.applyScene(); err != nil {
		return err
	}
	prev := time.Now()
	var lastDraw time.Time
	var acc time.Duration
	for !g.quit {
		g.window.pollEvents()
		Input.pollGamepad()
		if g.window.closed() || Input.KeyOnce(KeyEscape) {
			return nil
		}
		now := time.Now()
		n := steps(&acc, now.Sub(prev))
		prev = now
		if profile != nil {
			n = 1
		}
		for range n {
			if err := g.tick(); err != nil || g.quit {
				return err
			}
		}
		display := g.window.display()
		if display.width <= 0 || display.height <= 0 {
			time.Sleep(targetDelta)
			continue
		}
		drawStart := time.Now()
		if !lastDraw.IsZero() {
			g.frameTime = drawStart.Sub(lastDraw)
		}
		lastDraw = drawStart
		g.pollEdits(drawStart)
		calls := g.draw(display)
		g.window.redraw()
		if profile != nil && profile.record(calls) {
			return nil
		}
		if !g.quit {
			if err := g.applyScene(); err != nil {
				return err
			}
		}
	}
	return nil
}

// SetScene requests a switch before the next update or draw. The last
// request wins. Scenes may implement Enter() and/or Exit() for setup and
// teardown. Exit also runs before GPU shutdown.
func (g *Game) SetScene(s Scene) {
	if s == nil {
		panic("engine: nil scene")
	}
	g.pending = s
}

func (g *Game) exitScene() {
	if s, ok := g.scene.(interface{ Exit() }); ok {
		s.Exit()
	}
	if g.scene != nil && g.SceneAssets != nil {
		g.SceneAssets.Unload()
	}
	g.scene = nil
}

func (g *Game) applyScene() error {
	if g.pending == nil {
		return nil
	}
	next := g.pending
	g.pending = nil
	g.exitScene()
	g.scene = next
	Input.beginFrame()
	Input.endTick()
	Input.endFrame()
	if s, ok := next.(interface{ enter(*Assets) error }); ok {
		if err := s.enter(g.SceneAssets); err != nil {
			g.exitScene()
			return err
		}
	} else if s, ok := next.(interface{ Enter() }); ok {
		s.Enter()
	}
	return nil
}

func (g *Game) Quit() {
	g.quit = true
}
