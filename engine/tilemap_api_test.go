package engine_test

import (
	"os"
	"testing"

	"github.com/R-Mckenzie/go-engine/engine"
)

func TestTilemapEditsGPU(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL")
	}
	game := engine.CreateGameFS(128, 128, os.DirFS(".."))
	defer game.Close()
	m, err := game.Assets.LoadTilemap("res/test.tmx", "", "", 2)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if err := m.SetLayerVisible("Details", false); err != nil {
		t.Fatal(err)
	}
	if err := m.SetLayerVisible("Collision", true); err == nil {
		t.Fatal("Collision exposed for drawing")
	}
	for _, solid := range []bool{false, true} {
		if err := m.SetCollision(1, 1, solid); err != nil {
			t.Fatal(err)
		}
		if engine.CollidesMapPoint(m, 96, 96) != solid {
			t.Fatal("scaled cell did not change")
		}
	}
}
