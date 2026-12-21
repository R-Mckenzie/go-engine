package engine_test

import (
	"os"
	"testing"

	"github.com/R-Mckenzie/go-engine/engine"
)

func TestStopAndReplaySound(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires audio")
	}
	assets := engine.NewAssets(os.DirFS("../res"))
	defer assets.Unload()
	clip, err := assets.Sound("fire.wav")
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := clip.Play(0); err != nil {
			t.Fatal(err)
		}
		if err := clip.Loop(0); err != nil {
			t.Fatal(err)
		}
		clip.Stop()
	}
}
