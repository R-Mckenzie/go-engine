package engine

import (
	"math"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"github.com/faiface/beep"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/go-gl/mathgl/mgl32"
	"github.com/lafriks/go-tiled"
)

func TestOpenConfigValidation(t *testing.T) {
	for _, cfg := range []Config{
		{Width: 0, Height: 640},
		{Width: 960, Height: 0},
		{Width: -10, Height: 100},
		{Width: math.MaxInt32, Height: 100},
	} {
		if _, err := Open(cfg); err == nil {
			t.Errorf("Open(%+v) accepted invalid dimensions", cfg)
		}
	}
}

func TestDefaultUIAssetsFallback(t *testing.T) {
	empty := NewAssets(fstest.MapFS{})
	builtin := NewAssets(defaultUIFS)
	defer empty.Unload()
	defer builtin.Unload()

	font, err := loadUIFont(empty, builtin, "")
	if err != nil || font == nil {
		t.Fatalf("expected embedded default font fallback, got err=%v", err)
	}
	if _, err := loadUIFont(empty, builtin, "missing.ttf"); err == nil {
		t.Fatal("expected error for missing explicit UIFont")
	}
	// Verify the embedded skin PNG is present and valid bytes.
	if data, err := defaultUIFS.ReadFile(defaultUISkinPath); err != nil || len(data) == 0 {
		t.Fatalf("embedded default skin missing: %v", err)
	}
}

func TestColorAndVecHelpers(t *testing.T) {
	if got := RGBA(255, 0, 128, 255); got != (Color{1, 0, 128.0 / 255, 1}) {
		t.Fatalf("RGBA mismatch: %v", got)
	}
	if got := HexAlpha(0x336699, 0.5); got != (Color{0x33 / 255.0, 0x66 / 255.0, 0x99 / 255.0, 0.5}) {
		t.Fatalf("HexAlpha mismatch: %v", got)
	}
	var v Vec2 = mgl32.Vec2{3, 4}
	if v.Len() != 5 {
		t.Fatalf("Vec2 alias broken: %v", v)
	}
}

type constantStreamer struct{ sample [2]float64 }

func (c constantStreamer) Stream(samples [][2]float64) (int, bool) {
	for i := range samples {
		samples[i] = c.sample
	}
	return len(samples), true
}
func (constantStreamer) Err() error { return nil }

var _ beep.Streamer = constantStreamer{}

func TestLinearAudioGain(t *testing.T) {
	level := &VolumeLevel{percent: 50}
	for _, tc := range []struct {
		vol, want float64
	}{
		{0, 0},
		{-2, 0},
		{math.NaN(), 0},
		{math.Inf(1), 0},
		{0.5, 0.25},
		{1.0, 0.5},
		{2.0, 1.0},
	} {
		v := &voice{streamer: constantStreamer{sample: [2]float64{1, -1}}, volume: tc.vol, level: level}
		buf := make([][2]float64, 2)
		n, ok := v.Stream(buf)
		if n != 2 || !ok || buf[0][0] != tc.want || buf[0][1] != -tc.want {
			t.Errorf("vol=%v: got %v, want %v", tc.vol, buf[0], tc.want)
		}
	}
}

func TestDefaultMoveActions(t *testing.T) {
	old := Input
	defer func() { Input = old }()
	Input = initInput()

	move := DefaultMoveActions()
	Input.event(KeyD, glfw.Press)
	Input.event(KeyW, glfw.Press)
	if dir := move.Direction(); dir != (Vec2{1, -1}) {
		t.Fatalf("keyboard direction = %v, want (1, -1)", dir)
	}
	Input.event(KeyD, glfw.Release)
	Input.event(KeyW, glfw.Release)
	Input.event(PadLeft, glfw.Press)
	if dir := move.Direction(); dir != (Vec2{-1, 0}) {
		t.Fatalf("gamepad direction = %v, want (-1, 0)", dir)
	}
}

type hudEntity struct {
	onHUD func()
}

func (hudEntity) Update(time.Duration) {}
func (hudEntity) Draw()                {}
func (h hudEntity) DrawHUD() {
	if h.onHUD != nil {
		h.onHUD()
	}
}

type bloomRecorder struct {
	sceneRecorder
	bloomCalls int
	lastRadius float32
	lastInt    float32
}

func (r *bloomRecorder) SetBloom(radius, intensity float32) {
	r.bloomCalls++
	r.lastRadius = radius
	r.lastInt = intensity
}

func TestScene2DErgonomicsAndHooks(t *testing.T) {
	oldRenderer, oldUI, oldW, oldH := Renderer, UI, ScreenW, ScreenH
	defer func() { Renderer, UI, ScreenW, ScreenH = oldRenderer, oldUI, oldW, oldH }()
	r := &bloomRecorder{}
	Renderer, UI = r, &UIContext{}
	ScreenW, ScreenH = 960, 640

	s := NewScene2D(nil)
	if s.Screen() != (UIRect{W: 960, H: 640}) {
		t.Fatalf("Screen() = %+v", s.Screen())
	}
	if _, err := s.Sound("x.wav"); err == nil {
		t.Fatal("inactive scene loaded sound")
	}
	if _, err := s.Music("x.mp3"); err == nil {
		t.Fatal("inactive scene loaded music")
	}
	if _, err := s.LoadPrefab("x.json"); err == nil {
		t.Fatal("inactive scene loaded prefab")
	}

	shotData, err := os.ReadFile("../res/shot.mp3")
	if err != nil {
		t.Fatal(err)
	}
	a := NewAssets(fstest.MapFS{"shot.mp3": {Data: shotData}})
	defer a.Unload()
	if err := s.enter(a); err != nil {
		t.Fatal(err)
	}
	if s.Assets() != a {
		t.Fatal("Assets() mismatch")
	}
	if snd, err := s.Sound("shot.mp3"); err != nil || snd == nil {
		t.Fatalf("Scene2D.Sound failed: %v", err)
	}
	if mus, err := s.Music("shot.mp3"); err != nil || mus == nil {
		t.Fatalf("Scene2D.Music failed: %v", err)
	}

	// Default bloom skips redundant SetBloom call.
	s.Draw()
	if r.bloomCalls != 0 {
		t.Fatalf("unexpected SetBloom call for default bloom: %d", r.bloomCalls)
	}
	// Disabling bloom submits (0, 0).
	s.Bloom = BloomSettings{}
	s.Draw()
	if r.bloomCalls != 1 || r.lastRadius != 0 || r.lastInt != 0 {
		t.Fatalf("custom bloom not submitted: calls=%d (%g, %g)", r.bloomCalls, r.lastRadius, r.lastInt)
	}

	// Composable hooks and entity DrawHUD run in order and reset on Exit.
	var trace string
	s.OnInput = func() { trace += "I1" }
	s.AddInput(func() { trace += "I2" })
	s.OnUpdate = func(time.Duration) { trace += "U1" }
	s.AddUpdate(func(time.Duration) { trace += "U2" })
	s.AfterUpdate = func() { trace += "A1" }
	s.AddAfterUpdate(func() { trace += "A2" })
	s.World.Spawn(hudEntity{onHUD: func() { trace += "E" }})
	s.OnHUD = func() { trace += "H1" }
	s.AddHUD(func() { trace += "H2" })
	s.Update(targetDelta)
	s.Draw()
	if trace != "I1I2U1U2A1A2EH1H2" {
		t.Fatalf("hook order = %q, want I1I2U1U2A1A2EH1H2", trace)
	}
	s.Exit()
	if s.Bloom != DefaultBloom() || len(s.inputHooks) != 0 || len(s.hudHooks) != 0 || s.ShowDebug {
		t.Fatal("Exit did not reset Scene2D state")
	}
}

type spriteRecorder struct {
	Renderer2D
	items []Sprite
	ui    []renderItem
}

func (r *spriteRecorder) BeginScene(Camera, mgl32.Vec3, float32) {}
func (r *spriteRecorder) PushItem(item renderable) {
	if s, ok := item.(Sprite); ok {
		r.items = append(r.items, s)
	}
}
func (r *spriteRecorder) PushLight(Light)  {}
func (r *spriteRecorder) beginUI()         {}
func (r *spriteRecorder) PushUI(item renderItem) {
	r.ui = append(r.ui, item)
}

func TestManagedSpriteAndCharacterErgonomics(t *testing.T) {
	oldRenderer, oldUI, oldW, oldH := Renderer, UI, ScreenW, ScreenH
	defer func() { Renderer, UI, ScreenW, ScreenH = oldRenderer, oldUI, oldW, oldH }()
	r := &spriteRecorder{}
	Renderer, UI = r, &UIContext{}
	ScreenW, ScreenH = 960, 640

	a := NewAssets(fstest.MapFS{})
	a.images["idle.png"] = Image{id: 1, width: 64, height: 32}
	a.images["idle_e.png"] = Image{id: 2, width: 64, height: 32}
	a.images["run.png"] = Image{id: 3, width: 64, height: 32}
	s := NewScene2D(nil)
	if err := s.enter(a); err != nil {
		t.Fatal(err)
	}
	defer s.Exit()

	idle, err := s.LoadClip("idle.png", Clip{FrameWidth: 32, FrameHeight: 32, FPS: 5})
	if err != nil {
		t.Fatal(err)
	}
	run, err := s.LoadClip("run.png", Clip{FrameWidth: 32, FrameHeight: 32, FPS: 10})
	if err != nil {
		t.Fatal(err)
	}

	// SpawnClip + fluent chaining + PlayClipOnce + Rotation + Hidden + EmissionStrength + BurstColour.
	m := s.SpawnClip(idle).At(40, 50).SetEmissionStrength(0.35)
	m.Scale = 2
	m.Rotation = 0.5
	if m.Size() != (Vec2{64, 64}) {
		t.Fatalf("Size() = %v, want (64, 64)", m.Size())
	}
	if m.EmissionStrength() != 0.35 {
		t.Fatalf("EmissionStrength() = %g, want 0.35", m.EmissionStrength())
	}
	m.PlayClip(idle)
	if !m.IsPlaying() {
		t.Fatal("PlayClip did not start playback")
	}
	// Emission override survives SetClip / PlayClip.
	if m.EmissionStrength() != 0.35 {
		t.Fatalf("EmissionStrength lost across PlayClip: %g", m.EmissionStrength())
	}
	m.PlayClipOnce(run)
	if !m.IsPlaying() || !m.animation.once {
		t.Fatal("PlayClipOnce did not start one-shot playback")
	}
	// run.png has no emission map, so EmissionStrength reports 0.
	if m.EmissionStrength() != 0 {
		t.Fatalf("expected 0 without emission map, got %g", m.EmissionStrength())
	}
	m.PlayClip(idle)
	red := Color{1, 0, 0, 1}
	m.BurstColour(3, red)
	s.Draw()
	if len(r.items) != 1 || r.items[0].Rot[2] != 0.5 || r.items[0].strength != 0.35 {
		t.Fatalf("submitted sprite mismatch: %+v", r.items)
	}
	if len(r.ui) != 1 || r.ui[0].colour != red {
		t.Fatalf("custom spark colour not used: %+v", r.ui)
	}

	r.items = nil
	m.Hidden = true
	s.Draw()
	if len(r.items) != 0 {
		t.Fatal("Hidden sprite still submitted")
	}

	// Character as SpriteTarget for Track and AttachTo, plus Position and Remove.
	hero, err := s.Character(CharacterOptions{Idle: idle, Run: run, ColliderWidth: 12, ColliderHeight: 8, FootOffset: 10, Speed: 100})
	if err != nil {
		t.Fatal(err)
	}
	hero.At(120, 90)
	if hero.Position() != (Vec2{120, 90}) {
		t.Fatalf("Character.Position = %v", hero.Position())
	}
	s.Track(hero, 0)
	if s.cameraTarget != hero.Sprite {
		t.Fatal("Track did not accept *Character")
	}
	lamp := s.Light(Lantern()).AttachTo(hero).Offset(5, -4)
	if lamp.target != hero.Sprite {
		t.Fatal("AttachTo did not accept *Character")
	}
	if x, y := lamp.OffsetXY(); x != 5 || y != -4 {
		t.Fatalf("Offset chaining failed: (%g, %g)", x, y)
	}
	// Typed nil and untyped nil detach cleanly.
	var nilChar *Character
	lamp.AttachTo(nilChar)
	if lamp.target != nil {
		t.Fatal("typed nil Character did not detach")
	}
	s.Track(nil, 0)
	if s.cameraTarget != nil {
		t.Fatal("nil Track did not detach")
	}
	hero.Remove()
	if s.World.Len() != 1 { // only m remains
		t.Fatalf("Character.Remove left world len %d", s.World.Len())
	}
}

func TestColliderAndMapObjectHelpers(t *testing.T) {
	c := NewCollider(14, 8, 50, 60)
	w, h := c.Size()
	if c.Width() != 14 || c.Height() != 8 || w != 14 || h != 8 {
		t.Fatalf("Collider size getters mismatch: %dx%d", w, h)
	}

	o := MapObject{
		ID: 7,
		Properties: tiled.Properties{
			{Name: "target", Type: "string", Value: "vault"},
			{Name: "rate", Type: "int", Value: "12"},
			{Name: "scale", Type: "float", Value: "1.5"},
			{Name: "locked", Type: "bool", Value: "true"},
		},
	}
	if o.String("target") != "vault" || o.Int("rate") != 12 || o.Float("scale") != 1.5 || !o.Bool("locked") {
		t.Fatalf("MapObject property helpers failed: %q %d %g %v", o.String("target"), o.Int("rate"), o.Float("scale"), o.Bool("locked"))
	}

	// Map lights with different IDs start at staggered flicker phases.
	e1, err := makeMapLight(MapObject{ID: 1, Properties: tiled.Properties{{Name: "flicker", Value: "0.2"}}})
	if err != nil {
		t.Fatal(err)
	}
	e2, err := makeMapLight(MapObject{ID: 2, Properties: tiled.Properties{{Name: "flicker", Value: "0.2"}}})
	if err != nil {
		t.Fatal(err)
	}
	if e1.(*mapLight).elapsed == e2.(*mapLight).elapsed {
		t.Fatal("map lights share identical initial flicker phase")
	}
}

func TestFontMeasureAndUIContextWidgets(t *testing.T) {
	data, err := defaultUIFS.ReadFile(defaultUIFontPath)
	if err != nil {
		t.Fatal(err)
	}
	f, err := decodeFont(data)
	if err != nil {
		t.Fatal(err)
	}
	if f.Measure("", 20) != (Vec2{}) || f.Measure("abc", 0) != (Vec2{}) {
		t.Fatal("empty or invalid size should measure zero")
	}
	s1 := f.Measure("Hello", 20)
	s2 := f.Measure("Hello World", 20)
	if s1.X() <= 0 || s1.Y() <= 0 || s2.X() <= s1.X() || s1.Y() != s2.Y() {
		t.Fatalf("unexpected measurements: %v vs %v", s1, s2)
	}
	// Unsupported runes measure identically to '?'.
	if f.Measure("é", 20) != f.Measure("?", 20) {
		t.Fatal("unsupported rune measurement should match '?'")
	}

	// SetFont and nil reset.
	other, err := decodeFont(data)
	if err != nil {
		t.Fatal(err)
	}
	in := initInput()
	ctx := &UIContext{font: f, defaultFont: f, input: in}
	if ctx.Font() != f || ctx.Measure("Hello", 20) != s1 {
		t.Fatal("UIContext.Measure or Font mismatch")
	}
	ctx.SetFont(other)
	if ctx.Font() != other {
		t.Fatal("SetFont did not switch font")
	}
	ctx.SetFont(nil)
	if ctx.Font() != f {
		t.Fatal("SetFont(nil) did not restore default font")
	}

	oldW, oldH := ScreenW, ScreenH
	defer func() { ScreenW, ScreenH = oldW, oldH }()
	ScreenW, ScreenH = 800, 600
	if ctx.Screen() != (UIRect{W: 800, H: 600}) {
		t.Fatalf("UIContext.Screen() = %+v", ctx.Screen())
	}
}
