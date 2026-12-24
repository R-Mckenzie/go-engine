package engine

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/lafriks/go-tiled"
)

func TestMapObjects(t *testing.T) {
	path := filepath.Join(t.TempDir(), "room.tmx")
	data := `<map orientation="orthogonal" width="10" height="10" tilewidth="16" tileheight="16">
 <group offsetx="3" offsety="-2">
  <objectgroup name="Gameplay" offsetx="0.5" offsety="6">
   <object id="1" name="entry" class="Spawn" x="10" y="10"><point/></object>
   <object id="2" type="Enemy" x="5" y="4" width="10" height="8">
    <properties>
     <property name="health" type="int" value="7"/>
     <property name="patrol" type="bool" value="true"/>
    </properties>
   </object>
  </objectgroup>
 </group>
 <objectgroup name="Notes"><object id="3" class="Note"/></objectgroup>
 </map>`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	objects, err := LoadMapObjects(path, 2)
	if err != nil {
		t.Fatal(err)
	}
	spawn, err := objects.SpawnPoint("entry")
	if err != nil || spawn.X != 27 || spawn.Y != 28 {
		t.Fatalf("spawn %+v: %v", spawn, err)
	}
	if _, err := objects.SpawnPoint("missing"); err == nil {
		t.Fatal("accepted missing spawn")
	}
	if _, err := append(objects, spawn).SpawnPoint("entry"); err == nil {
		t.Fatal("accepted duplicate spawn")
	}
	factories := ObjectFactories{"Enemy": func(o MapObject) (Entity, error) {
		if o.Bounds() != NewCollider(20, 16, 27, 24) || o.Properties.GetInt("health") != 7 || !o.Properties.GetBool("patrol") {
			t.Fatalf("wrong enemy %+v", o)
		}
		return &World{}, nil
	}}
	entities, err := factories.Build(objects, "Gameplay")
	if err != nil || len(entities) != 1 {
		t.Fatalf("got %d entities: %v", len(entities), err)
	}
}

func TestObjectFactoryErrors(t *testing.T) {
	objects := MapObjects{{ID: 42, Class: "Door", Layer: "Gameplay"}}
	factories := ObjectFactories{}
	if _, err := factories.Build(objects, "Gameplay"); err == nil {
		t.Fatal("unknown class ignored")
	}
	failure := errors.New("invalid destination")
	factories["Door"] = func(MapObject) (Entity, error) { return nil, failure }
	if _, err := factories.Build(objects, "Gameplay"); !errors.Is(err, failure) {
		t.Fatalf("constructor error lost: %v", err)
	}
}

func TestImageObjects(t *testing.T) {
	const sprites = `<tileset name="sprites" tilewidth="64" tileheight="32" tilecount="2" columns="0">
 <tile id="0"><image source="art/lamp.png" width="16" height="32"/></tile>
 <tile id="3" x="0" y="0" width="64" height="32"><image source="art/cable.png" width="256" height="32"/></tile>
</tileset>`
	load := func(cell, gid string) (*tiled.Map, error) {
		data := `<map orientation="orthogonal" width="1" height="1" tilewidth="16" tileheight="16">
 <tileset firstgid="1" name="atlas" tilewidth="16" tileheight="16" tilecount="4" columns="2"><image source="atlas.png" width="32" height="32"/></tileset>
 <tileset firstgid="5" source="sprites.tsx"/>
 <layer id="1" name="Floor" width="1" height="1"><data encoding="csv">` + cell + `</data></layer>
 <objectgroup name="Gameplay"><object id="1" gid="` + gid + `" x="10" y="50" width="64" height="32"/></objectgroup>
</map>`
		files := fstest.MapFS{"res/room.tmx": {Data: []byte(data)}, "res/sprites.tsx": {Data: []byte(sprites)}}
		return tiled.LoadFile("res/room.tmx", tiled.WithFileSystem(files))
	}

	for gid, want := range map[string]string{"1": "", "5": "res/art/lamp.png", "8": "res/art/cable.png"} {
		m, err := load("1", gid)
		if err != nil {
			t.Fatal(err)
		}
		if set, _, err := validateTilemap(m, 1); err != nil || set.Name != "atlas" {
			t.Fatalf("gid %s: atlas %v: %v", gid, set, err)
		}
		objects, err := mapObjects(m, 0.5)
		if err != nil {
			t.Fatal(err)
		}
		if o := objects[0]; o.Image != want || o.X != 21 || o.Y != 17 {
			t.Errorf("gid %s: got image %q at %d,%d, want %q at 21,17", gid, o.Image, o.X, o.Y, want)
		}
	}

	for name, gid := range map[string]string{"missing tile": "6", "flipped": "2147483653"} {
		m, err := load("1", gid)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := mapObjects(m, 1); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}

	m, err := load("5", "5")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := validateTilemap(m, 1); err == nil || !strings.Contains(err.Error(), "only be placed as objects") {
		t.Errorf("image tile in a tile layer: got %v", err)
	}
}
