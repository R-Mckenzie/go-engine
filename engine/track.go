package engine

import (
	"fmt"
	"io/fs"
	"log"
	"path"
	"strings"
	"time"

	"github.com/faiface/beep"
	"github.com/faiface/beep/speaker"
)

// Track streams the stems of one piece of music in step and loops them
// together. Each stem has its own volume, so layers can come and go without
// losing the beat. MusicVolume applies to all of them.
type Track struct {
	files  fs.FS
	names  []string
	rate   beep.SampleRate
	length int       // In samples, the same for every stem.
	levels []float64 // Where each stem's volume is, or is heading.
	voice  *trackVoice
}

// Tracks with a voice, for ClearSounds. Protected by the speaker lock.
var playingTracks = make(map[*Track]bool)

// openTrack checks that the stems can loop together. Play opens them again.
func openTrack(files fs.FS, names []string) (*Track, error) {
	if len(names) == 0 {
		return nil, fmt.Errorf("a track needs at least one stem")
	}
	t := &Track{files: files, names: names, levels: make([]float64, len(names))}
	for i, name := range names {
		stream, format, err := openMusic(files, name)
		if err != nil {
			return nil, fmt.Errorf("load %q: %w", name, err)
		}
		length := stream.Len()
		stream.Close()
		if i == 0 {
			t.rate, t.length = format.SampleRate, length
		} else if format.SampleRate != t.rate {
			return nil, fmt.Errorf("stem %q is %d Hz, but %q is %d Hz", name, format.SampleRate, names[0], t.rate)
		} else if length != t.length {
			return nil, fmt.Errorf("stem %q is %d samples long, but %q is %d", name, length, names[0], t.length)
		}
		t.levels[i] = 1
	}
	return t, nil
}

// Play fades the track to a linear gain, starting it if it isn't playing. A
// track that is paused or fading out carries on from where it is.
func (t *Track) Play(volume float64, fade time.Duration) error {
	audioControl.Lock()
	defer audioControl.Unlock()

	speaker.Lock()
	if t.voice != nil {
		t.voice.resume(volume, fade)
		speaker.Unlock()
		return nil
	}
	speaker.Unlock()

	if len(t.names) == 0 {
		return fmt.Errorf("track unloaded")
	}
	v, err := t.newVoice()
	if err != nil {
		return err
	}
	if err := openSpeaker(); err != nil {
		v.close()
		return err
	}
	v.resume(volume, fade)
	speaker.Lock()
	t.voice = v
	playingTracks[t] = true
	speaker.Unlock()
	speaker.Play(atOutputRate(t.rate, v))
	return nil
}

// Stop fades the track out and rewinds it. With no fade it stops at once.
func (t *Track) Stop(fade time.Duration) {
	audioControl.Lock()
	defer audioControl.Unlock()
	speaker.Lock()
	defer speaker.Unlock()

	v := t.voice
	if v == nil {
		return
	}
	if fade <= 0 || v.paused {
		v.close()
		return
	}
	v.stopping = true
	v.level.to(0, t.rate.N(fade))
}

// Pause holds the track where it is until the next Play.
func (t *Track) Pause() {
	speaker.Lock()
	defer speaker.Unlock()
	if t.voice != nil {
		t.voice.paused = true
	}
}

// SetStem fades one stem to a linear gain. Stems start at 1. The gain is kept
// while the track is stopped.
func (t *Track) SetStem(i int, volume float64, fade time.Duration) {
	speaker.Lock()
	defer speaker.Unlock()
	t.levels[i] = clampGain(volume)
	if t.voice != nil {
		t.voice.stems[i].level.to(t.levels[i], t.rate.N(fade))
	}
}

// Stem returns the gain that a stem is at, or is fading to.
func (t *Track) Stem(i int) float64 {
	speaker.Lock()
	defer speaker.Unlock()
	return t.levels[i]
}

// Stems returns the number of stems.
func (t *Track) Stems() int { return len(t.names) }

func (t *Track) release() {
	t.Stop(0)
	t.names = nil
}

// fader moves a gain to its target in a straight line.
type fader struct{ gain, target, step float64 }

func (f *fader) to(target float64, samples int) {
	f.target = target
	if samples <= 0 {
		f.gain = target
		return
	}
	f.step = (target - f.gain) / float64(samples)
}

func (f *fader) next() float64 {
	if f.gain != f.target {
		f.gain += f.step
		if (f.step >= 0) == (f.gain >= f.target) {
			f.gain = f.target
		}
	}
	return f.gain
}

type stem struct {
	source beep.StreamSeekCloser
	scale  float64
	level  fader
	failed bool
}

// trackVoice is one playback of a track. The speaker lock protects it.
type trackVoice struct {
	track    *Track
	stems    []*stem
	pos      int
	level    fader
	paused   bool
	stopping bool
	closed   bool
	buf      [512][2]float64
}

func (t *Track) newVoice() (*trackVoice, error) {
	v := &trackVoice{track: t}
	for i, name := range t.names {
		source, format, err := openMusic(t.files, name)
		if err != nil {
			v.close()
			return nil, fmt.Errorf("load %q: %w", name, err)
		}
		scale := 1.0
		if strings.ToLower(path.Ext(name)) == ".wav" && format.Precision > 1 {
			scale = 2 // Beep decodes these at half volume, unlike other formats.
		}
		v.stems = append(v.stems, &stem{source: source, scale: scale, level: fader{gain: t.levels[i], target: t.levels[i]}})
	}
	return v, nil
}

func (v *trackVoice) resume(volume float64, fade time.Duration) {
	v.paused, v.stopping = false, false
	v.level.to(clampGain(volume), v.track.rate.N(fade))
}

func (v *trackVoice) close() {
	v.closed = true
	for _, s := range v.stems {
		s.source.Close()
	}
	if v.track.voice == v {
		v.track.voice = nil
		delete(playingTracks, v.track)
	}
}

func (v *trackVoice) Err() error { return nil }

func (v *trackVoice) Stream(samples [][2]float64) (int, bool) {
	if v.closed {
		return 0, false
	}
	clear(samples)
	if v.paused {
		return len(samples), true
	}
	for rest := samples; len(rest) > 0; {
		n := min(len(rest), len(v.buf), v.track.length-v.pos)
		for i, s := range v.stems {
			s.mix(rest[:n], v.buf[:n], v.track.names[i])
		}
		rest = rest[n:]
		if v.pos += n; v.pos == v.track.length {
			v.rewind()
		}
	}
	// The speaker holds its lock throughout Stream.
	master := float64(MusicVolume.percent) / 100
	for i := range samples {
		gain := v.level.next() * master
		samples[i][0] *= gain
		samples[i][1] *= gain
	}
	if v.stopping && v.level.gain == 0 {
		v.close()
	}
	return len(samples), true
}

func (v *trackVoice) rewind() {
	v.pos = 0
	for i, s := range v.stems {
		if err := s.source.Seek(0); err != nil {
			s.fail(v.track.names[i], err)
		}
	}
}

// mix adds the stem's next samples to out. A stem that runs short is silent
// until the loop comes round, so it can't slip out of step.
func (s *stem) mix(out, buf [][2]float64, name string) {
	got := 0
	for got < len(buf) && !s.failed {
		n, ok := s.source.Stream(buf[got:])
		got += n
		if err := s.source.Err(); err != nil {
			s.fail(name, err)
		}
		if !ok {
			break
		}
	}
	clear(buf[got:])
	for i := range out {
		gain := s.level.next() * s.scale
		out[i][0] += buf[i][0] * gain
		out[i][1] += buf[i][1] * gain
	}
}

func (s *stem) fail(name string, err error) {
	s.failed = true
	log.Printf("audio: stem %q: %v", name, err)
}
