package dungeon

import (
	"fmt"

	"github.com/R-Mckenzie/go-engine/engine"
)

func (s *room) factories() engine.ObjectFactories {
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
		g := &guard{player: &s.player, spawn: o, sprite: engine.NewSprite(size, size, float32(o.X), float32(o.Y), 10, texture, &normal)}
		g.reset()
		if g.boss() {
			s.warden = g
		}
		return g, nil
	}
	return engine.ObjectFactories{
		"Guard": makeGuard, "Warden": makeGuard,
		"Torch": func(o engine.MapObject) (engine.Entity, error) {
			s.fire = s.torch.Sound
			return s.torch.Factory(o)
		},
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
			return &pickup{name: o.Name, inventory: s.inventory, player: &s.player, sprite: sprite}, nil
		},
		"Door": func(o engine.MapObject) (engine.Entity, error) {
			if o.Width <= 0 || o.Height <= 0 {
				return nil, fmt.Errorf("door requires a rectangle")
			}
			target := o.Properties.GetString("target")
			destination := s.rooms[target]
			if destination == nil {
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
			d := &door{
				sprite:    sprite,
				room:      s,
				target:    destination,
				clearRoom: o.Properties.GetString("unlock") == "clear",
				requires:  o.Properties.GetString("requires"),
				trigger:   engine.Trigger{Bounds: o.Bounds(), Mask: playerLayer},
			}
			s.doors = append(s.doors, d)
			return d, nil
		},
	}
}
