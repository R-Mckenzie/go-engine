package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/lafriks/go-tiled"
)

type layerRecorder struct {
	sceneRecorder
	light  Light
	sparks renderItem
}

func (r *layerRecorder) PushLight(l Light)      { r.light = l }
func (r *layerRecorder) PushUI(item renderItem) { r.sparks = item }

func TestSpawnLayer(t *testing.T) {
	file := filepath.Join(t.TempDir(), "room.tmx")
	const room = `<map orientation="orthogonal" width="8" height="8" tilewidth="16" tileheight="16">
 <objectgroup name="Effects" offsetx="5">
 <object id="1" class="Light" x="15" y="30"><properties>
 <property name="color" type="color" value="#ff102030"/>
 <property name="radius" type="float" value="80"/>
 </properties></object>
 <object id="2" class="Emitter" x="15" y="30"><properties>
 <property name="rate" type="int" value="20"/>
 <property name="color" type="color" value="#80ff0000"/>
 </properties></object>
 <object id="3" class="Sprite" x="10" y="25" width="10" height="10"><properties>
 <property name="image" type="file" value="../art/fire.png"/>
 <property name="scale" type="float" value="2"/>
 </properties></object>
 </objectgroup></map>`
	if err := os.WriteFile(file, []byte(room), 0600); err != nil {
		t.Fatal(err)
	}
	objects, err := LoadMapObjects(file, 1)
	if err != nil {
		t.Fatal(err)
	}
	a := NewAssets(fstest.MapFS{})
	a.images["art/fire.png"] = Image{id: 1, width: 8, height: 8}
	s := NewScene2D(nil)
	if err := s.enter(a); err != nil {
		t.Fatal(err)
	}
	defer s.Exit()
	if s.SpawnLayer("Effects", nil) == nil {
		t.Fatal("accepted missing map")
	}
	s.Map = &Tilemap{mapPath: "maps/room.tmx", Objects: objects}
	if err := s.SpawnLayer("Effects", nil); err != nil {
		t.Fatal(err)
	}
	if s.World.Len() != 3 {
		t.Fatal(s.World.Len())
	}
	m := s.World.entities[2].entity.(*ManagedSprite)
	if m.Scale != 2 || m.Layer != 10 || m.Position() != (mgl32.Vec2{20, 30}) {
		t.Fatal("incorrect sprite placement")
	}
	m.Remove()
	if s.World.Len() != 2 {
		t.Fatal("sprite not attached to world")
	}
	oldRenderer, oldUI := Renderer, UI
	defer func() { Renderer, UI = oldRenderer, oldUI }()
	r := &layerRecorder{}
	Renderer, UI = r, &UIContext{}
	s.Update(50 * time.Millisecond)
	s.Draw()
	if r.light.position != (mgl32.Vec3{20, 30, Lantern().Height}) || r.light.radius != 80 || r.light.Colour != Hex(0x102030).Vec4(1) {
		t.Fatal(r.light)
	}
	if len(r.sparks.elements) != 6 || r.sparks.colour != (mgl32.Vec4{1, 0, 0, 128.0 / 255}) {
		t.Fatal("expected one translucent red spark")
	}
}

func TestSpawnLayerValidation(t *testing.T) {
	s := NewScene2D(nil)
	s.assets = NewAssets(fstest.MapFS{})
	s.Map = &Tilemap{mapPath: "room.tmx"}
	for _, tc := range []struct{ class, key, value string }{
		{"Light", "radius", "NaN"}, {"Light", "height", "0"}, {"Light", "intensity", "-1"}, {"Light", "flicker", "1.2"}, {"Light", "colour", "#abcdef"},
		{"Emitter", "rate", "257"}, {"Emitter", "color", "#xyz"},
		{"Sprite", "scale", "Inf"}, {"Sprite", "image", "../outside.png"}, {"Sprite", "image", "missing.png"}, {"Sprite", "image", ""},
	} {
		s.Map.Objects = MapObjects{{Layer: "FX", Class: "Light"}, {Layer: "FX", Class: tc.class, ID: 42, Properties: tiled.Properties{&tiled.Property{Name: tc.key, Value: tc.value}}}}
		err := s.SpawnLayer("FX", nil)
		if err == nil || !strings.Contains(err.Error(), `layer "FX" object 42`) || !strings.Contains(err.Error(), `property "`+tc.key+`"`) || s.World.Len() != 0 {
			t.Errorf("%+v: err=%v world=%d", tc, err, s.World.Len())
		}
	}
}

func TestSpawnLayerOverrides(t *testing.T) {
	s := NewScene2D(nil)
	s.Map = &Tilemap{Objects: MapObjects{{Layer: "FX", Class: "Light"}, {Layer: "Other", Class: "Unknown"}, {Layer: "FX", Class: "Spawn"}}}
	custom := &World{}
	factories := ObjectFactories{"Light": func(MapObject) (Entity, error) { return custom, nil }}
	if err := s.SpawnLayer("FX", factories); err != nil {
		t.Fatal(err)
	}
	if len(factories) != 1 || s.World.Len() != 1 || s.World.entities[0].entity != custom {
		t.Fatal("custom factory not preserved")
	}
}
