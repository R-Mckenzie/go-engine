package engine

import (
	"log"

	"github.com/go-gl/glfw/v3.3/glfw"
)

type window struct {
	win    *glfw.Window
	Width  int
	Height int

	// These are to fix incorrect rendering on macOS
	windowMoved bool
	moveDir     int
}

func createWindow(width, height int) *window {
	if err := glfw.Init(); err != nil {
		glfw.Terminate()
		panic(err)
	}
	log.Println("Initialised glfw")

	glfw.WindowHint(glfw.Resizable, glfw.True)
	glfw.WindowHint(glfw.ContextVersionMajor, 4)
	glfw.WindowHint(glfw.ContextVersionMinor, 1)
	glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCoreProfile)
	glfw.WindowHint(glfw.ContextVersionMajor, 4)
	glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True)

	win, err := glfw.CreateWindow(width, height, "Go Game Engine", nil, nil)
	if err != nil {
		panic(err)
	}

	gameWindow := &window{
		win:         win,
		Width:       width,
		Height:      height,
		windowMoved: false,
		moveDir:     1,
	}

	win.SetSizeCallback(func(win *glfw.Window, width, height int) {
		gameWindow.Width = width
		gameWindow.Height = height
	})

	win.MakeContextCurrent()
	glfw.SwapInterval(1)

	log.Println("Created window")
	return gameWindow
}

func (w *window) getSize() (float32, float32) {
	width, height := w.win.GetSize()
	return float32(width), float32(height)
}

func (w *window) getFramebuffer() (float32, float32) {
	width, height := w.win.GetFramebufferSize()
	return float32(width), float32(height)
}

func (w *window) setTitle(title string) {
	w.win.SetTitle(title)
}

func (w *window) redraw() {
	// These are to fix incorrect rendering on macOS
	if !w.windowMoved {
		// x, y := w.win.GetPos()
		// w.win.SetPos(x+w.moveDir, y)
		// w.moveDir *= -1
		// w.windowMoved = true
	}
	w.win.SwapBuffers()
}

func (w *window) pollEvents() {
	glfw.PollEvents()
}

func (w *window) close() {
	if !w.closed() {
		w.win.SetShouldClose(true)
	}
}

func (w *window) closed() bool {
	return w.win.ShouldClose()
}

func (w *window) Terminate() {
	glfw.Terminate()
}

func WindowSize() (int, int) {
	return glfw.GetCurrentContext().GetSize()
}

// SetVSync requests synchronization with the display on the game thread.
func (g *Game) SetVSync(enabled bool) {
	if enabled {
		glfw.SwapInterval(1)
	} else {
		glfw.SwapInterval(0)
	}
}
