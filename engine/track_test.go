package engine

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io/fs"
	"math"
	"os"
	"testing"
	"testing/fstest"
	"time"
)

// levelWAV is a stereo file holding one steady value.
func levelWAV(rate, frames int, value float64) *fstest.MapFile {
	var b bytes.Buffer
	size := uint32(frames * 4)
	b.WriteString("RIFF")
	binary.Write(&b, binary.LittleEndian, 36+size)
	b.WriteString("WAVEfmt ")
	binary.Write(&b, binary.LittleEndian, struct {
		Size             uint32
		Format, Channels uint16
		Rate, Bytes      uint32
		Align, Bits      uint16
	}{16, 1, 2, uint32(rate), uint32(rate * 4), 4, 16})
	b.WriteString("data")
	binary.Write(&b, binary.LittleEndian, size)
	for range frames * 2 {
		binary.Write(&b, binary.LittleEndian, int16(value*math.MaxInt16))
	}
	return &fstest.MapFile{Data: b.Bytes()}
}

// playSilently starts a voice without opening the speaker.
func playSilently(t *testing.T, track *Track, volume float64, fade time.Duration) *trackVoice {
	t.Helper()
	v, err := track.newVoice()
	if err != nil {
		t.Fatal(err)
	}
	v.resume(volume, fade)
	track.voice = v
	t.Cleanup(func() { track.Stop(0) })
	return v
}

func near(a, b float64) bool { return math.Abs(a-b) < 0.001 }

func TestTrackMixesAndFadesStems(t *testing.T) {
	a := NewAssets(fstest.MapFS{"base.wav": levelWAV(1000, 300, 0.25), "drums.wav": levelWAV(1000, 300, 0.5)})
	defer a.Unload()
	track, err := a.Track("base.wav", "drums.wav")
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := a.Track("base.wav", "drums.wav"); again != track || a.Len() != 2 {
		t.Fatal("track not cached")
	}
	track.SetStem(1, 0, 0)
	v := playSilently(t, track, 1, 0)
	out := make([][2]float64, 100)
	if v.Stream(out); !near(out[0][0], 0.25) || !near(out[99][1], 0.25) {
		t.Fatalf("silent stem is heard: %v .. %v", out[0], out[99])
	}
	track.SetStem(1, 1, 100*time.Millisecond)
	if v.Stream(out); !near(out[49][0], 0.5) || !near(out[99][0], 0.75) {
		t.Fatalf("stem fade: %v at half way, %v at the end", out[49][0], out[99][0])
	}
	if track.Stem(1) != 1 {
		t.Fatalf("Stem(1) = %v", track.Stem(1))
	}

	// A paused track is silent and keeps its place.
	pos := v.pos
	track.Pause()
	if v.Stream(out); out[0][0] != 0 || v.pos != pos {
		t.Fatalf("paused: heard %v, moved %d", out[0][0], v.pos-pos)
	}
	v.resume(1, 0)

	// Coming back during a fade out keeps the place too.
	track.Stop(200 * time.Millisecond)
	if v.Stream(out); !near(out[99][0], 0.375) {
		t.Fatalf("half way through the fade out = %v", out[99][0])
	}
	if err := track.Play(1, 100*time.Millisecond); err != nil || track.voice != v {
		t.Fatal("Play restarted a track that was fading out")
	}
	if v.Stream(out); !near(out[99][0], 0.75) {
		t.Fatalf("resumed at %v", out[99][0])
	}

	track.Stop(50 * time.Millisecond)
	if v.Stream(out); out[99][0] != 0 || track.voice != nil {
		t.Fatal("track still playing after its fade out")
	}
	if n, ok := v.Stream(out); n != 0 || ok {
		t.Fatal("a finished voice must leave the mixer")
	}
}

func TestTrackStemsMustMatch(t *testing.T) {
	a := NewAssets(fstest.MapFS{
		"base.wav": levelWAV(1000, 300, 0.25), "long.wav": levelWAV(1000, 301, 0.25),
		"fast.wav": levelWAV(2000, 300, 0.25), "notes.txt": {Data: []byte("x")},
	})
	defer a.Unload()
	for _, other := range []string{"long.wav", "fast.wav", "notes.txt"} {
		if _, err := a.Track("base.wav", other); err == nil {
			t.Errorf("accepted %s beside base.wav", other)
		}
	}
	if _, err := a.Track("base.wav", "none.ogg"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing stem: %v", err)
	}
	if _, err := a.Track(); err == nil {
		t.Error("accepted a track with no stems")
	}
}

// The second time round has to be the same samples as the first.
func TestOggLoopsExactly(t *testing.T) {
	a := NewAssets(os.DirFS("testdata"))
	defer a.Unload()
	for _, name := range []string{"tone.ogg", "tone_mono.ogg"} {
		track, err := a.Track(name)
		if err != nil {
			t.Fatal(err)
		}
		if track.rate != 44100 || track.length != 22050 {
			t.Fatalf("%s: %d samples at %d Hz, want 22050 at 44100", name, track.length, track.rate)
		}
		v := playSilently(t, track, 1, 0)
		out := make([][2]float64, 2*track.length)
		v.Stream(out)
		peak := 0.0
		for i := range track.length {
			peak = max(peak, math.Abs(out[i][0]))
			if math.Abs(out[i][0]-out[i+track.length][0]) > 1e-4 {
				t.Fatalf("%s: sample %d is %v, then %v", name, i, out[i][0], out[i+track.length][0])
			}
		}
		if peak < 0.05 {
			t.Fatalf("%s is silent", name)
		}
		// A 220 Hz tone crosses zero upwards 110 times in half a second.
		rises := 0
		for i := 1; i < track.length; i++ {
			if out[i-1][0] < 0 && out[i][0] >= 0 {
				rises++
			}
		}
		if rises < 108 || rises > 112 {
			t.Errorf("%s: %d cycles, want 110", name, rises)
		}
	}
}
