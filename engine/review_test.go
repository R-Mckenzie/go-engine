package engine

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/faiface/beep"
	"github.com/go-gl/gl/v4.1-core/gl"
	"github.com/go-gl/mathgl/mgl32"
)

func TestScaledSpriteOrderAndCulling(t *testing.T) {
	s := NewSprite(8, 4, 100, 50, 1, Texture{}, nil)
	s.Scale = mgl32.Vec3{2, 3, 1}
	s.Rot[2] = math.Pi / 2
	s.SortOffset = 4
	bounds := viewport{94, 42, 106, 58}
	got := s.appendItems(nil, bounds)
	if len(got) != 1 || got[0].sortY != 54 || got[0].model[12] != 100 || got[0].model[13] != 50 || abs32(got[0].model[1]-2) > .001 {
		t.Fatalf("unexpected transform %v", got)
	}
	old := Renderer
	defer func() { Renderer = old }()
	r := &renderer{bounds: bounds}
	Renderer = r
	m := newManagedSprite(NewSprite(8, 4, 0, 0, 1, Texture{}, nil))
	m.Scale = 2
	m.At(100, 55)
	m.Draw()
	if len(r.renderBuffer) != 1 || worldOrder(got[0], r.renderBuffer[0]) >= 0 {
		t.Fatal("wrong order or culling")
	}
}

func TestStraightPixels(t *testing.T) {
	b := image.Rect(3, 4, 4, 5)
	straight := image.NewNRGBA(image.Rect(0, 0, 7, 8))
	straight.SetNRGBA(3, 4, color.NRGBA{255, 0, 0, 128})
	premul := image.NewRGBA(b)
	premul.SetRGBA(3, 4, color.RGBA{128, 0, 0, 128})
	for _, img := range []image.Image{straight.SubImage(b), premul} {
		if got := imagePixels(img); !bytes.Equal(got, []byte{255, 0, 0, 128}) {
			t.Fatalf("%T: %v", img, got)
		}
	}
}

func TestOddTileGeometry(t *testing.T) {
	m := Tilemap{tileSize: 5, width: 2, height: 1, textures: make([]Texture, 1)}
	for range 12 {
		m.staticLayers = append(m.staticLayers, []int{0, 0})
	}
	v, _ := m.vertices(false)
	if v[0] != 0 || v[5] != 5 || v[20] != 5 || v[25] != 10 || v[11] != 5 {
		t.Fatal(v[:40])
	}
	for i := 2; i < len(v); i += 5 {
		if v[i] != 0 {
			t.Fatal("logical layer reached clip space")
		}
	}
}

func TestInputAndBoundaryGuards(t *testing.T) {
	if got := editText("é界", []rune{'\b', 127, 'x', 'y'}, 2); got != "éx" {
		t.Fatal(got)
	}
	i := initInput()
	i.clicked = true
	i.presses[0] = mgl32.Vec2{10, 10}
	box := textField{w: 20, h: 20}
	if i.claimClick(textField{w: 5, h: 5}) || !i.claimClick(box) || i.claimClick(box) {
		t.Fatal("press delivered incorrectly")
	}
	var g Game
	if g.RunE() == nil {
		t.Fatal("missing scene accepted")
	}
	if _, err := g.RunSnapshot(); err == nil {
		t.Fatal("missing snapshot scene accepted")
	}
	var h *EntityHandle
	h.Remove()
	var a Animator
	if a.Frame() != (Texture{}) {
		t.Fatal("nonempty frame")
	}
	var c Camera2D
	c.SetZoom(math.SmallestNonzeroFloat32)
	if c.Zoom() != 1 {
		t.Fatal("zoom reciprocal overflow")
	}
	var shake CameraShake
	shake.Kick(2, time.Second)
	shake.Kick(float32(math.NaN()), time.Second)
	shake.Kick(3, 0)
	if shake.amplitude.Value() != 2 {
		t.Fatal("invalid kick replaced shake")
	}
	var shader Shader
	shader.SetVec4Array("", 0, nil)
	for _, fn := range []func(){
		func() { shader.SetVec3Array("", 2, make([]float32, 5)) },
		func() { shader.SetFloatArray("", -1, nil) },
		func() { new(World).Spawn(nil) },
		func() { new(KinematicBody).Move(mgl32.Vec2{float32(math.Inf(1)), 0}, nil) },
		func() { NewAnimation(Image{}, 0, 1, 1, 1, 1, false) },
		func() { CreateGame(0, 1) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("invalid input accepted")
				}
			}()
			fn()
		}()
	}
}

func TestResumeUpdatesGain(t *testing.T) {
	s := Sound{loop: &beep.Ctrl{Paused: true}, loopVoice: &voice{}}
	if err := s.Loop(0.5); err != nil || s.loop.Paused || s.loopVoice.volume != 0.5 {
		t.Fatal("resume lost volume")
	}
	if err := s.Loop(-1); err != nil || s.loopVoice.volume != 0 {
		t.Fatal("negative gain should clamp to zero")
	}
}

func TestMaterialGPU(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL")
	}
	g := CreateGameFS(128, 64, os.DirFS(".."))
	defer g.Close()
	d := g.window.display()
	pixel := func(c color.NRGBA) Texture {
		img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
		img.SetNRGBA(0, 0, c)
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatal(err)
		}
		tex, err := decodeImage(buf.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		return NewTextureFromAtlas(tex, 0, 0, 1, 1, false)
	}
	read := func(x int) [4]byte {
		var p [4]byte
		gl.ReadPixels(int32(x*d.width/128), int32(d.height/2), 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&p[0]))
		if err := gl.GetError(); err != gl.NO_ERROR {
			t.Fatalf("GL error %#x", err)
		}
		return p
	}
	red := pixel(color.NRGBA{255, 0, 0, 128})
	glow := pixel(color.NRGBA{0, 255, 0, 128})
	sprite := NewSprite(16, 16, 32, 32, 1, red, nil)
	sprite.SetEmission(&glow, 1)
	Renderer.BeginScene(Camera2D{}, mgl32.Vec3{1, 1, 1}, 2)
	files := NewAssets(fstest.MapFS{"v": {Data: []byte(ppVertexShaderSource)}, "f": {Data: []byte(ppFragmentShaderSource)}})
	files.LoadShader("v", "f", "pass")
	Renderer.SetPostShader("pass")
	old := shaderMap["pass"]
	count := len(watchedShaders)
	files.LoadShader("v", "f", "pass")
	files.Unload()
	if len(watchedShaders) != count || old.cleanup.cleanup != nil || Renderer.(*renderer).postShader != shaderMap["pass"] {
		t.Fatal("replacement leaked a shader or failed to update the post pass")
	}
	Renderer.SetBloom(0, 0)
	Renderer.PushItem(sprite)
	Renderer.render(d)
	// 1-exp(-2*alpha) for red and 1-exp(-2*alpha*alpha) for green.
	if p := read(32); p[0] < 159 || p[0] > 164 || p[1] < 98 || p[1] > 104 {
		t.Fatalf("wrong diffuse/emission or exposure %v", p)
	}
	white := pixel(color.NRGBA{255, 255, 255, 255})
	normal := pixel(color.NRGBA{255, 128, 128, 255})
	Renderer.BeginScene(Camera2D{}, mgl32.Vec3{}, 1)
	l, _ := (PointLight{Colour: mgl32.Vec3{1, 1, 1}, Height: 40, Intensity: 1, Radius: 200}).AtTime(110, 32, 0)
	Renderer.PushLight(l)
	sprite = NewSprite(16, 16, 32, 32, 1, white, &normal)
	Renderer.PushItem(sprite)
	sprite.Pos[0] = 64
	sprite.SetTexture(NewTextureFromAtlas(white.image, 0, 0, 1, 1, true))
	Renderer.PushItem(sprite)
	Renderer.render(d)
	if read(32)[0] < 100 || read(64)[0] > 5 {
		t.Fatal("flipped and unflipped normals lit alike")
	}
	// A flat surface keeps its falloff as the light descends. A horizontal
	// normal brightens up to the reflected-light limit of one.
	var previous byte
	for _, height := range []float32{120, 48, 5, 1} {
		Renderer.BeginScene(Camera2D{}, mgl32.Vec3{}, 1)
		light, _ := (PointLight{Colour: Hex(0xffffff), Height: height, Intensity: 1, Radius: 40}).AtTime(72.5, 32.5, 0)
		Renderer.PushLight(light)
		Renderer.PushItem(NewSprite(16, 16, 32, 32, 1, white, &normal))
		Renderer.PushItem(NewSprite(16, 16, 112, 32, 1, white, nil))
		Renderer.render(d)
		tilted, flat := read(32)[0], read(112)[0]
		if flat < 22 || flat > 27 || tilted < previous || tilted > 163 {
			t.Fatalf("height %g: flat %d tilted %d", height, flat, tilted)
		}
		previous = tilted
	}
	if previous < 159 {
		t.Fatal("low light did not reach reflected-light limit")
	}
}

func TestLayerOrderGPU(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL")
	}
	g := CreateGameFS(100, 100, os.DirFS(".."))
	defer g.Close()
	// A tall atlas with red/blue animation under a green floor and a hidden animated cover.
	atlas := image.NewNRGBA(image.Rect(0, 0, 5, 15))
	for y := range 15 {
		for x := range 5 {
			c := color.NRGBA{255, 0, 0, 255}
			if y >= 10 {
				c = color.NRGBA{0, 0, 255, 255}
			} else if y >= 5 {
				c = color.NRGBA{0, 255, 0, 255}
			}
			atlas.SetNRGBA(x, y, c)
		}
	}
	var data bytes.Buffer
	if err := png.Encode(&data, atlas); err != nil {
		t.Fatal(err)
	}
	const header = `<map orientation="orthogonal" width="2" height="1" tilewidth="5" tileheight="5">
 <tileset firstgid="1" name="tiles" tilewidth="5" tileheight="5" tilecount="3" columns="1">
 <image source="tiles.png" width="5" height="15"/>
 <tile id="0"><animation><frame tileid="0" duration="10"/><frame tileid="2" duration="10"/></animation></tile>
 </tileset>
 <layer name="bottom" width="2" height="1"><data encoding="csv">1,1</data></layer>`
	const empty = `<layer width="2" height="1"><data encoding="csv">0,0</data></layer>`
	const top = `<layer name="floor" width="2" height="1"><data encoding="csv">2,2</data></layer>
 <layer name="cover" visible="0" width="2" height="1"><data encoding="csv">1,1</data></layer></map>`
	files := fstest.MapFS{"tiles.png": {Data: data.Bytes()}, "room.tmx": {Data: []byte(header + strings.Repeat(empty, 10) + top)}}
	a := NewAssets(files)
	defer a.Unload()
	d := g.window.display()
	baseline := len(gpuCleanup)
	for visit := range 3 {
		m, err := a.LoadTilemap("room.tmx", "tiles.png", "", 1)
		if err != nil {
			t.Fatal(err)
		}
		camera := Camera2D{}
		camera.SetZoom(10)
		draw := func(channel int) {
			t.Helper()
			Renderer.BeginScene(camera, mgl32.Vec3{1, 1, 1}, 1)
			Renderer.PushItem(&m)
			if channel < 0 && len(Renderer.(*renderer).renderBuffer) != 0 {
				t.Fatal("off-screen layers submitted")
			}
			Renderer.render(d)
			if channel < 0 {
				return
			}
			for _, x := range []int{20, 45, 50, 95} {
				var p [4]byte
				gl.ReadPixels(int32(x*d.width/100), int32(d.height*3/4), 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&p[0]))
				if p[channel] < 150 || p[(channel+1)%3] != 0 || p[(channel+2)%3] != 0 {
					t.Fatalf("visit %d: expected channel %d at %d, got %v", visit, channel, x, p)
				}
			}
		}
		cover := func(visible bool) {
			t.Helper()
			if err := m.SetLayerVisible("cover", visible); err != nil {
				t.Fatal(err)
			}
		}
		const red, green, blue = 0, 1, 2
		draw(green)
		live := len(gpuCleanup)
		camera.SetPos(100, 0)
		m.Update(24*time.Hour + 10*time.Millisecond)
		draw(-1)
		cover(true)
		draw(-1)
		camera.SetPos(0, 0)
		for range 3 {
			draw(blue)
			cover(false)
			draw(green)
			cover(true)
		}
		m.Update(10 * time.Millisecond)
		draw(red)
		if len(gpuCleanup) != live {
			t.Fatal("toggling layers changed GPU resource count")
		}
		m.Close()
		a.Unload()
		if len(gpuCleanup) != baseline {
			t.Fatal("room exit leaked GPU resources")
		}
	}
}

func TestCleanupGPU(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL")
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("created game with an invalid UI skin")
			}
		}()
		// Missing UI files use embedded defaults. A corrupt override must fail.
		CreateGameFS(100, 100, fstest.MapFS{
			"res/ui9slice.png": {Data: []byte("invalid PNG")},
		})
	}()
	if Renderer != nil || Input != nil || UI != nil || len(gpuCleanup) != 0 {
		t.Fatal("partial initialization leaked state")
	}
	g := CreateGameFS(100, 100, os.DirFS(".."))
	defer g.Close()
	img, err := g.SceneAssets.Image("res/man.png")
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range []int{16, 24, 32} {
		UI.Begin()
		var value string
		UI.TextInput("", 0, 0, 4, size, &value)
		if !Input.fields[len(Input.fields)-1].contains(mgl32.Vec2{1, 1}) {
			t.Fatal("empty field has no hit area")
		}
		atlas := UI.font.atlas[size]
		atlas.Use()
		pixels := make([]byte, int(atlas.width*atlas.height)*4)
		gl.GetTexImage(gl.TEXTURE_2D, 0, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pixels))
		for _, ch := range " Ag/0?@_p~éßÿ" {
			cell := UI.font.glyphs[size][ch]
			ink := false
			for y := cell.y; y < cell.y+cell.height; y++ {
				for x := cell.x; x < cell.x+cell.width; x++ {
					if pixels[(y*int(atlas.width)+x)*4+3] != 0 {
						ink = true
					}
				}
			}
			if ink != (ch != ' ') {
				t.Fatalf("incorrect ink for %q at %d", ch, size)
			}
		}
		const sample = "Größe — 界 100€"
		fresh, err := decodeFont(readTestFile(t, "../res/ProggyClean.ttf"))
		if err != nil {
			t.Fatal(err)
		}
		if got, want := UI.font.Measure(sample, size), fresh.Measure(sample, size); got != want {
			t.Fatalf("size %d measures %v with an atlas, %v without", size, got, want)
		}
		if got := UI.font.renderItem(0, 0, size, sample).size; got != mgl32.Vec2(UI.font.Measure(sample, size)) {
			t.Fatalf("size %d draws %v, measures %v", size, got, UI.font.Measure(sample, size))
		}
		UI.End()
	}
	blank := newBlankImage(1, 1)
	if err := g.RunE(); err == nil {
		t.Fatal("missing scene accepted")
	}
	if img.gpuID() != 0 || blank.gpuID() != 0 || g.SceneAssets.Len() != 0 || len(gpuCleanup) != 0 || Renderer != nil || ScreenW != 0 {
		t.Fatal("retained image or game state after shutdown")
	}
}
