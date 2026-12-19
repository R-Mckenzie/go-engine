package lightinspect_test

import (
	"github.com/R-Mckenzie/go-engine/engine"
	"github.com/R-Mckenzie/go-engine/engine/lightinspect"
)

func ExampleOpen() {
	scene := engine.NewScene2D(func(s *engine.Scene2D) error {
		s.Environment = engine.Dusk()
		lamp := s.Light(engine.Lantern()).At(160, 120)
		lightinspect.Open(s, lamp)
		return nil
	})
	_ = scene
}
