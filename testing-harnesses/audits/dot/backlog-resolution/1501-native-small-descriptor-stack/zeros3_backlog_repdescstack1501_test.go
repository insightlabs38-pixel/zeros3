package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogRepDescStack1501(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("ZEROS3_DF191_SOURCE"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	b := s.newRepBuilder(512<<20, nil, nil)
	defer b.close()
	type item struct {
		h    [32]byte
		body []byte
	}
	var items []item
	counts := map[int]int{}
	for i := 0; i < 160; i++ {
		sz := 384 << 10
		if i >= 128 {
			sz = 2 << 20
		}
		off := i * 97771 % (len(raw) - sz)
		p := raw[off : off+sz]
		id, e := b.putBlob(p)
		if e != nil || b.descs[id] == nil {
			t.Fatal("component", e)
		}
		items = append(items, item{id, p})
		counts[len(b.descs[id].Refs)]++
	}
	if e = b.flush(); e != nil {
		t.Fatal(e)
	}
	root := &repRoot{ManifestUUID: newUUIDv7(), ObjSHA: items[0].h, ObjSize: int64(len(items[0].body)), Rep: items[0].h, Descs: b.descs}
	wire, e := root.marshal()
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("repdescstack1501 arm=%s rows=%d bytes=%d counts=%v", os.Getenv("ZEROS3_1501_ARM"), len(root.Descs), len(wire), counts)
	var loaded *repRoot
	for rep := 0; rep < 6; rep++ {
		runtime.GC()
		var m0, m1 runtime.MemStats
		runtime.ReadMemStats(&m0)
		at := time.Now()
		for j := 0; j < 48; j++ {
			loaded, e = unmarshalRepRoot(wire)
			if e != nil {
				t.Fatal(e)
			}
		}
		elapsed := time.Since(at)
		runtime.ReadMemStats(&m1)
		out, e := loaded.marshal()
		if e != nil || !bytes.Equal(out, wire) {
			t.Fatal("exact root wire", e)
		}
		var side int
		for _, d := range loaded.Descs {
			side += cap(d.offs) * 8
		}
		t.Logf("repdescstack1501 arm=%s phase=open rep=%d ms=%.3f alloc=%d retained_offsets=%d", os.Getenv("ZEROS3_1501_ARM"), rep, float64(elapsed.Microseconds())/1e3, m1.TotalAlloc-m0.TotalAlloc, side)
	}
	for _, cohort := range []struct {
		label     string
		low, high int
	}{{"small", 0, 128}, {"wide", 128, 160}} {
		for _, mode := range []string{"random", "sequential"} {
			for rep := 0; rep < 4; rep++ {
				src := s.newRepSource(loaded.Descs, nil)
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				at := time.Now()
				buf := make([]byte, 4096)
				var digest uint64
				for j := 0; j < 512; j++ {
					k := cohort.low + (j*13+rep*17)%(cohort.high-cohort.low)
					off := (j*3571 + rep*31) % (len(items[k].body) - len(buf))
					if mode == "sequential" {
						k = cohort.low + (j/16)%(cohort.high-cohort.low)
						off = (j % 16) * 4096
					}
					n, e := src.ReadAt(items[k].h, buf, int64(off))
					if e != nil || n != len(buf) || !bytes.Equal(buf, items[k].body[off:off+len(buf)]) {
						t.Fatal("exact range", k, off, n, e)
					}
					digest += uint64(buf[0])
				}
				elapsed := time.Since(at)
				runtime.ReadMemStats(&m1)
				src.close()
				t.Logf("repdescstack1501 arm=%s phase=%s-%s rep=%d ms=%.3f alloc=%d checksum=%d chunks=%d logical=%d stored=%d", os.Getenv("ZEROS3_1501_ARM"), cohort.label, mode, rep, float64(elapsed.Microseconds())/1e3, m1.TotalAlloc-m0.TotalAlloc, digest, src.stats.Chunks, src.stats.LogicalBytes, src.stats.StoredBytes)
			}
		}
	}
	src := s.newRepSource(loaded.Descs, nil)
	defer src.close()
	for i := 0; i < len(items); i += 19 {
		out := make([]byte, len(items[i].body)+3)
		n, e := src.ReadAt(items[i].h, out, 0)
		if e != io.EOF || n != len(items[i].body) || sha256.Sum256(out[:n]) != items[i].h {
			t.Fatal("whole eof", i, n, e)
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatalf("deep %+v %v", v, e)
	}
	fmt.Println("native exact source ranges and full component bodies PASS")
}
