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
				w, e := repDXwalkSourceVisitReserved(f, &repDXwalkSource{r: bytes.NewReader(raw), size: f.Size, lo: -1}, repDXWalkOpts{Offsets: true, Debug: true}, func(repDXSlot) error { return nil }, true, true)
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

func TestMA108ReservationBounds(t *testing.T) {
	for _, n := range []int64{0, 1, 23, 24, 25, 64 << 10, 16 << 20, 32 << 20, 33 << 20} {
		for _, capEntries := range []int{0, 11, 1 << 13, 1 << 15, 1 << 17} {
			f := &repDXFile{Size: n, Spans: []repDXSpan{{Type: repDXTypeClassData, Count: ^uint32(0)}}}
			x := repDXitemHint(f, capEntries)
			if x < 0 || x > capEntries || int64(x) > n/24 || (n > 32<<20 && x != 0) {
				t.Fatal(n, capEntries, x)
			}
		}
	}
}

func TestMA108DelayedReservation(t *testing.T) {
	k := &repDXwalker{w: &repDXWalked{}, itemReserve: 1 << 17}
	for i := 0; i < 128; i++ {
		k.addItem(repDXItem{Off: int64(i), Len: 1})
	}
	if cap(k.w.Items) >= 4096 || k.itemReserve != 1<<17 {
		t.Fatalf("reserved before threshold: %d", cap(k.w.Items))
	}
	k.addItem(repDXItem{Off: 128, Len: 1})
	if cap(k.w.Items) != 1<<17 || len(k.w.Items) != 129 || k.itemReserve != 0 {
		t.Fatal("reservation did not materialize")
	}
	for i, it := range k.w.Items {
		if it.Off != int64(i) {
			t.Fatal("reservation reordered", i, it.Off)
		}
	}
}
