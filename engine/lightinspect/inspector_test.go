package lightinspect

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/R-Mckenzie/go-engine/engine"
)

func TestLightInspector(t *testing.T) {
	s := engine.NewScene2D(nil)
	s.Environment = engine.Dusk()
	lamp := s.Light(engine.Lantern())
	lamp.Offset(12, -8)
	i := Open(s, lamp)
	if !strings.Contains(i.Snippet(), "lamp.Offset(12, -8)") {
		t.Fatal("inspector lost the configured offset")
	}
	if i.Hidden() {
		t.Fatal("inspector should start visible")
	}
	i.SetHidden(true)
	if !i.Hidden() {
		t.Fatal("SetHidden(true) did not hide inspector")
	}
	i.SetHidden(false)
	if i.Hidden() {
		t.Fatal("SetHidden(false) did not show inspector")
	}
	original := i.Snippet()
	rows := i.controls()
	lamp.Offset(34, 12)
	i.adjust(rows[0], 1)
	if x, y := lamp.OffsetXY(); x != 34 || y != 12 {
		t.Fatal("unrelated edit overwrote offset")
	}
	i.adjust(rows[7], 1)
	s.Environment.Ambient = [3]float32{.25, .5, .125}
	if got := i.Snippet(); !strings.Contains(got, "[3]float32{0.25, 0.5, 0.125}") || !strings.Contains(got, "lamp.Offset(36, 12)") {
		t.Fatal(got)
	}
	i.Reset()
	press := func(key int) { i.input(func(k int) bool { return k == key }) }
	press(engine.KeyTab)
	press(engine.KeyEqual)
	press(engine.KeyF2)
	press(engine.KeyMinus)
	press(engine.KeySpace)
	if lamp.Intensity != 1.05 || s.Environment != engine.Neutral() || !i.Hidden() {
		t.Fatal("hidden inspector should ignore edits but keep Space active")
	}
	press(engine.KeyF2)
	press(engine.KeyR)
	if i.Snippet() != original {
		t.Fatal("keyboard reset failed")
	}
	for _, c := range i.controls() {
		i.adjust(c, 10000)
		if c.ticks() != c.high {
			t.Errorf("%s exceeded upper limit", c.name)
		}
		i.adjust(c, -10000)
		if c.ticks() != c.low {
			t.Errorf("%s exceeded lower limit", c.name)
		}
		i.Reset()
	}
	i.adjust(i.controls()[9], 1)
	i.toggleAmbient()
	if s.Environment.Ambient != engine.Neutral().Ambient || s.Environment.Exposure != 2.1 {
		t.Fatal("ambient switch lost exposure")
	}
	i.Reset()
	if i.Snippet() != original || lamp.PointLight != engine.Lantern() || s.Environment != engine.Dusk() {
		t.Fatal("reset failed")
	}
}

// Compile the exported statements in a fresh process and compare the same
// fixed tick with the inspector hidden. This also checks attachment and offset.
func TestInspectorGPU(t *testing.T) {
	if os.Getenv("GO_ENGINE_DEMO") != "1" {
		t.Skip("requires OpenGL and Go toolchain")
	}
	game := engine.CreateGameFS(960, 640, os.DirFS("../.."))
	var snippet string
	game.SetScene(engine.NewScene2D(func(s *engine.Scene2D) error {
		if err := s.LoadMap("res/test.tmx"); err != nil {
			return err
		}
		hero, err := s.LoadCharacter("res/hero.json")
		if err != nil {
			return err
		}
		hero.At(240, 180)
		s.Environment = engine.Dusk()
		lamp := s.Light(engine.Lantern())
		lamp.AttachTo(hero.Sprite)
		lamp.Offset(12, -8)
		i := Open(s, lamp)
		i.SetHidden(true)
		for _, c := range i.controls() {
			dir := 1
			if c.name == "Red" {
				dir = -1
			}
			i.adjust(c, dir)
		}
		snippet = i.Snippet()
		return nil
	}))
	img, err := game.RunSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	source := `package main
import (
 "crypto/sha256"
 "fmt"
 "os"
 "runtime"
 "github.com/R-Mckenzie/go-engine/engine"
)
func init(){runtime.LockOSThread()}
func main(){
 game:=engine.CreateGameFS(960,640,os.DirFS("../.."))
 game.SetScene(engine.NewScene2D(func(s *engine.Scene2D)error{
 if err:=s.LoadMap("res/test.tmx");err!=nil{return err}
 hero,err:=s.LoadCharacter("res/hero.json")
 if err!=nil{return err}
 hero.At(240,180)
` + snippet + `
 return nil
 }))
 img,err:=game.RunSnapshot()
 if err!=nil{panic(err)}
 fmt.Printf("%x",sha256.Sum256(img.Pix))
}
`
	path := filepath.Join(t.TempDir(), "preview.go")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("go", "run", path).CombinedOutput()
	if err != nil || !strings.HasSuffix(string(out), fmt.Sprintf("%x", sha256.Sum256(img.Pix))) {
		t.Fatalf("export did not reproduce the preview: %v\n%s\n%s", err, out, snippet)
	}
}
