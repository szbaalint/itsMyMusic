package metadata

import (
	"encoding/binary"
	"fmt"
	"os"
)

func (r *Report) headers(f *os.File) {
	h := r.Headers
	var b [42]byte
	n, _ := f.ReadAt(b[:], 0)
	if n < 4 {
		return
	}
	if string(b[:4]) == "fLaC" {
		if n < 42 || b[4]&127 != 0 || binary.BigEndian.Uint32(b[4:8])&0xffffff != 34 {
			return
		}
		packed := binary.BigEndian.Uint64(b[18:26])
		h["Formátum"] = "FLAC · STREAMINFO"
		h["Mintavétel"] = fmt.Sprintf("%d Hz", packed>>44)
		h["Csatornák"] = fmt.Sprint((packed>>41)&7 + 1)
		h["Bitmélység"] = fmt.Sprintf("%d bit", (packed>>36)&31+1)
		h["Minták száma"] = fmt.Sprint(packed & ((1 << 36) - 1))
		h["Blokkméret (min / max)"] = fmt.Sprintf("%d / %d minta", binary.BigEndian.Uint16(b[8:10]), binary.BigEndian.Uint16(b[10:12]))
		h["Keretméret (min / max)"] = fmt.Sprintf("%d / %d bájt", binary.BigEndian.Uint32(b[11:15])&0xffffff, binary.BigEndian.Uint32(b[14:18])&0xffffff)
		h["PCM MD5"] = fmt.Sprintf("%x", b[26:])
		return
	}
	if n >= 10 && string(b[:3]) == "ID3" {
		offset, ok := audioOffset(b[:10])
		if !ok {
			return
		}
		h["ID3 verzió"] = fmt.Sprintf("2.%d.%d", b[3], b[4])
		h["ID3 jelzők"] = fmt.Sprintf("0x%02X", b[5])
		h["ID3 teljes méret"] = fmt.Sprintf("%d bájt", offset)
		n, _ = f.ReadAt(b[:], offset)
		if n < 4 {
			return
		}
	}
	version, layer, rateIndex := b[1]>>3&3, b[1]>>1&3, b[2]>>2&3
	if b[0] != 255 || b[1]&224 != 224 || version == 1 || layer != 1 || rateIndex == 3 || b[2]>>4 == 15 {
		return
	}
	rate := []int{44100, 48000, 32000}[rateIndex] / []int{4, 0, 2, 1}[version]
	rates := []int{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160}
	if version == 3 {
		rates = []int{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320}
	}
	h["Formátum"] = "MPEG-" + []string{"2.5", "", "2", "1"}[version] + " Layer III"
	h["Mintavétel"] = fmt.Sprintf("%d Hz", rate)
	if bitrate := rates[b[2]>>4]; bitrate != 0 {
		h["Első keret bitrátája"] = fmt.Sprintf("%d kb/s", bitrate)
	}
	h["Csatornamód"] = []string{"Sztereó", "Joint stereo", "Kétcsatornás", "Monó"}[b[3]>>6]
	h["CRC védelem"] = []string{"Van", "Nincs"}[b[1]&1]
	h["MPEG fejléc"] = fmt.Sprintf("% X", b[:4])
	for _, pos := range []int{13, 21, 36} {
		if n >= pos+4 {
			marker := string(b[pos : pos+4])
			if marker == "Xing" || marker == "Info" || marker == "VBRI" {
				h["Kiegészítő fejléc"] = marker
			}
		}
	}
}
