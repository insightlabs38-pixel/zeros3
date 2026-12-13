package main

import (
	"bytes"
	"os"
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

func TestMA2501ExactRanges(t *testing.T) {
	for _, p := range []string{os.Getenv("MA2501_RAW"), os.Getenv("MA2501_GZIP")} {
		body, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		f, e := os.Open(p)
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
					pos := (i*198791 + w*79979) % (len(body) - n)
					a, e := readSyncFileRange(p, int64(pos), int64(n))
					if e != nil {
						t.Error(e)
						return
					}
					b, e := ma2501Read(f, int64(pos), int64(n))
					if e != nil || !bytes.Equal(a, b) || !bytes.Equal(a, body[pos:pos+n]) {
						t.Errorf("wrong exact read: %d,%d: %v", pos, n, e)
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
}
func TestMA2501PairedWarmLocalReads(t *testing.T) {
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
				for j := range 3 {
					mode := (rep + j) % 3
					b := testing.Benchmark(func(b *testing.B) {
						b.ReportAllocs()
						index := int64(0)
						for b.Loop() {
							offset := (index * 104729) % (st.Size() - n)
							index++
							var e error
							if mode == 2 {
								ma2501Sink, e = ma2501Read(f, offset, n)
							} else {
								ma2501Sink, e = readSyncFileRange(p.path, offset, n)
							}
							if e != nil {
								b.Fatal(e)
							}
						}
					})
					t.Logf("MA2501 row layout=%s unit=%d rep=%d arm=%d ns=%d bytes=%d allocs=%d", p.name, n, rep, mode, b.NsPerOp(), b.AllocedBytesPerOp(), b.AllocsPerOp())
				}
			}
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
