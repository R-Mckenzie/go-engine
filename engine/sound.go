package engine

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math"
	"os"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/faiface/beep"
	"github.com/faiface/beep/mp3"
	"github.com/faiface/beep/speaker"
	"github.com/faiface/beep/wav"
)

// VolumeLevel is a linear percentage shared by active and future voices.
type VolumeLevel struct{ percent int }

var MusicVolume = &VolumeLevel{100}
var EffectsVolume = &VolumeLevel{100}

func (v *VolumeLevel) Set(percent int) {
	speaker.Lock()
	v.percent = min(100, max(0, percent))
	speaker.Unlock()
}

func (v *VolumeLevel) Percent() int {
	speaker.Lock()
	defer speaker.Unlock()
	return v.percent
}

type voice struct {
	streamer beep.Streamer
	paused   bool
	volume   float64
	level    *VolumeLevel
}

func clampGain(volume float64) float64 {
	if math.IsNaN(volume) || math.IsInf(volume, 0) || volume <= 0 {
		return 0
	}
	return volume
}

func (v *voice) Stream(samples [][2]float64) (n int, ok bool) {
	if v.paused {
		clear(samples)
		return len(samples), true
	}
	n, ok = v.streamer.Stream(samples)
	gain := clampGain(v.volume)
	if v.level != nil {
		// The speaker holds its lock throughout Stream.
		gain *= float64(v.level.percent) / 100
	}
	for i := range samples[:n] {
		samples[i][0] *= gain
		samples[i][1] *= gain
	}
	return n, ok
}

func (v *voice) Err() error {
	return v.streamer.Err()
}

// Sound holds short clips in memory or opens a music stream on demand.
type Sound struct {
	buffer    *beep.Buffer
	rate      beep.SampleRate
	loopVoice *voice
	loop      *beep.Ctrl
	open      func() (beep.StreamSeekCloser, beep.Format, error)
	decoder   beep.StreamSeekCloser
}

func decodeAudio(name string, r io.ReadCloser) (beep.StreamSeekCloser, beep.Format, error) {
	switch strings.ToLower(path.Ext(name)) {
	case ".mp3":
		return mp3.Decode(r)
	case ".wav":
		return wav.Decode(r)
	case ".ogg":
		return decodeVorbis(r)
	default:
		return nil, beep.Format{}, fmt.Errorf("unsupported sound format %q", path.Ext(name))
	}
}

func openMusic(files fs.FS, name string) (beep.StreamSeekCloser, beep.Format, error) {
	file, err := files.Open(name)
	if err != nil {
		return nil, beep.Format{}, err
	}
	if _, ok := file.(io.Seeker); !ok {
		file.Close()
		return nil, beep.Format{}, fmt.Errorf("music %q requires a seekable file", name)
	}
	stream, format, err := decodeAudio(name, file)
	if err != nil {
		file.Close()
		return nil, beep.Format{}, err
	}
	if stream.Len() <= 0 {
		stream.Close()
		return nil, beep.Format{}, fmt.Errorf("empty music %q", name)
	}
	return stream, format, nil
}

func decodeSound(name string, data []byte) (*Sound, error) {
	stream, format, err := decodeAudio(name, io.NopCloser(bytes.NewReader(data)))
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	buffer := beep.NewBuffer(format)
	buffer.Append(stream)
	if err := stream.Err(); err != nil {
		return nil, err
	}
	if buffer.Len() == 0 {
		return nil, fmt.Errorf("empty sound")
	}
	return &Sound{buffer: buffer, rate: format.SampleRate}, nil
}

// Serialize decoder setup and speaker.Play/Clear. Completion callbacks
// run under the speaker lock and never acquire audioControl.
var audioControl sync.Mutex
var speakerOpen bool

// outputRate is fixed, so that a low-rate sound played first can't dull the rest.
const outputRate beep.SampleRate = 44100

// openSpeaker must be called with audioControl held.
func openSpeaker() error {
	if speakerOpen {
		return nil
	}
	if err := speaker.Init(outputRate, outputRate.N(time.Second/10)); err != nil {
		return err
	}
	speakerOpen = true
	return nil
}

func atOutputRate(rate beep.SampleRate, s beep.Streamer) beep.Streamer {
	if rate == outputRate {
		return s
	}
	return beep.Resample(4, rate, outputRate, s)
}

// Protected by the speaker lock, including completion callbacks.
var playing = make(map[*beep.Ctrl]*Sound)

func (s *Sound) start(volume float64, loop bool) error {
	var samples beep.StreamSeeker
	rate := s.rate
	level := EffectsVolume
	if s.open != nil {
		if !loop {
			return fmt.Errorf("use Loop for streamed music")
		}
		decoder, format, err := s.open()
		if err != nil {
			return err
		}
		samples, rate, level = decoder, format.SampleRate, MusicVolume
		s.decoder = decoder
	} else if s.buffer != nil {
		samples = s.buffer.Streamer(0, s.buffer.Len())
	} else {
		return fmt.Errorf("sound unloaded")
	}
	if err := openSpeaker(); err != nil {
		s.closeDecoder()
		return err
	}
	var stream beep.Streamer = samples
	if loop {
		stream = beep.Loop(-1, samples)
	}
	stream = atOutputRate(rate, stream)
	ctrl := &beep.Ctrl{}
	v := &voice{streamer: stream, volume: clampGain(volume), level: level}
	ctrl.Streamer = beep.Seq(v, beep.Callback(func() {
		s.detach(ctrl)
	}))
	speaker.Lock()
	playing[ctrl] = s
	if loop {
		s.loop = ctrl
		s.loopVoice = v
	}
	speaker.Unlock()
	speaker.Play(ctrl)
	return nil
}

// Play starts one-shot playback at linear gain volume (0 is silent, 1 is full volume).
func (s *Sound) Play(volume float64) error {
	audioControl.Lock()
	defer audioControl.Unlock()

	return s.start(volume, false)
}

// Loop starts or resumes looping playback at linear gain volume (0 is silent, 1 is full volume).
func (s *Sound) Loop(volume float64) error {
	audioControl.Lock()
	defer audioControl.Unlock()

	speaker.Lock()
	if s.loop != nil {
		s.loopVoice.volume = clampGain(volume)
		s.loop.Paused = false
		speaker.Unlock()
		return nil
	}
	speaker.Unlock()
	return s.start(volume, true)
}

func (s *Sound) closeDecoder() {
	if s.decoder != nil {
		s.decoder.Close()
		s.decoder = nil
	}
}

// Called under the speaker lock, including from completion callbacks.
func (s *Sound) detach(ctrl *beep.Ctrl) {
	ctrl.Streamer = nil
	delete(playing, ctrl)
	if s.loop == ctrl {
		s.loop = nil
		s.loopVoice = nil
		s.closeDecoder()
	}
}

func (s *Sound) PauseLoop() {
	audioControl.Lock()
	defer audioControl.Unlock()

	speaker.Lock()
	defer speaker.Unlock()
	if s.loop != nil {
		s.loop.Paused = true
	}
}

func (s *Sound) StopLoop() {
	audioControl.Lock()
	defer audioControl.Unlock()

	speaker.Lock()
	defer speaker.Unlock()
	if s.loop != nil {
		s.detach(s.loop)
	}
}

// Stop ends all current one-shots and loops for this sound. The cached
// sound remains available for subsequent Play or Loop calls.
func (s *Sound) Stop() {
	audioControl.Lock()
	defer audioControl.Unlock()
	speaker.Lock()
	defer speaker.Unlock()
	s.stopVoices()
}

func (s *Sound) stopVoices() {
	for ctrl, owner := range playing {
		if owner == s {
			s.detach(ctrl)
		}
	}
}

func (s *Sound) release() {
	audioControl.Lock()
	defer audioControl.Unlock()

	speaker.Lock()
	defer speaker.Unlock()
	s.stopVoices()
	*s = Sound{}
}

// Named sounds retain the original package-level API.
var soundBank = make(map[string]*Sound)

// Deprecated: Load sounds with [Assets.Sound] or [Scene2D.Sound] instead.
// LoadSound panics on error and keeps decoded buffers for the life of the process.
func LoadSound(filepath, name string) {
	audioControl.Lock()
	defer audioControl.Unlock()

	if soundBank[name] != nil {
		return
	}
	data, err := os.ReadFile(filepath)
	if err != nil {
		panic(err)
	}
	sound, err := decodeSound(filepath, data)
	if err != nil {
		panic(err)
	}
	soundBank[name] = sound
}

func namedSound(name string) *Sound {
	audioControl.Lock()
	defer audioControl.Unlock()
	return soundBank[name]
}

// Deprecated: Use [Sound.Play] on a sound from [Assets.Sound] or [Scene2D.Sound].
func PlaySound(name string, volume float64) {
	if s := namedSound(name); s != nil {
		if err := s.Play(volume); err != nil {
			log.Print(err)
		}
	}
}

// Deprecated: Use [Sound.Loop] on a sound from [Assets.Sound], [Assets.Music] or [Scene2D.Music].
func LoopSound(name string, volume float64) {
	if s := namedSound(name); s != nil {
		if err := s.Loop(volume); err != nil {
			log.Print(err)
		}
	}
}

// Deprecated: Use [Sound.StopLoop] instead.
func StopLoop(name string) {
	if s := namedSound(name); s != nil {
		s.StopLoop()
	}
}

// Deprecated: Use [Sound.PauseLoop] instead.
func PauseLoop(name string) {
	if s := namedSound(name); s != nil {
		s.PauseLoop()
	}
}

// Deprecated: Unload sounds through [Assets.Unload] or [Sound.StopLoop] instead.
func ClearSounds() {
	audioControl.Lock()
	defer audioControl.Unlock()

	speaker.Clear()
	speaker.Lock()
	defer speaker.Unlock()
	for ctrl, owner := range playing {
		owner.detach(ctrl)
	}
	for t := range playingTracks {
		t.voice.close()
	}
}
