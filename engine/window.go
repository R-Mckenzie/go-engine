package engine

import (
	"log"

	"github.com/go-gl/glfw/v3.3/glfw"
)

type window struct {
	win            *glfw.Window
	integerScaling bool
}

func createWindow(width, height int, title string) (*window, error) {
	if title == "" {
		title = "Go Game Engine"
	}
	ready := false
	defer func() {
		if !ready {
			glfw.Terminate()
		}
	}()
	if err := glfw.Init(); err != nil {
		return nil, err
	}
	log.Println("Initialised glfw")

	glfw.WindowHint(glfw.Resizable, glfw.True)
	glfw.WindowHint(glfw.ContextVersionMajor, 4)
	glfw.WindowHint(glfw.ContextVersionMinor, 1)
	glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCoreProfile)
	glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True)

	win, err := glfw.CreateWindow(width, height, title, nil, nil)
	if err != nil {
		return nil, err
	}

	win.MakeContextCurrent()
	glfw.SwapInterval(1)

	log.Println("Created window")
	ready = true
	return &window{win: win}, nil
}

// SetTitle changes the title of the open game window.
func (g *Game) SetTitle(title string) { g.window.win.SetTitle(title) }

func (w *window) redraw() {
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

// WindowSize requires a current game context on the calling thread.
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
