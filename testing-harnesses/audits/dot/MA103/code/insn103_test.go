package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type ma103Code struct {
	bytes []byte
	units int
	off   int64
}

func ma103Codes(t testing.TB, path string) []ma103Code {
	t.Helper()
	data, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	r := bytes.NewReader(data)
	f, e := repDXParse(r, int64(len(data)), repDXLimits{})
	if e != nil {
		t.Fatal(e)
	}
	w, e := repDXWalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: true}, func(repDXSlot) error { return nil })
	if e != nil {
		t.Fatal(e)
	}
	var corp []ma103Code
	for _, v := range w.Items {
		if v.Type != repDXTypeCode {
			continue
		}
		start := v.Off + 16
		if start > int64(len(data)) {
			t.Fatal("code header")
		}
		n := int(binary.LittleEndian.Uint32(data[v.Off+12 : start]))
		end := start + 2*int64(n)
		if end > int64(len(data)) || end > v.Off+v.Len {
			t.Fatal("instruction extent")
		}
		corp = append(corp, ma103Code{data[start:end], n, v.Off})
	}
	if len(corp) == 0 {
		t.Skip("fixture without code")
	}
	return corp
}
func TestMA103NativeInsns(t *testing.T) {
	total, refTotal := 0, 0
	for _, f := range ma100Files(t) {
		if !strings.HasSuffix(f, ".dex") {
			continue
		}
		h := sha256.New()
		buf := [16]byte{}
		units, refs := 0, 0
		corp := ma103Codes(t, f)
		for _, b := range corp {
			units += b.units
			binary.LittleEndian.PutUint64(buf[:8], uint64(b.off))
			if e := repDXwalkInsns(b.bytes, b.units, func(unit int, sp repDXSpace, wide bool) error {
				binary.LittleEndian.PutUint32(buf[8:12], uint32(unit))
				buf[12] = byte(sp)
				buf[13] = 0
				if wide {
					buf[13] = 1
				}
				refs++
				h.Write(buf[:14])
				return nil
			}); e != nil {
				t.Fatal(e)
			}
		}
		t.Logf("insn\t%s\t%d\t%d\t%d\t%x", filepath.Base(f), len(corp), units, refs, h.Sum(nil))
		total += units
		refTotal += refs
	}
	t.Logf("native instruction code units %d and references %d", total, refTotal)
}

var ma103InsnsSink uint64

func BenchmarkMA103NativeInsns(b *testing.B) {
	for _, f := range ma100Files(b) {
		if !strings.HasSuffix(f, ".dex") {
			continue
		}
		corp := ma103Codes(b, f)
		b.Run(filepath.Base(f), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var sum uint64
				cb := func(unit int, sp repDXSpace, wide bool) error {
					sum += uint64(unit) + uint64(sp)
					if wide {
						sum++
					}
					return nil
				}
				for _, c := range corp {
					if e := repDXwalkInsns(c.bytes, c.units, cb); e != nil {
						b.Fatal(e)
					}
				}
				ma103InsnsSink = sum
			}
		})
	}
}
