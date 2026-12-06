package main

import (
	"bytes"
	"fmt"
	"os"
	"testing"
)

func compareHeaders150(t *testing.T, pk packInfo, label string, wantSkip bool) {
	t.Helper()
	f, e := os.Open(pk.path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	rows, _, e := readPackLayout(f, pk.size)
	if e != nil {
		t.Fatal(e)
	}
	tables := 0
	hasDict := false
	for _, row := range rows {
		if isBlockedCodec(row.codec) && row.stored >= packBlockHeader {
			tables++
		}
		hasDict = hasDict || row.codec == packCodecDict || row.codec == packCodecNativeDict
	}
	if wantSkip == hasDict {
		t.Fatal("bad fixture", label)
	}
	opt := 0
	if !hasDict {
		opt = tables
	}
	for _, align := range []int64{0, 15159, 33039} {
		a, b := &metered150{r: f}, &metered150{r: f}
		w, e := buildSidecar150all(a, pk.size, pk.id, align)
		if e != nil {
			t.Fatal(e)
		}
		got, e := buildSidecar150noDict(b, pk.size, pk.id, align)
		if e != nil || !bytes.Equal(w, got) || (w == nil) != (got == nil) {
			t.Fatal(label, e)
		}
		if skip := a.calls - b.calls; skip != int64(opt) || a.bytes-b.bytes != int64(opt)*packBlockHeader {
			t.Fatal("unexpected eliminated reads", label, skip, a.bytes-b.bytes, opt)
		}
		for _, len0 := range []int64{pk.size - 1, pk.size} {
			w, e := buildSidecar150noDict(f, len0, "not-pack-id", align)
			if e == nil || w != nil {
				t.Fatal("proof missing", label, len0)
			}
		}
		if align == 0 {
			fmt.Printf("HDR150\t%s\t%d\t%d\t%d\t%d\t%d\t%d\n", label, tables, len(got), a.calls, b.calls, a.bytes, b.bytes)
		}
	}
}

func TestMA150HeaderPass(t *testing.T) {
	for _, mode := range []string{"short", "raw", "blocked", "mixed", "long"} {
		compareHeaders150(t, make150(t, mode, 43), mode, true)
	}
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	dir := df23Native(t, df23NativeObjs())
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	seenDict := false
	for _, pk := range s.packSnap().packs {
		_, rows, e := loadPackFile(pk.path)
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range rows {
			if r.codec == packCodecNativeDict {
				compareHeaders150(t, pk, "lzrc-dictionary", false)
				seenDict = true
				break
			}
		}
	}
	if !seenDict {
		t.Fatal("missing LZRC native dictionary")
	}
}

func BenchmarkMA150HeaderFiles(b *testing.B) {
	for _, mode := range []string{"short", "raw", "blocked", "mixed"} {
		pk := make150(b, mode, 320)
		f, e := os.Open(pk.path)
		if e != nil {
			b.Fatal(e)
		}
		for _, v := range []struct {
			name string
			f    builder150
		}{{"with", buildSidecar150all}, {"skip", buildSidecar150noDict}} {
			b.Run(mode+"/"+v.name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					got, e := v.f(f, pk.size, pk.id, 37)
					if e != nil {
						b.Fatal(e)
					}
					wireSink150 = got
				}
			})
		}
		f.Close()
	}
}
