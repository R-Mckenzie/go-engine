package engine_test

import (
	"os"
	"testing"
	"time"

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

// Silent, but crossfades two tracks on the real device.
func TestCrossfadeTracks(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires audio")
	}
	assets := engine.NewAssets(os.DirFS("testdata"))
	defer assets.Unload()
	from, err := assets.Track("tone.ogg", "tone_mono.ogg")
	if err != nil {
		t.Fatal(err)
	}
	to, err := assets.Track("tone.ogg")
	if err != nil {
		t.Fatal(err)
	}
	for _, track := range []*engine.Track{from, to, from} {
		from.Stop(50 * time.Millisecond)
		to.Stop(50 * time.Millisecond)
		if err := track.Play(0, 50*time.Millisecond); err != nil {
			t.Fatal(err)
		}
		from.SetStem(1, 0.5, 50*time.Millisecond)
		time.Sleep(150 * time.Millisecond)
	}
	from.Pause()
	from.Stop(time.Second)
}
