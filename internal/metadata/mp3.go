package metadata

import (
	"encoding/binary"
	"fmt"
	"os"
)

// MPEG-1 Layer III. Prefer an explicit frame count. Without one, estimate
// from the audio byte count only when consecutive headers agree on bitrate.
func mp3Length(f *os.File) string {
	info, err := f.Stat()
	if err != nil {
		return ""
	}
	end := info.Size()
	var header [10]byte
	if _, err = f.ReadAt(header[:], 0); err != nil {
		return ""
	}
	start, ok := audioOffset(header[:])
	if !ok {
		return ""
	}
	var tail [3]byte
	if _, err = f.ReadAt(tail[:], end-128); err == nil && string(tail[:]) == "TAG" {
		end -= 128
	}
	var first [64]byte
	if _, err = f.ReadAt(first[:], start); err != nil || first[0] != 0xff || first[1]&0xfe != 0xfa {
		return ""
	}
	bitrate := [16]int64{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320, 0}[first[2]>>4] * 1000
	rate := [4]int64{44100, 48000, 32000, 0}[(first[2]>>2)&3]
	if rate == 0 || bitrate == 0 {
		return ""
	}
	off := 36
	if first[3]>>6 == 3 {
		off = 21
	}
	var frames uint32
	switch {
	case string(first[off:off+4]) == "Xing" || string(first[off:off+4]) == "Info":
		if first[off+7]&1 == 0 {
			return ""
		}
		frames = binary.BigEndian.Uint32(first[off+8:])
	case string(first[36:40]) == "VBRI":
		frames = binary.BigEndian.Uint32(first[50:])
	}
	if frames > 0 {
		seconds := int64(frames) * 1152 / rate
		return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
	}
	pos := start
	for i := 0; i < 4; i++ {
		var h [4]byte
		if _, err = f.ReadAt(h[:], pos); err != nil || h[0] != 0xff || h[1]&0xfe != 0xfa || h[2]&0xfc != first[2]&0xfc {
			return ""
		}
		pos += 144*bitrate/rate + int64((h[2]>>1)&1)
	}
	if pos > end {
		return ""
	}
	seconds := (end - start) * 8 / bitrate
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

func audioOffset(header []byte) (int64, bool) {
	var start int64
	if string(header[:3]) == "ID3" {
		for _, b := range header[6:] {
			if b >= 128 {
				return 0, false
			}
			start = start*128 + int64(b)
		}
		start += 10
		if header[3] == 4 && header[5]&0x10 != 0 {
			start += 10
		}
	}
	return start, true
}
