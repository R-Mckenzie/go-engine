package engine

import (
	"math"
	"time"

	"github.com/go-gl/mathgl/mgl32"
)

// Tween interpolates a scalar with quadratic ease-out. The zero value is done.
type Tween struct {
	From, To float32
	Duration time.Duration
	elapsed  time.Duration
}

func (t *Tween) Update(dt time.Duration) {
	t.elapsed = min(t.Duration, t.elapsed+max(dt, 0))
}

func (t Tween) Done() bool { return t.elapsed >= t.Duration }

func (t Tween) Value() float32 {
	if t.Done() {
		return t.To
	}
	remaining := 1 - float32(t.elapsed)/float32(t.Duration)
	return t.To + (t.From-t.To)*remaining*remaining
}

// CameraShake applies a decaying displacement in logical screen pixels.
type CameraShake struct{ amplitude Tween }

func (s *CameraShake) Kick(pixels float32, duration time.Duration) {
	s.amplitude = Tween{From: max(pixels, s.amplitude.Value()), Duration: duration}
}

func (s *CameraShake) Update(dt time.Duration) { s.amplitude.Update(dt) }

func (s CameraShake) View(camera Camera2D) Camera2D {
	if s.amplitude.Done() {
		return camera
	}
	seconds := s.amplitude.elapsed.Seconds()
	amount := s.amplitude.Value() / camera.Zoom()
	camera.X += amount * float32(math.Cos(109*seconds))
	camera.Y += amount * float32(math.Sin(151*seconds))
	return camera
}

type spark struct {
	position, velocity mgl32.Vec2
	size               Tween
}

// Sparks batches world-space particles of one colour into a single UI draw.
type Sparks struct {
	live  []spark
	batch renderItem
}

func (s *Sparks) Burst(origin mgl32.Vec2, count int) {
	for i := 0; i < count; i++ {
		y, x := math.Sincos(2 * math.Pi * float64(i) / float64(count))
		speed := float32(110 + 37*(i%4))
		s.live = append(s.live, spark{
			position: origin,
			velocity: mgl32.Vec2{float32(x) * speed, float32(y)*speed - 60},
			size:     Tween{From: 6, Duration: time.Duration(240+35*(i%5)) * time.Millisecond},
		})
	}
}

func (s *Sparks) Update(dt time.Duration) {
	seconds := float32(dt.Seconds())
	live := s.live[:0]
	for _, p := range s.live {
		p.size.Update(dt)
		if p.size.Done() {
			continue
		}
		p.velocity[1] += 520 * seconds
		p.position = p.position.Add(p.velocity.Mul(seconds))
		live = append(live, p)
	}
	s.live = live
}

// Draw between UI.Begin and the HUD so particles stay behind text.
func (s *Sparks) Draw(camera Camera2D, colour mgl32.Vec4) {
	if len(s.live) == 0 {
		return
	}
	b := &s.batch
	b.vertices = b.vertices[:0]
	b.elements = b.elements[:0]
	b.transform = NewTransform(0, 0, 8)
	b.colour = colour
	for _, p := range s.live {
		at := camera.WorldToScreen(p.position)
		size := p.size.Value() * camera.Zoom()
		appendRect(b, at.X()-size/2, at.Y()-size/2, size, size)
	}
	Renderer.PushUI(*b)
}
