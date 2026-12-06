package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMA107NativeWidthProfile(t *testing.T) {
	for _, path := range ma100Files(t) {
		if !strings.HasSuffix(path, ".dex") {
			continue
		}
		raw, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		name := filepath.Base(path)
		meta, comps, e := ma100Managed(name, raw, t.TempDir(), 0, 12)
		if e != nil {
			t.Fatal(e)
		}
		masked := make([]byte, len(raw))
		copy(masked[:repDXHeaderSize], meta[6:6+repDXHeaderSize])
		mapOff := int(repDXle32(raw[52:]))
		mapBytes := meta[6+repDXHeaderSize:]
		copy(masked[mapOff:], mapBytes)
		pos := repDXHeaderSize
		for _, b := range comps {
			pay, _, e := repDXSplitComp(b)
			if e != nil {
				t.Fatal(e)
			}
			for len(pay) > 0 {
				if pos == mapOff {
					pos += len(mapBytes)
				}
				lim := len(raw)
				if pos < mapOff {
					lim = mapOff
				}
				n := copy(masked[pos:lim], pay)
				if n == 0 {
					t.Fatal("invalid masked reconstruction")
				}
				pos += n
				pay = pay[n:]
			}
		}
		for _, lane := range []string{"unmasked-external", "masked-external", "masked-owned"} {
			b := raw
			if lane != "unmasked-external" {
				b = masked
			}
			f, e := repDXParse(bytes.NewReader(b), int64(len(b)), repDXLimits{})
			if e != nil {
				t.Fatal(e)
			}
			var h [2][7][2]int
			s := &repDXwalkSource{r: bytes.NewReader(b), size: int64(len(b)), lo: -1}
			if lane == "masked-owned" {
				s = repDXownedWalkSource(b)
			}
			f.Lim.MaxSlots = 4 << 20
			ma107Profile = &h
			slots := 0
			_, e = repDXwalkSourceVisit(f, s, repDXWalkOpts{Masked: lane != "unmasked-external", Offsets: true, Debug: true}, func(repDXSlot) error { slots++; return nil }, true)
			ma107Profile = nil
			if e != nil {
				t.Fatal(e)
			}
			for k, l := range h {
				for n, reps := range l {
					t.Logf("profile107\t%s\t%s\t%d\t%d\t%d\t%d\t%d", name, lane, slots, k, n, reps[0], reps[1])
				}
			}
		}
	}
}
