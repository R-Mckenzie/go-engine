package engine

import (
	"fmt"
	"io"

	"github.com/faiface/beep"
	"github.com/jfreymuth/oggvorbis"
)

// vorbisStream decodes OGG Vorbis. Beep's own decoder plays mono files at
// double speed.
type vorbisStream struct {
	io.Closer
	reader *oggvorbis.Reader
	buf    []float32
	err    error
}

func decodeVorbis(r io.ReadCloser) (beep.StreamSeekCloser, beep.Format, error) {
	reader, err := oggvorbis.NewReader(r)
	if err != nil {
		return nil, beep.Format{}, fmt.Errorf("ogg: %w", err)
	}
	if c := reader.Channels(); c != 1 && c != 2 {
		return nil, beep.Format{}, fmt.Errorf("ogg: %d channels, want mono or stereo", c)
	}
	format := beep.Format{SampleRate: beep.SampleRate(reader.SampleRate()), NumChannels: 2, Precision: 2}
	return &vorbisStream{Closer: r, reader: reader}, format, nil
}

func (v *vorbisStream) Stream(samples [][2]float64) (n int, ok bool) {
	channels := v.reader.Channels()
	if need := len(samples) * channels; len(v.buf) < need {
		v.buf = make([]float32, need)
	}
	for n < len(samples) && v.err == nil {
		got, err := v.reader.Read(v.buf[:(len(samples)-n)*channels])
		for i := 0; i < got; i += channels {
			samples[n] = [2]float64{float64(v.buf[i]), float64(v.buf[i+channels-1])}
			n++
		}
		if err == io.EOF {
			break
		}
		v.err = err
	}
	return n, n > 0
}

func (v *vorbisStream) Err() error         { return v.err }
func (v *vorbisStream) Len() int           { return int(v.reader.Length()) }
func (v *vorbisStream) Position() int      { return int(v.reader.Position()) }
func (v *vorbisStream) Seek(pos int) error { return v.reader.SetPosition(int64(pos)) }
