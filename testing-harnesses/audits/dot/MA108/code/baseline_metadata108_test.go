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

var ma108Sink *repDXWalked

func BenchmarkMA108Walk(b *testing.B) {
	for _, p := range ma100Files(b) {
		if !strings.HasSuffix(p, ".dex") {
			continue
		}
		raw, e := os.ReadFile(p)
		if e != nil {
			b.Fatal(e)
		}
		f, e := repDXParse(bytes.NewReader(raw), int64(len(raw)), repDXLimits{})
		if e != nil {
			b.Fatal(e)
		}
		f.Lim.MaxSlots = 4 << 20
		b.Run(filepath.Base(p), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				w, e := repDXWalkAtVisit(f, bytes.NewReader(raw), repDXWalkOpts{Offsets: true, Debug: true}, func(repDXSlot) error { return nil })
				if e != nil {
					b.Fatal(e)
				}
				ma108Sink = w
			}
			b.ReportMetric(float64(len(ma108Sink.Items)), "items")
			b.ReportMetric(float64(cap(ma108Sink.Items)), "item-cap")
		})
	}
}

func TestMA108MetadataTrace(t *testing.T) {
	for _, path := range ma100Files(t) {
		if !strings.HasSuffix(path, ".dex") {
			continue
		}
		raw, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		f, e := repDXParse(bytes.NewReader(raw), int64(len(raw)), repDXLimits{})
		if e != nil {
			t.Fatal(e)
		}
		f.Lim.MaxSlots = 4 << 20
		for _, debug := range []bool{false, true} {
			w, e := repDXWalkAtVisit(f, bytes.NewReader(raw), repDXWalkOpts{Offsets: true, Debug: debug}, func(repDXSlot) error { return nil })
			if e != nil {
				t.Fatal(e)
			}
			h := sha256.New()
			var row [24]byte
			for _, it := range w.Items {
				binary.LittleEndian.PutUint16(row[:2], it.Type)
				binary.LittleEndian.PutUint64(row[2:10], uint64(it.Off))
				binary.LittleEndian.PutUint64(row[10:18], uint64(it.Len))
				_, _ = h.Write(row[:18])
			}
			for i, v := range w.StrOff {
				binary.LittleEndian.PutUint32(row[:4], v)
				binary.LittleEndian.PutUint32(row[4:8], w.StrEnd[i])
				_, _ = h.Write(row[:8])
			}
			t.Logf("metadata108\t%s\t%t\t%d\t%d\t%x", filepath.Base(path), debug, len(w.Items), len(w.StrOff), h.Sum(nil))
		}
	}
}
