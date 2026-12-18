package engine

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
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
