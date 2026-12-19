package engine

import (
	"log"
	"runtime"
	"slices"
	"time"
)

type frameProfile struct {
	warmup      int
	start, last time.Time
	before      runtime.MemStats
	times       []time.Duration
	calls       int
}

// RunFrameProfile runs one fixed update per frame for comparable workloads.
// It logs a summary after 30 warmup frames and 120 measured frames.
func (g *Game) RunFrameProfile() {
	g.RunFrameProfileWithCulling(true)
}

// RunFrameProfileWithCulling requires the built-in renderer and closes the game on return.
func (g *Game) RunFrameProfileWithCulling(enabled bool) {
	Renderer.(*renderer).disableCulling = !enabled
	if err := g.run(&frameProfile{warmup: 30, times: make([]time.Duration, 0, 120)}); err != nil {
		log.Print(err)
	}
}

func (p *frameProfile) record(calls int) bool {
	if p.warmup > 0 {
		p.warmup--
		if p.warmup == 0 {
			runtime.ReadMemStats(&p.before)
			p.start = time.Now()
			p.last = p.start
		}
		return false
	}
	now := time.Now()
	p.times = append(p.times, now.Sub(p.last))
	p.last = now
	p.calls += calls
	n := len(p.times)
	if n < cap(p.times) {
		return false
	}

	var after runtime.MemStats
	runtime.ReadMemStats(&after)
	slices.Sort(p.times)
	frames := float64(n)
	log.Printf("%d frames | mean %.3f ms | p95 %.3f ms | max %.3f ms | %.2f allocs/frame | %.1f bytes/frame | %.2f draws/frame",
		n, now.Sub(p.start).Seconds()*1000/frames, p.times[(95*n-1)/100].Seconds()*1000, p.times[n-1].Seconds()*1000,
		float64(after.Mallocs-p.before.Mallocs)/frames, float64(after.TotalAlloc-p.before.TotalAlloc)/frames, float64(p.calls)/frames)
	return true
}
