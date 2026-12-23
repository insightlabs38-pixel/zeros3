package main

import (
	"encoding/binary"
	"testing"
)

// Check partial headers and every frame offset after
// switching from short envelopes to validated exact-size frame tables.
func TestAstraFrameTable(t *testing.T) {
	for _, count := range []int{1, 63, 64, 65, 257, 4097} {
		b := append([]byte(xdMagic), xdVersion)
		b = binary.AppendUvarint(b, uint64(count)*177)
		b = append(b, make([]byte, 33)...)
		b = binary.AppendUvarint(b, uint64(count))
		first := len(b)
		for i := 0; i < count; i++ {
			b = binary.AppendUvarint(b, 177)
			b = append(b, 0)
			b = binary.AppendUvarint(b, uint64(i+1))
		}
		step := 1
		if count > 257 {
			step = 191
		}
		for i := 0; i < len(b); i += step {
			h, more, err := xdParseHeader(b[:i])
			if !more || err != nil || count > 64 && cap(h.frames) > 0 {
				t.Fatalf("frames %d prefix %d: more=%t error=%v cap=%d", count, i, more, err, cap(h.frames))
			}
		}
		h, more, err := xdParseHeader(b)
		if err != nil || more || len(h.frames) != count || cap(h.frames) != count || h.hdrLen != int64(len(b)) {
			t.Fatalf("table %d len=%d cap=%d more=%t err=%v", count, len(h.frames), cap(h.frames), more, err)
		}
		at := int64(len(b))
		for i, f := range h.frames {
			if f.tpos != int64(177*i) || f.span != 177 || f.mode != 0 || f.poff != at || f.plen != int64(i+1) {
				t.Fatalf("table %d frame %d: %+v", count, i, f)
			}
			at += f.plen
		}
		if h.total != at {
			t.Fatal(h.total, at)
		}
		b[first+2] = 255
		if _, more, err = xdParseHeader(b[:first+4]); err == nil || more {
			t.Fatal("invalid mode on short input", count)
		}
	}
}
