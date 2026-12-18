package engine

import (
	"testing"
	"time"
)

func TestPlayOnce(t *testing.T) {
	a := Animation{frames: 4, frameTime: 100 * time.Millisecond}
	a.PlayOnce()
	a.Update(200 * time.Millisecond)
	if a.FrameIndex() != 2 || !a.IsPlaying {
		t.Fatal("expected third frame")
	}
	a.Update(190 * time.Millisecond)
	if a.FrameIndex() != 3 || !a.IsPlaying {
		t.Fatal("last frame ended early")
	}
	a.Update(time.Second)
	if a.FrameIndex() != 3 || a.IsPlaying {
		t.Fatal("one-shot wrapped")
	}
	a.PlayOnce()
	if a.FrameIndex() != 0 || !a.IsPlaying {
		t.Fatal("failed to restart")
	}
	a.Play()
	a.Update(500 * time.Millisecond)
	if a.FrameIndex() != 1 || !a.IsPlaying {
		t.Fatal("looping playback not restored")
	}
}
