package engine

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"github.com/go-gl/mathgl/mgl32"
)

func TestManagedLights(t *testing.T) {
	s := NewScene2D(nil)
	hero := &ManagedSprite{}
	hero.handle = s.World.Spawn(hero)
	l := s.Light(Torch())
	l.AttachTo(hero)
	l.Offset(12, -8)
	l.Colour = RGB(255, 128, 0)
	if l.Colour != Hex(0xff8000) || Torch().Colour == l.Colour {
		t.Fatal("shared or incorrect colour")
	}
	s.AfterUpdate = func() { hero.At(10, 30) }
	s.Update(targetDelta)
	sample := func() Light {
		v, ok := l.submission(s.elapsed, &s.World)
		if !ok {
			t.Fatal("light missing")
		}
		return v
	}
	first := sample()
	if first.position != (mgl32.Vec3{22, 22, l.Height}) {
		t.Fatal(first.position)
	}
	s.Paused = true
	s.Update(time.Second)
	if sample() != first || sample() != first {
		t.Fatal("flicker during pause")
	}
	s.Paused = false
	s.Update(targetDelta)
	if sample().Colour == first.Colour {
		t.Fatal("torch did not flicker")
	}
	hero.Remove()
	if _, ok := l.submission(s.elapsed, &s.World); ok {
		t.Fatal("light outlived sprite")
	}
	s.Update(targetDelta)
	if l.target != nil || len(s.lights) != 0 {
		t.Fatal("target retained")
	}
	steady := s.Light(Lantern())
	steady.At(4, 5)
	a, _ := steady.submission(0, &s.World)
	b, _ := steady.submission(time.Second, &s.World)
	if a != b || a.position != (mgl32.Vec3{4, 5, steady.Height}) {
		t.Fatal("lantern moved or flickered")
	}
	s.Exit()
	if !steady.removed || s.elapsed != 0 {
		t.Fatal("light state retained on exit")
	}
}

func TestRadiusCullingAndLimit(t *testing.T) {
	r := renderer{bounds: viewport{0, 0, 100, 100}}
	l := Light{radius: 10, Colour: mgl32.Vec4{1, 1, 1, 1}}
	for _, tc := range []struct {
		x, y    float32
		visible bool
	}{
		{-19, 50, true}, {120, 50, false}, {-14, -14, true}, {-15, -15, false},
	} {
		l.position = mgl32.Vec3{tc.x, tc.y, 250}
		if r.bounds.seesLight(l) != tc.visible {
			t.Fatalf("visibility at %v", tc)
		}
	}
	for i := 0; i < MAX_LIGHTS+3; i++ {
		l.position = mgl32.Vec3{float32(i), 50, 10}
		r.PushLight(l)
	}
	l.position[0] = -100
	r.PushLight(l)
	if len(r.lights) != MAX_LIGHTS || r.DroppedLights() != 3 {
		t.Fatal(len(r.lights), r.DroppedLights())
	}
	for i, v := range r.lights {
		if v.position.X() != float32(i) {
			t.Fatal("light order changed")
		}
	}
}

// Measure the actual shader through the default exponential post-process.
func TestPointLightGPU(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL")
	}
	font, err := os.ReadFile("../res/ProggyClean.ttf")
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	white := image.NewRGBA(image.Rect(0, 0, 1, 1))
	white.Set(0, 0, color.White)
	if err := png.Encode(&buf, white); err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{"res/ProggyClean.ttf": {Data: font}, "white.png": {Data: buf.Bytes()}, "res/ui9slice.png": {Data: buf.Bytes()}}
	game := CreateGameFS(320, 240, files)
	game.SetScene(NewScene2D(func(s *Scene2D) error {
		s.Environment = Environment{Exposure: 1}
		plane, err := s.Sprite("white.png")
		if err != nil {
			return err
		}
		plane.At(160, 120)
		plane.Scale = 320
		for i, h := range []float32{5, 180} {
			l := s.Light(PointLight{Colour: Hex(0xffffff), Radius: 40, Height: h, Intensity: 0.8})
			l.At(float32(50+180*i)+0.5, 120.5)
		}
		return nil
	}))
	frame, err := game.RunSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []int{50, 230} {
		for _, tc := range []struct {
			distance int
			gain     float64
		}{{0, 1}, {40, 0.1}, {80, 0}} {
			px := (x + tc.distance) * frame.Rect.Dx() / 320
			got := frame.RGBAAt(px, frame.Rect.Dy()/2).R
			want := 255 * (1 - math.Exp(-0.8*tc.gain))
			if math.Abs(float64(got)-want) > 2 {
				t.Errorf("light x=%d distance=%d: got %d want %.2f", x, tc.distance, got, want)
			}
		}
	}
}

func TestPointLightAtTime(t *testing.T) {
	s := NewScene2D(nil)
	torch := Torch()
	l := s.Light(torch)
	l.At(37, 42)
	for _, elapsed := range []time.Duration{0, 125 * time.Millisecond, time.Second} {
		got, ok := torch.AtTime(37, 42, elapsed)
		want, active := l.submission(elapsed, &s.World)
		if !ok || !active || got != want {
			t.Fatalf("direct torch differs from scene at %v", elapsed)
		}
	}
	torch.Intensity = 0
	if _, ok := torch.AtTime(37, 42, 0); ok {
		t.Fatal("disabled torch submitted")
	}
}
