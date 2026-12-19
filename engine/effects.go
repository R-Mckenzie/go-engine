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
	if !finite(pixels) || pixels <= 0 || duration <= 0 {
		return
	}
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
	count = min(count, MaxSparks-s.Len())
	for i := range count {
		s.add(origin, i, 2*math.Pi*float64(i)/float64(count))
	}
}

func (s *Sparks) add(origin mgl32.Vec2, i int, angle float64) {
	y, x := math.Sincos(angle)
	speed := float32(110 + 37*(i%4))
	s.live = append(s.live, spark{
		position: origin,
		velocity: mgl32.Vec2{float32(x) * speed, float32(y)*speed - 60},
		size:     Tween{From: 6, Duration: time.Duration(240+35*(i%5)) * time.Millisecond},
	})
}

func (s *Sparks) Update(dt time.Duration) { s.advanceParticles(dt, 520) }

func (s *Sparks) advanceParticles(dt time.Duration, gravity float32) {
	if dt <= 0 {
		return
	}
	seconds := float32(dt.Seconds())
	live := s.live[:0]
	for _, p := range s.live {
		p.size.Update(dt)
		if p.size.Done() {
			continue
		}
		p.velocity[1] += gravity * seconds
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
	b.reusable = true
	b.vertices = b.vertices[:0]
	b.elements = b.elements[:0]
	b.transform = NewTransform(0, 0, 8)
	b.colour = colour
	screen := viewport{right: ScreenW, bottom: ScreenH}
	for _, p := range s.live {
		at := camera.WorldToScreen(p.position)
		size := p.size.Value() * camera.Zoom()
		if screen.intersects(at.X()-size/2, at.Y()-size/2, at.X()+size/2, at.Y()+size/2) {
			appendRect(b, at.X()-size/2, at.Y()-size/2, size, size)
		}
	}
	if len(b.elements) > 0 {
		Renderer.PushUI(*b)
	}
}

// Cancel holds the current value until the next tween replaces it.
func (t *Tween) Cancel() { *t = Tween{To: t.Value()} }

// Cancel removes all camera displacement immediately.
func (s *CameraShake) Cancel() { *s = CameraShake{} }

// MaxSparks limits each particle batch, including each sprite's emitter.
// Excess births are dropped without creating a backlog.
const MaxSparks = 256

// Len reports the live particle count.
func (s *Sparks) Len() int { return len(s.live) }

// Cancel clears the batch while retaining its reusable storage.
func (s *Sparks) Cancel() { s.live = s.live[:0] }

type spriteEffects struct {
	transparency, flash Tween
	particles           *emitter
}

type emitter struct {
	Sparks
	rate     int
	fraction time.Duration
	next     int
	rising   bool
}

// FadeTo replaces the current fade from the displayed opacity. Zero hides
// the sprite, one makes it opaque. Nonpositive durations apply immediately.
func (m *ManagedSprite) FadeTo(opacity float32, duration time.Duration) {
	if math.IsNaN(float64(opacity)) {
		return
	}
	m.transparency = Tween{From: m.transparency.Value(), To: 1 - min(max(opacity, 0), 1), Duration: duration}
}

// Opacity returns the multiplier on the texture's alpha.
func (m *ManagedSprite) Opacity() float32 { return 1 - m.transparency.Value() }

// CancelFade freezes opacity at the current value.
func (m *ManagedSprite) CancelFade() { m.transparency.Cancel() }

// Flash restarts a white hit flash that fades back to the lit sprite.
// Pass zero to cancel immediately.
func (m *ManagedSprite) Flash(duration time.Duration) {
	m.flash = Tween{From: 1, Duration: duration}
}

func (m *ManagedSprite) emitter() *emitter {
	if m.particles == nil {
		m.particles = &emitter{}
	}
	return m.particles
}

var defaultSparkColour = Color{1, 0.81, 0.26, 1}

// Burst releases sparks at the current sprite centre using SparkColour (gold by default).
// Scene2D draws them behind the HUD. Caller-owned sprites use DrawSparks in a UI pass.
func (m *ManagedSprite) Burst(count int) { m.emitter().Burst(m.position, count) }

// BurstColour sets SparkColour and releases sparks at the current sprite centre.
func (m *ManagedSprite) BurstColour(count int, colour Color) {
	m.SparkColour = colour
	m.Burst(count)
}

// Emit replaces the continuous rate in sparks per second, capped at MaxSparks.
// Zero stops new births and lets existing sparks finish.
func (m *ManagedSprite) Emit(rate int) {
	e := m.emitter()
	e.rate = min(max(rate, 0), MaxSparks)
	if e.rate == 0 {
		e.fraction = 0
	}
}

// CancelSparks stops emission and removes all live particles.
func (m *ManagedSprite) CancelSparks() { m.particles = nil }

// DrawSparks draws particles for a caller-owned sprite before HUD text.
func (m *ManagedSprite) DrawSparks(camera Camera2D) {
	if m.particles != nil {
		colour := m.SparkColour
		if colour == (Color{}) {
			colour = defaultSparkColour
		}
		m.particles.Draw(camera, colour)
	}
}

func (m *ManagedSprite) updateEffects(dt time.Duration) {
	m.flash.Update(dt)
	m.transparency.Update(dt)
	m.particles.advance(dt, m.position)
}

func (e *emitter) advance(dt time.Duration, position mgl32.Vec2) {
	if e == nil || dt <= 0 {
		return
	}
	if e.rising {
		e.advanceParticles(dt, -40)
	} else {
		e.Update(dt)
	}
	e.fraction += min(dt, time.Second) * time.Duration(e.rate)
	count := int(e.fraction / time.Second)
	e.fraction %= time.Second
	for range min(count, MaxSparks-e.Len()) {
		e.add(position, e.next, float64(e.next)*2.39996323)
		if e.rising {
			p := &e.live[len(e.live)-1]
			p.velocity = mgl32.Vec2{p.velocity.X() * 0.08, -36 - float32(e.next%5)*6}
			p.size = Tween{From: 3, Duration: 500 * time.Millisecond}
		}
		e.next++
	}
}

// TransitionTo replaces the current transition from the displayed ambient
// colour and exposure. A nonpositive duration sets the environment now.
func (s *Scene2D) TransitionTo(target Environment, duration time.Duration) {
	s.transition = Tween{To: 1, Duration: duration}
	s.from, s.to = s.Environment, target
	if duration <= 0 {
		s.Environment = target
	}
}

// CancelTransition leaves the current environment in place.
func (s *Scene2D) CancelTransition() { s.transition.Cancel() }

func (s *Scene2D) updateEnvironment(dt time.Duration) {
	if s.transition.Done() {
		return
	}
	s.transition.Update(dt)
	if s.transition.Done() {
		s.Environment = s.to
		return
	}
	f := s.transition.Value()
	s.Environment.Ambient = s.from.Ambient.Mul(1 - f).Add(s.to.Ambient.Mul(f))
	s.Environment.Exposure = s.from.Exposure*(1-f) + s.to.Exposure*f
}
