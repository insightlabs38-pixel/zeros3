package main

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

type pqCount5094 struct {
	r        io.ReaderAt
	n, calls int64
}

func (r *pqCount5094) ReadAt(b []byte, o int64) (int, error) {
	n, e := r.r.ReadAt(b, o)
	r.n += int64(n)
	r.calls++
	return n, e
}

func TestFlatPageReadOverlap5094(t *testing.T) {
	list, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5094"), "studies/5094/out/source.paths"))
	if e != nil {
		t.Fatal(e)
	}
	defer list.Close()
	sc := bufio.NewScanner(list)
	for sc.Scan() {
		path := sc.Text()
		if !filepath.IsAbs(path) {
			path = filepath.Join(os.Getenv("ZS_ROOT5094"), path)
		}
		f, e := os.Open(path)
		if e != nil {
			t.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		meta, e := repPQOpen(f, st.Size(), repStructuredParquetLimits())
		if e != nil {
			t.Fatal(path, e)
		}
		var counts [2]int64
		var calls [2]int64
		var duration [2]time.Duration
		var alloc [2]uint64
		var supported, refused int
		for gi := range meta.RowGroups {
			for ci := range meta.RowGroups[gi].Chunks {
				c := &meta.RowGroups[gi].Chunks[ci]
				var want *pqFlat
				var wantErr error
				for cycle := 0; cycle < 3; cycle++ {
					for offset := 0; offset < 2; offset++ {
						arm := (cycle + offset) % 2
						rr := &pqCount5094{r: f}
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						var v *pqFlat
						var e error
						if arm == 0 {
							v, e = pqDecodeFlatUncached(rr, meta, c)
						} else {
							v, e = pqDecodeFlat(rr, meta, c)
						}
						dur := time.Since(start)
						runtime.ReadMemStats(&b)
						if cycle == 0 && arm == 0 {
							want, wantErr = v, e
							if e == nil {
								supported++
							} else {
								refused++
							}
						}
						if (e == nil) != (wantErr == nil) || e != nil && e.Error() != wantErr.Error() {
							t.Fatalf("error changed: %s %d %d %d %v %v", path, gi, ci, arm, e, wantErr)
						}
						if e == nil && !reflect.DeepEqual(v, want) {
							t.Fatal("decoded columns differ", path, gi, ci, arm)
						}
						counts[arm] += rr.n
						calls[arm] += rr.calls
						duration[arm] += dur
						alloc[arm] += b.TotalAlloc - a.TotalAlloc
					}
				}
			}
		}
		if !strings.Contains(path, "impala") && supported == 0 {
			t.Fatal("no supported columns", path)
		}
		t.Logf("file=%s bytes=%d supported_chunks=%d refused=%d logical_bytes=%v calls=%v alloc=%v elapsed=%v exact=true", filepath.Base(path), st.Size(), supported, refused, counts, calls, alloc, duration)
		f.Close()
	}
	if e = sc.Err(); e != nil {
		t.Fatal(e)
	}
}
func TestFlatPageReadOverlapBounds5094(t *testing.T) {
	b := bytes.Repeat([]byte("abcdefghijklmnopqrstuvwxyz"), 4096)
	r := &pqFlatOverlap{r: bytes.NewReader(b), start: 10, end: int64(len(b) - 10)}
	for _, q := range [][2]int64{{10, 512}, {15, 40}, {60, 12000}, {12060, 10}, {12055, 512}, {int64(len(b) - 40), 30}, {0, 10}, {int64(len(b) - 3), 9}} {
		a, c := make([]byte, q[1]), make([]byte, q[1])
		n, e := r.ReadAt(a, q[0])
		m, f := bytes.NewReader(b).ReadAt(c, q[0])
		if n != m || (e == nil) != (f == nil) || !bytes.Equal(a[:n], c[:m]) {
			t.Fatal(q, n, m, e, f)
		}
	}
}
