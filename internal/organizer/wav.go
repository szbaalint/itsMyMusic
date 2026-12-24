package organizer

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"

	"itsMyMusic/internal/metadata"
)

// Present a seekable PCM16 WAV to WebView2, without copying the whole track
// or exposing any RIFF metadata chunks as sample bytes.
type wavePreview struct {
	header   [44]byte
	samples  io.ReaderAt
	width    int
	floating bool
}

func newWavePreview(f *os.File) (io.ReaderAt, int64, error) {
	w, err := metadata.ParseWave(f)
	if err != nil {
		return nil, 0, err
	}
	pcm := w.Format == 1 && (w.Bits == 8 || w.Bits == 16 || w.Bits == 24 || w.Bits == 32)
	floating := w.Format == 3 && (w.Bits == 32 || w.Bits == 64)
	if !(pcm || floating) || w.Channels > 32 || w.Rate > 768000 || w.Align != w.Channels*(w.Bits/8) || w.Size == 0 || w.Size%int64(w.Align) != 0 {
		return nil, 0, fmt.Errorf("Nem támogatott WAV-formátum vagy hibás mintaméret (%d, %d bit).", w.Format, w.Bits)
	}
	width := int(w.Bits / 8)
	size := w.Size / int64(width) * 2
	if size > math.MaxUint32-36 {
		return nil, 0, fmt.Errorf("A WAV túl nagy a lejátszáshoz.")
	}
	p := &wavePreview{samples: io.NewSectionReader(f, w.Offset, w.Size), width: width, floating: floating}
	h := p.header[:]
	le := binary.LittleEndian
	copy(h, "RIFF")
	le.PutUint32(h[4:], uint32(size+36))
	copy(h[8:], "WAVEfmt ")
	le.PutUint32(h[16:], 16)
	le.PutUint16(h[20:], 1)
	le.PutUint16(h[22:], w.Channels)
	le.PutUint32(h[24:], w.Rate)
	le.PutUint32(h[28:], w.Rate*uint32(w.Channels)*2)
	le.PutUint16(h[32:], w.Channels*2)
	le.PutUint16(h[34:], 16)
	copy(h[36:], "data")
	le.PutUint32(h[40:], uint32(size))
	return p, 44 + size, nil
}

// ServeContent may request a range starting or ending inside a sample.
func (p *wavePreview) ReadAt(dst []byte, off int64) (int, error) {
	n := 0
	if off < 44 {
		n = copy(dst, p.header[off:])
		off += int64(n)
		dst = dst[n:]
	}
	if len(dst) == 0 {
		return n, nil
	}
	off -= 44
	if p.width == 2 {
		count, err := p.samples.ReadAt(dst, off)
		return n + count, err
	}
	skip := int(off % 2)
	src := make([]byte, ((len(dst)+skip+1)/2)*p.width)
	if _, err := p.samples.ReadAt(src, off/2*int64(p.width)); err != nil {
		return n, err
	}
	for len(src) > 0 {
		sample := p.toPCM16(src[:p.width])
		if skip == 0 {
			dst[0] = byte(sample)
			dst = dst[1:]
			n++
		}
		skip = 0
		if len(dst) > 0 {
			dst[0] = byte(sample >> 8)
			dst = dst[1:]
			n++
		}
		src = src[p.width:]
	}
	return n, nil
}

func (p *wavePreview) toPCM16(b []byte) uint16 {
	le := binary.LittleEndian
	if !p.floating {
		if len(b) == 1 {
			return uint16(b[0]^0x80) << 8
		}
		return le.Uint16(b[len(b)-2:])
	}
	var x float64
	if len(b) == 4 {
		x = float64(math.Float32frombits(le.Uint32(b)))
	} else {
		x = math.Float64frombits(le.Uint64(b))
	}
	if math.IsNaN(x) {
		return 0
	}
	return uint16(int16(max(-32768, min(32767, math.Round(x*32768)))))
}
