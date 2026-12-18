package main

import (
	"fmt"
	"math"
	"time"

	"github.com/R-Mckenzie/go-engine/engine"
	"github.com/go-gl/mathgl/mgl32"
)

func (s *testScene) factories() engine.ObjectFactories {
	makeGuard := func(o engine.MapObject) (engine.Entity, error) {
		art := "res/guard"
		size := float32(56)
		if o.Class == "Warden" {
			art = "res/warden"
			size = 88
		}
		texture, err := s.game.Assets.Texture(art + ".png")
		if err != nil {
			return nil, err
		}
		normal, err := s.game.Assets.Texture(art + "_n.png")
		if err != nil {
			return nil, err
		}
		g := &guard{player: &s.p, spawn: o, sprite: engine.NewSprite(size, size, float32(o.X), float32(o.Y), 10, texture, &normal)}
		g.reset()
		if g.boss() {
			s.warden = g
		}
		return g, nil
	}
	return engine.ObjectFactories{
		"Guard": makeGuard, "Warden": makeGuard,
		"Torch": func(o engine.MapObject) (engine.Entity, error) { return &torch{x: float32(o.X), y: float32(o.Y)}, nil },
		"Pickup": func(o engine.MapObject) (engine.Entity, error) {
			if o.Width <= 0 || o.Height <= 0 {
				return nil, fmt.Errorf("pickup requires a rectangle")
			}
			if o.Name == "" {
				return nil, fmt.Errorf("pickup requires a name")
			}
			texture, err := s.game.Assets.Texture(o.Properties.GetString("texture"))
			if err != nil {
				return nil, err
			}
			sprite := engine.NewSprite(float32(o.Width), float32(o.Height), float32(o.X), float32(o.Y), 10, texture, nil)
			sprite.SetEmission(&texture, 0.55)
			return &pickup{name: o.Name, inventory: s.inventory, player: &s.p, sprite: sprite}, nil
		},
		"Door": func(o engine.MapObject) (engine.Entity, error) {
			if o.Width <= 0 || o.Height <= 0 {
				return nil, fmt.Errorf("door requires a rectangle")
			}
			target := o.Properties.GetString("target")
			if _, ok := s.rooms[target]; !ok {
				return nil, fmt.Errorf("unknown room %q", target)
			}
			art := "res/door"
			if target == "sanctum" || o.Properties.GetString("unlock") == "clear" {
				art = "res/vault_door"
			}
			var sprite engine.Sprite
			if s.game != nil {
				texture, err := s.game.Assets.Texture(art + ".png")
				if err != nil {
					return nil, err
				}
				normal, err := s.game.Assets.Texture(art + "_n.png")
				if err != nil {
					return nil, err
				}
				sprite = engine.NewSprite(float32(o.Width), float32(o.Height), float32(o.X)+float32(o.Width)/2, float32(o.Y)+float32(o.Height)/2, 5, texture, &normal)
			}
			d := &door{sprite: sprite, clearRoom: o.Properties.GetString("unlock") == "clear", requires: o.Properties.GetString("requires"), room: s, target: target, trigger: engine.Trigger{Bounds: o.Bounds(), Mask: playerLayer}}
			s.doors = append(s.doors, d)
			return d, nil
		},
	}
}

type door struct {
	sprite    engine.Sprite
	clearRoom bool
	requires  string
	room      *testScene
	target    string
	trigger   engine.Trigger
}

func (d *door) near() bool { return d.trigger.Check(d.room.p.motion).Inside }

func (d *door) locked() bool {
	if d.clearRoom {
		for _, e := range d.room.entities {
			if g, ok := e.(*guard); ok && g.hp > 0 {
				return true
			}
		}
	}
	return d.requires != "" && !d.room.inventory[d.requires]
}

func (d *door) use() {
	if d.near() && !d.locked() && d.room.p.health.hp > 0 && !d.room.won() {
		d.room.game.SetScene(d.room.rooms[d.target])
	}
}

func (d *door) Update(time.Duration) {
	if engine.Input.ActionOnce("clickDoor") {
		point := d.room.camera.ScreenToWorld(engine.Input.MousePosition())
		if d.trigger.Bounds.Contains(point.X(), point.Y()) {
			d.use()
		}
	} else if engine.Input.ActionOnce("interact") {
		d.use()
	}
}

func (d *door) DrawDebug(overlay *engine.DebugOverlay) { overlay.Trigger(d.trigger) }

func (d *door) Draw() {
	engine.Renderer.PushItem(d.sprite)
	x, y := d.trigger.Bounds.Center()
	engine.Renderer.PushLight(engine.NewLight(float32(x), float32(y), 50, 0, 1, 0.6, f1, f2, f3, 2))
}

func (d *door) prompt(view engine.Camera2D) {
	wx, wy := d.trigger.Bounds.Center()
	pos := view.WorldToScreen(mgl32.Vec2{float32(wx), float32(wy)})
	sx, sy := pos.X(), pos.Y()
	if !d.near() {
		if sx >= 0 && sx <= width && sy >= 0 && sy <= height {
			sx = max(62, min(width-62, sx))
			sy = max(92, min(height-28, sy))
			frame(sx-54, sy-17, 108, 34)
			engine.UI.CenterLabel(d.target, sx, sy, 22, ivory)
		}
		return
	}
	sx = max(104, min(width-104, sx))
	y := sy - 90
	if y < 82 {
		y = sy + 46
	}
	y = max(82, min(height-56, y))
	frame(sx-96, y, 192, 44)
	if d.locked() {
		label := "Need " + d.requires
		if d.clearRoom {
			label = "Defeat guards"
		}
		engine.UI.CenterLabel(label, sx, y+22, 22, gold)
		return
	}
	hover, clicked := engine.UI.Region(sx-96, y, 192, 44)
	tint := mint
	if hover {
		tint = ivory
	}
	engine.UI.CenterLabel("E   Enter", sx, y+22, 24, tint)
	if clicked {
		d.use()
	}
}

type torch struct {
	x, y    float32
	elapsed time.Duration
}

func (t *torch) Update(dt time.Duration) { t.elapsed += dt }
func (t *torch) Draw() {
	phase := float64(t.x)*0.037 + float64(t.y)*0.071
	seconds := t.elapsed.Seconds()
	power := float32(2 + 0.18*math.Sin(13*seconds+phase) + 0.09*math.Sin(29*seconds+2*phase) + 0.05*math.Sin(47*seconds+phase))
	engine.Renderer.PushLight(engine.NewLight(t.x, t.y, 42, 1, 0.55, 0.16, 0.3, 0.3, 0.3, power))
}
