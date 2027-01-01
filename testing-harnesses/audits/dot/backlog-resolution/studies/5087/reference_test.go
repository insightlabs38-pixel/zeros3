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

type pqCount5087 struct {
	r        io.ReaderAt
	n, calls int64
}

func (r *pqCount5087) ReadAt(b []byte, o int64) (int, error) {
	n, e := r.r.ReadAt(b, o)
	r.n += int64(n)
	r.calls++
	return n, e
}

type pqWindow5087 struct {
	r              io.ReaderAt
	start, end, at int64
	buf            []byte
	capacity       int
	prefetch       bool
}

func (w *pqWindow5087) ReadAt(b []byte, o int64) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	if o < w.start || o >= w.end || int64(len(b)) > w.end-o {
		return w.r.ReadAt(b, o)
	}
	n := 0
	if o >= w.at && o-w.at < int64(len(w.buf)) {
		n = copy(b, w.buf[o-w.at:])
		if n == len(b) {
			return n, nil
		}
	}
	off := o + int64(n)
	if w.prefetch && len(b)-n < w.capacity {
		size := int(min(int64(w.capacity), w.end-off))
		w.buf = append(w.buf[:0], make([]byte, size)...)
		w.at = off
		nn, e := w.r.ReadAt(w.buf, off)
		w.buf = w.buf[:nn]
		nn = copy(b[n:], w.buf)
		n += nn
		if n == len(b) {
			return n, nil
		}
		if e == nil {
			e = io.ErrUnexpectedEOF
		}
		return n, e
	}
	nn, e := w.r.ReadAt(b[n:], off)
	n += nn
	if n == len(b) && n <= w.capacity {
		w.buf = append(w.buf[:0], b[:n]...)
		w.at = o
	}
	return n, e
}
func TestFlatPageReadCacheReference5087(t *testing.T) {
	list, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5087"), "studies/5087/out/source.paths"))
	if e != nil {
		t.Fatal(e)
	}
	defer list.Close()
	sc := bufio.NewScanner(list)
	for sc.Scan() {
		path := sc.Text()
		if !filepath.IsAbs(path) {
			path = filepath.Join(os.Getenv("ZS_ROOT5087"), path)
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
		var counts [3]int64
		var calls [3]int64
		var duration [3]time.Duration
		var alloc [3]uint64
		var supported, refused int
		for gi := range meta.RowGroups {
			for ci := range meta.RowGroups[gi].Chunks {
				c := &meta.RowGroups[gi].Chunks[ci]
				var want *pqFlat
				var wantErr error
				for cycle := 0; cycle < 3; cycle++ {
					for offset := 0; offset < 3; offset++ {
						arm := (cycle + offset) % 3
						rr := &pqCount5087{r: f}
						var rd io.ReaderAt = rr
						if arm != 0 {
							rd = &pqWindow5087{r: rr, start: c.Start, end: c.End, capacity: map[int]int{1: 4096, 2: 16384}[arm], prefetch: arm == 2}
						}
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						v, e := pqDecodeFlat(rd, meta, c)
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
func TestFlatPageReadCacheBounds5087(t *testing.T) {
	b := bytes.Repeat([]byte("abcdefghijklmnopqrstuvwxyz"), 4096)
	for _, prefetch := range []bool{false, true} {
		r := &pqWindow5087{r: bytes.NewReader(b), start: 10, end: int64(len(b) - 10), capacity: 4096, prefetch: prefetch}
		for _, q := range [][2]int64{{10, 512}, {15, 40}, {60, 12000}, {12060, 10}, {12055, 512}, {int64(len(b) - 40), 30}, {0, 10}, {int64(len(b) - 3), 9}} {
			a, c := make([]byte, q[1]), make([]byte, q[1])
			n, e := r.ReadAt(a, q[0])
			m, f := bytes.NewReader(b).ReadAt(c, q[0])
			if n != m || (e == nil) != (f == nil) || !bytes.Equal(a[:n], c[:m]) {
				t.Fatal(q, n, m, e, f)
			}
		}
	}
}
