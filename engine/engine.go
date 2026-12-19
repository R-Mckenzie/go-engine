package engine

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"math"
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

// Config configures a game window and asset loading for [Open].
type Config struct {
	Width, Height  int   // Logical resolution in pixels (required, positive).
	Title          string
	FS             fs.FS // Asset filesystem. Defaults to os.DirFS(".").
	IntegerScaling bool
	VSync          *bool // Nil defaults to true.
	KeepEscape     bool  // Disable default Escape-to-quit when true.
	WatchAssets    bool  // Reload shaders, textures and JSON definitions from disk.
	UIFont, UISkin string
}

// Game owns the window, active scene and shared and scene-local asset caches.
type Game struct {
	Assets, SceneAssets *Assets
	Input               *InputState
	UI                  *UIContext
	Renderer            Renderer2D
	builtinAssets       *Assets
	window              *window
	scene               Scene
	pending             Scene

	watchShaders  bool
	nextEditCheck time.Time
	frameTime     time.Duration
	quit          bool
	keepEscape    bool
}

// Engine Systems
var Renderer Renderer2D
var Input *InputState
var UI *UIContext

var ScreenW, ScreenH float32

func validateConfig(cfg Config) error {
	if cfg.Width < 1 || cfg.Width >= math.MaxInt32 || cfg.Height < 1 || cfg.Height >= math.MaxInt32 {
		return fmt.Errorf("engine: window dimensions must be positive whole pixels within int32 range, got %dx%d", cfg.Width, cfg.Height)
	}
	return nil
}

// Open opens a game window configured by cfg on the main thread.
// Call [Game.Close] if setup fails before calling a run method.
func Open(cfg Config) (*Game, error) {
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}
	files := cfg.FS
	if files == nil {
		files = os.DirFS(".")
	}
	runtime.LockOSThread()
	g := &Game{keepEscape: cfg.KeepEscape}
	ready := false
	defer func() {
		if !ready {
			g.shutdown()
		}
	}()

	win, err := createWindow(cfg.Width, cfg.Height, cfg.Title)
	if err != nil {
		return nil, err
	}
	g.window = win
	g.window.integerScaling = cfg.IntegerScaling
	if cfg.VSync != nil {
		g.SetVSync(*cfg.VSync)
	}

	g.Input = initInput()
	g.Input.setWindow(win)
	Input = g.Input

	if err := gl.Init(); err != nil {
		return nil, err
	}
	log.Println(gl.GoStr(gl.GetString(gl.VERSION)))
	gl.Viewport(0, 0, int32(cfg.Width), int32(cfg.Height))
	gl.Enable(gl.DEPTH_TEST)
	gl.Enable(gl.BLEND)
	gl.DepthFunc(gl.LESS)
	gl.ClearColor(0.5, 0.5, 1, 1)

	width, height := float32(cfg.Width), float32(cfg.Height)
	g.Renderer = initRenderer2D(width, height)
	Renderer = g.Renderer

	assets := NewAssets(files)
	g.Assets = assets
	g.builtinAssets = NewAssets(defaultUIFS)

	uifont, err := loadUIFont(assets, g.builtinAssets, cfg.UIFont)
	if err != nil {
		return nil, err
	}
	skin, err := loadUISkin(assets, g.builtinAssets, cfg.UISkin)
	if err != nil {
		return nil, err
	}
	g.UI = &UIContext{
		font:        uifont,
		defaultFont: uifont,
		input:       g.Input,
		skin:        skin,
	}
	UI = g.UI

	ScreenW, ScreenH = width, height

	g.SceneAssets = NewAssets(files)
	if cfg.WatchAssets {
		g.WatchAssets()
	}
	ready = true
	return g, nil
}

func loadUIFont(assets, builtin *Assets, explicit string) (*Font, error) {
	if explicit != "" {
		return assets.Font(explicit)
	}
	font, err := assets.Font("res/ProggyClean.ttf")
	if errors.Is(err, fs.ErrNotExist) {
		return builtin.Font(defaultUIFontPath)
	}
	return font, err
}

func loadUISkin(assets, builtin *Assets, explicit string) (Texture, error) {
	if explicit != "" {
		return assets.Texture(explicit)
	}
	skin, err := assets.Texture("res/ui9slice.png")
	if errors.Is(err, fs.ErrNotExist) {
		return builtin.Texture(defaultUISkinPath)
	}
	return skin, err
}

// CreateGame opens a window with the given logical pixel size and reads assets
// from the working directory. Call it on the main thread.
func CreateGame(width, height float32) *Game {
	return CreateGameFS(width, height, os.DirFS("."))
}

// CreateGameFS uses files for UI assets and both game and scene caches.
// Missing res/ProggyClean.ttf or res/ui9slice.png falls back to embedded defaults.
func CreateGameFS(width, height float32, files fs.FS) *Game {
	for _, v := range []float32{width, height} {
		if !(v >= 1 && v < math.MaxInt32) || v != float32(int32(v)) {
			panic("engine: window dimensions must be positive whole pixels within int32 range")
		}
	}
	g, err := Open(Config{Width: int(width), Height: int(height), FS: files})
	if err != nil {
		panic(err)
	}
	return g
}

// Bound catch-up work after a stall, such as dragging the window.
func steps(acc *time.Duration, elapsed time.Duration) int {
	*acc += min(max(elapsed, 0), time.Second/4)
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

// Close releases a game if setup fails before a run method. Run methods
// close automatically. Call on the creating thread.
func (g *Game) Close() {
	if g.window != nil {
		g.shutdown()
	}
}

func (g *Game) shutdown() {
	defer runtime.UnlockOSThread()
	defer func() {
		g.Renderer, g.Input, g.UI = nil, nil, nil
		Renderer, Input, UI = nil, nil, nil
		ScreenW, ScreenH = 0, 0
	}()
	if g.window != nil {
		defer func() {
			g.window.Terminate()
			g.window = nil
		}()
		defer releaseGPU()
	}
	if g.builtinAssets != nil {
		defer g.builtinAssets.Unload()
	}
	if g.Assets != nil {
		defer g.Assets.Unload()
	}
	if g.SceneAssets != nil && g.scene == nil {
		defer g.SceneAssets.Unload()
	}
	g.exitScene()
}

func (g *Game) startScene() error {
	if g.scene == nil && g.pending == nil {
		return errors.New("engine: call SetScene before running the game")
	}
	return g.applyScene()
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
	defer g.Close()
	if err := g.startScene(); err != nil {
		return err
	}
	prev := time.Now()
	var lastDraw time.Time
	var acc time.Duration
	for !g.quit {
		g.window.pollEvents()
		Input.pollGamepad()
		if g.window.closed() || (!g.keepEscape && Input.KeyOnce(KeyEscape)) {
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
	if g.scene != nil && g.SceneAssets != nil {
		defer g.SceneAssets.Unload()
	}
	if s, ok := g.scene.(interface{ Exit() }); ok {
		s.Exit()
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
	if s, ok := next.(interface{ enterGame(*Game) error }); ok {
		if err := s.enterGame(g); err != nil {
			g.exitScene()
			return err
		}
	} else if s, ok := next.(interface{ enter(*Assets) error }); ok {
		if err := s.enter(g.SceneAssets); err != nil {
			g.exitScene()
			return err
		}
	} else if s, ok := next.(interface{ Enter() }); ok {
		s.Enter()
	}
	return nil
}

// SetEscapeToQuit controls whether uncaptured Escape quits before Update.
// Enabled by default.
func (g *Game) SetEscapeToQuit(enabled bool) { g.keepEscape = !enabled }

func (g *Game) Quit() {
	g.quit = true
}
