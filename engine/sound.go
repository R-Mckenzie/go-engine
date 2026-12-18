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

type Voice struct {
	streamer beep.Streamer
	Paused   bool
	Volume   float64
	level    *VolumeLevel
}

func (v Voice) Stream(samples [][2]float64) (n int, ok bool) {
	if v.Paused {
		clear(samples)
		return len(samples), true
	}
	n, ok = v.streamer.Stream(samples)
	gain := math.Exp2(v.Volume)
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

func (v Voice) Err() error {
	return v.streamer.Err()
}

// Sound holds short clips in memory or opens a music stream on demand.
type Sound struct {
	buffer  *beep.Buffer
	rate    beep.SampleRate
	loop    *beep.Ctrl
	open    func() (beep.StreamSeekCloser, beep.Format, error)
	decoder beep.StreamSeekCloser
}

func decodeAudio(name string, r io.ReadCloser) (beep.StreamSeekCloser, beep.Format, error) {
	switch strings.ToLower(path.Ext(name)) {
	case ".mp3":
		return mp3.Decode(r)
	case ".wav":
		return wav.Decode(r)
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

var outputRate beep.SampleRate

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
	if outputRate == 0 {
		if err := speaker.Init(rate, rate.N(time.Second/10)); err != nil {
			s.closeDecoder()
			return err
		}
		outputRate = rate
	}
	var stream beep.Streamer = samples
	if loop {
		stream = beep.Loop(-1, samples)
	}
	if rate != outputRate {
		stream = beep.Resample(4, rate, outputRate, stream)
	}
	ctrl := &beep.Ctrl{}
	ctrl.Streamer = beep.Seq(Voice{streamer: stream, Volume: volume, level: level}, beep.Callback(func() {
		s.detach(ctrl)
	}))
	speaker.Lock()
	playing[ctrl] = s
	if loop {
		s.loop = ctrl
	}
	speaker.Unlock()
	speaker.Play(ctrl)
	return nil
}

func (s *Sound) Play(volume float64) error { return s.start(volume, false) }

func (s *Sound) Loop(volume float64) error {
	speaker.Lock()
	if s.loop != nil {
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
		s.closeDecoder()
	}
}

func (s *Sound) PauseLoop() {
	speaker.Lock()
	defer speaker.Unlock()
	if s.loop != nil {
		s.loop.Paused = true
	}
}

func (s *Sound) StopLoop() {
	speaker.Lock()
	defer speaker.Unlock()
	if s.loop != nil {
		s.detach(s.loop)
	}
}

func (s *Sound) release() {
	speaker.Lock()
	defer speaker.Unlock()
	for ctrl, owner := range playing {
		if owner == s {
			s.detach(ctrl)
		}
	}
	*s = Sound{}
}

// Named sounds retain the original package-level API.
var soundBank = make(map[string]*Sound)

func LoadSound(filepath, name string) {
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

func PlaySound(name string, volume float64) {
	if s := soundBank[name]; s != nil {
		if err := s.Play(volume); err != nil {
			log.Print(err)
		}
	}
}

func LoopSound(name string, volume float64) {
	if s := soundBank[name]; s != nil {
		if err := s.Loop(volume); err != nil {
			log.Print(err)
		}
	}
}

func StopLoop(name string) {
	if s := soundBank[name]; s != nil {
		s.StopLoop()
	}
}
func PauseLoop(name string) {
	if s := soundBank[name]; s != nil {
		s.PauseLoop()
	}
}
func ClearSounds() {
	speaker.Clear()
	speaker.Lock()
	defer speaker.Unlock()
	for ctrl, owner := range playing {
		owner.detach(ctrl)
	}
}
