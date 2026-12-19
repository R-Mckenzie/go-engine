package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/R-Mckenzie/go-engine/engine"
)

func TestStarterGPU(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL")
	}
	t.Chdir(t.TempDir()) // Both UI and scene must work without files on disk.
	frame := func(inspect bool) []byte {
		game := engine.CreateGameFS(960, 640, files)
		game.SetIntegerScaling(true)
		game.SetScene(engine.NewScene2D(func(s *engine.Scene2D) error {
			return garden(s, inspect)
		}))
		img, err := game.RunSnapshot()
		if err != nil {
			t.Fatal(err)
		}
		return img.Pix
	}
	if bytes.Equal(frame(false), frame(true)) {
		t.Fatal("lighting inspector did not change the frame")
	}
}
