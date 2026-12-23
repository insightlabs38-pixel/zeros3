package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogAppend178Cache(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	// Real capacity. All initial content is actual source data; content reuse
	// deliberately bounds disk while exercising independent committed roots.
	for _, pattern := range []string{"scan", "uniform", "warm"} {
		t.Run(pattern, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			add := func(key string, off int, p []byte, id string) {
				done := s.beginOp()
				o, e := s.appendObject(appendRequest{bucket: "b", key: key, off: int64(off), size: int64(len(p)), id: id}, bytes.NewReader(p))
				done()
				if e != nil || o.size != int64(off+len(p)) {
					t.Fatal("append", key, off, e)
				}
			}
			const hot = 64
			const small = 1024
			const large = 1 << 20
			cold := appendStateEntries + 128
			if pattern == "warm" {
				cold = 128
			}
			if pattern != "uniform" {
				for i := range hot {
					key := fmt.Sprintf("hot/%04d", i)
					add(key, 0, raw[:large], "initial")
					add(key, large, raw[large:large+small], "prime")
				}
			}
			for i := range cold {
				key := fmt.Sprintf("cold/%04d", i)
				add(key, 0, raw[:small], "initial")
			}
			if len(s.appendStates.idx) > appendStateEntries {
				t.Fatal("cache exceeds bound")
			}
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			before := s.appendRereads.Load()
			start := time.Now()
			if pattern != "uniform" {
				for i := range hot {
					key := fmt.Sprintf("hot/%04d", i)
					add(key, large+small, raw[large+small:large+small*2], "next")
				}
				for i := 0; i < 16; i++ {
					key := fmt.Sprintf("cold/%04d", cold-1-i)
					add(key, small, raw[small:2*small], "next")
				}
			} else {
				for i := range cold {
					key := fmt.Sprintf("cold/%04d", i)
					add(key, small, raw[small:2*small], "next")
				}
			}
			elapsed := time.Since(start)
			rereads := s.appendRereads.Load() - before
			runtime.ReadMemStats(&b)
			if len(s.appendStates.idx) > appendStateEntries {
				t.Fatal("cache exceeds bound")
			}
			t.Logf("pattern=%s capacity=%d cold=%d hot=%d rereads=%d wall=%s allocation_bytes=%d allocations=%d cached=%d retained_before=%d", pattern, appendStateEntries, cold, hot, rereads, elapsed, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, len(s.appendStates.idx), a.HeapAlloc)
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			check := func(key string, n int) {
				_, m, e := s.headServed("b", key)
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, int64(n))
				if e != nil || !bytes.Equal(got, raw[:n]) {
					t.Fatal("body mismatch", key, e)
				}
			}
			if pattern != "uniform" {
				for i := range hot {
					check(fmt.Sprintf("hot/%04d", i), large+2*small)
				}
			}
			for i := range cold {
				n := small
				if pattern == "uniform" || i >= cold-16 {
					n = small * 2
				}
				check(fmt.Sprintf("cold/%04d", i), n)
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal(e, v.Issues)
			}
		})
	}
}
