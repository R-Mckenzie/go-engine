package engine

import (
	"os"
	"runtime"
	"testing"
	"testing/fstest"

	"github.com/faiface/beep"
	"github.com/go-gl/gl/v4.1-core/gl"
)

func TestAssetLifetimes(t *testing.T) {
	data, err := os.ReadFile("../res/shot.mp3")
	if err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{"shot.v1.MP3": {Data: data}}
	shared, room := NewAssets(files), NewAssets(files)
	defer shared.Unload()
	defer room.Unload()
	if _, err := room.Font("font.ttf"); err == nil {
		t.Fatal("missing font loaded")
	}
	if _, err := room.Texture("shot.v1.MP3"); err == nil || room.Len() != 0 {
		t.Fatal("cached invalid texture")
	}
	fontData, err := os.ReadFile("../res/ProggyClean.ttf")
	if err != nil {
		t.Fatal(err)
	}
	files["font.ttf"] = &fstest.MapFile{Data: fontData}
	font, err := room.Font("font.ttf")
	if err != nil {
		t.Fatal(err)
	}
	music, err := shared.Sound("shot.v1.MP3")
	if err != nil {
		t.Fatal(err)
	}
	shot, err := room.Sound("shot.v1.MP3")
	if err != nil || shot == music {
		t.Fatalf("independent sound ownership: %v", err)
	}
	clear(files)
	if again, err := room.Sound("shot.v1.MP3"); err != nil || again != shot {
		t.Fatal("sound cache miss")
	}
	if again, err := room.Font("font.ttf"); err != nil || again != font {
		t.Fatal("font cache miss")
	}

	// Model in-flight playback without requiring an audio device.
	ctrl := &beep.Ctrl{Streamer: shot.buffer.Streamer(0, shot.buffer.Len())}
	playing[ctrl] = shot
	g := Game{scene: &World{}, Assets: shared, SceneAssets: room}
	g.exitScene()
	if room.Len() != 0 || shot.buffer != nil || ctrl.Streamer != nil || playing[ctrl] != nil {
		t.Fatal("room sound survived exit")
	}
	if shared.Len() != 1 || music.buffer == nil {
		t.Fatal("shared sound lost on exit")
	}
	if err := shot.Play(0); err == nil {
		t.Fatal("played unloaded sound")
	}
}

func TestAssetGPU(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	win, err := createWindow(128, 128, "")
	if err != nil {
		t.Fatal(err)
	}
	defer win.Terminate()
	if err := gl.Init(); err != nil {
		t.Fatal(err)
	}
	checkTextureReload(t)
	files := os.DirFS("../res")
	shared, room := NewAssets(files), NewAssets(files)
	defer shared.Unload()
	defer room.Unload()
	persistent, err := shared.Image("man.png")
	if err != nil {
		t.Fatal(err)
	}
	baseline := len(gpuCleanup)
	for range 20 {
		img, err := room.Image("man.png")
		if err != nil {
			t.Fatal(err)
		}
		tex, err := room.Texture("man.png")
		if err != nil || tex.image != img || room.Len() != 1 {
			t.Fatal("duplicate image upload")
		}
		font, err := room.Font("ProggyClean.ttf")
		if err != nil {
			t.Fatal(err)
		}
		font.genNewFontSize(16)
		atlas := font.atlas[16].id
		if !gl.IsTexture(img.id) || !gl.IsTexture(atlas) {
			t.Fatal("missing GPU asset")
		}
		room.Unload()
		if gl.IsTexture(img.id) || gl.IsTexture(atlas) || !gl.IsTexture(persistent.id) || len(gpuCleanup) != baseline {
			t.Fatal("incorrect GPU asset lifetime")
		}
		if err := gl.GetError(); err != gl.NO_ERROR {
			t.Fatalf("OpenGL error %#x", err)
		}
	}
}

func TestSoundStop(t *testing.T) {
	assets := NewAssets(os.DirFS("../res"))
	defer assets.Unload()
	shot, err := assets.Sound("fire.wav")
	if err != nil {
		t.Fatal(err)
	}
	other, err := assets.Sound("shot.mp3")
	if err != nil {
		t.Fatal(err)
	}
	play := func(sound *Sound) *beep.Ctrl {
		c := &beep.Ctrl{Streamer: sound.buffer.Streamer(0, sound.buffer.Len())}
		playing[c] = sound
		return c
	}
	loop, first, second, unrelated := play(shot), play(shot), play(shot), play(other)
	shot.loop = loop
	shot.Stop()
	shot.Stop()
	for _, c := range []*beep.Ctrl{loop, first, second} {
		if playing[c] != nil || c.Streamer != nil {
			t.Fatal("voice survived Stop")
		}
	}
	if shot.loop != nil || shot.buffer == nil || playing[unrelated] != other || unrelated.Streamer == nil {
		t.Fatal("stop changed cached sound or unrelated playback")
	}
}
