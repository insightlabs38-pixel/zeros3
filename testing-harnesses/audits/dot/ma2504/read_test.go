package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func ma2501Read(f *os.File, offset, length int64) ([]byte, error) {
	out := make([]byte, length)
	_, e := f.ReadAt(out, offset)
	if e != nil {
		return nil, e
	}
	return out, nil
}

var ma2501Sink []byte

func ma2504Guarded(f *os.File, path string, before os.FileInfo, off, n int64) ([]byte, error) {
	current, e := os.Stat(path)
	if e != nil {
		return nil, e
	}
	if !os.SameFile(before, current) {
		return nil, fmt.Errorf("source identity changed")
	}
	return ma2501Read(f, off, n)
}

func TestMA2504GuardedExactAndReplacement(t *testing.T) {
	for _, p := range []string{os.Getenv("MA2501_RAW"), os.Getenv("MA2501_GZIP")} {
		x, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		f, e := os.Open(p)
		if e != nil {
			t.Fatal(e)
		}
		before, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		var wg sync.WaitGroup
		for w := range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range 64 {
					n := 4096 + i*11
					off := (i*198791 + w*79979) % (len(x) - n)
					a, e := ma2504Guarded(f, p, before, int64(off), int64(n))
					if e != nil || !bytes.Equal(a, x[off:off+n]) {
						t.Errorf("wrong healthy guarded read: %v", e)
						return
					}
				}
			}()
		}
		wg.Wait()
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "source")
	pending := filepath.Join(dir, "next")
	for _, p := range []string{path, pending} {
		if e := os.WriteFile(p, []byte("same bytes"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	before, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	if e = os.Rename(pending, path); e != nil {
		t.Fatal(e)
	}
	if out, e := ma2504Guarded(f, path, before, 0, 4); e == nil || out != nil {
		t.Fatal("source identity was not refused")
	}
}
func TestMA2504GuardedWarmLocalReads(t *testing.T) {
	for _, p := range []struct{ name, path string }{{"raw", os.Getenv("MA2501_RAW")}, {"gzip", os.Getenv("MA2501_GZIP")}} {
		f, e := os.Open(p.path)
		if e != nil {
			t.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		for _, n := range []int64{4096, 65536} {
			for rep := range 5 {
				for j := range 4 {
					mode := (rep + j) % 4
					b := testing.Benchmark(func(b *testing.B) {
						b.ReportAllocs()
						index := int64(0)
						for b.Loop() {
							offset := (index * 104729) % (st.Size() - n)
							index++
							var e error
							if mode == 2 {
								ma2501Sink, e = ma2501Read(f, offset, n)
							} else if mode == 3 {
								ma2501Sink, e = ma2504Guarded(f, p.path, st, offset, n)
							} else {
								ma2501Sink, e = readSyncFileRange(p.path, offset, n)
							}
							if e != nil {
								b.Fatal(e)
							}
						}
					})
					t.Logf("MA2504 row layout=%s unit=%d rep=%d arm=%d ns=%d bytes=%d allocs=%d", p.name, n, rep, mode, b.NsPerOp(), b.AllocedBytesPerOp(), b.AllocsPerOp())
				}
			}
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
