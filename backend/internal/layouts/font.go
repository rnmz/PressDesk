package layouts

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"github.com/andybalholm/brotli"
	"golang.org/x/image/font/sfnt"
	"io"
)

// fsType lives at byte 8 of OS/2. Chromium subsets fonts in PDF.
func embeddable(table []byte) bool {
	return len(table) >= 10 && binary.BigEndian.Uint16(table[8:])&0x0302 == 0
}
func validFont(data string) bool {
	b, err := base64.StdEncoding.DecodeString(data)
	if err != nil || len(b) < 48 || len(b) > 5<<20 {
		return false
	}
	u16, u32 := binary.BigEndian.Uint16, binary.BigEndian.Uint32
	if string(b[:4]) == "wOF2" {
		return woffPermissions(b)
	}
	if _, err = sfnt.Parse(b); err != nil {
		return false
	}
	n := int(u16(b[4:]))
	for i := 0; i < n; i++ {
		pos := 12 + 16*i
		if pos+16 > len(b) {
			return false
		}
		if string(b[pos:pos+4]) == "OS/2" {
			start, size := int(u32(b[pos+8:])), int(u32(b[pos+12:]))
			return start >= 0 && size >= 10 && start+size <= len(b) && embeddable(b[start:start+size])
		}
	}
	return false
}
func base128(r *bytes.Reader) (int, bool) {
	v := 0
	for i := 0; i < 5; i++ {
		x, e := r.ReadByte()
		if e != nil || i == 0 && x == 128 {
			return 0, false
		}
		v = v*128 + int(x&127)
		if v > 32<<20 {
			return 0, false
		}
		if x < 128 {
			return v, true
		}
	}
	return 0, false
}
func woffPermissions(b []byte) bool {
	if len(b) < 48 || string(b[4:8]) == "ttcf" || int(binary.BigEndian.Uint32(b[8:])) != len(b) {
		return false
	}
	n := int(binary.BigEndian.Uint16(b[12:]))
	r := bytes.NewReader(b[48:])
	offset, os2 := 0, -1
	for i := 0; i < n; i++ {
		flag, e := r.ReadByte()
		if e != nil {
			return false
		}
		index, transform := flag&63, flag>>6
		tag := ""
		if index == 63 {
			var buf [4]byte
			if _, e = io.ReadFull(r, buf[:]); e != nil {
				return false
			}
			tag = string(buf[:])
		}
		size, ok := base128(r)
		if !ok {
			return false
		}
		glyf := index == 10 || index == 11 || tag == "glyf" || tag == "loca"
		if index == 6 || tag == "OS/2" {
			if size < 10 || transform != 0 || os2 >= 0 {
				return false
			}
			os2 = offset
		}
		if glyf && transform != 3 || !glyf && transform != 0 {
			size, ok = base128(r)
			if !ok {
				return false
			}
		}
		offset += size
		if offset > 32<<20 {
			return false
		}
	}
	if os2 < 0 {
		return false
	}
	stream := brotli.NewReader(r)
	if _, e := io.CopyN(io.Discard, stream, int64(os2)); e != nil {
		return false
	}
	var table [10]byte
	_, err := io.ReadFull(stream, table[:])
	return err == nil && embeddable(table[:])
}
