package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

var ma3718Mode int
var ma3718Raw atomic.Int64

type ma3718Writer struct {
	b             bytes.Buffer
	limit, writes int
	stop          error
}

func (w *ma3718Writer) Write(b []byte) (int, error) {
	w.writes++
	if w.writes == w.limit {
		return 0, w.stop
	}
	return w.b.Write(b)
}
func ma3718Fixture(t *testing.T, n int) []byte {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for i := 0; i < n; i++ {
		h := &zip.FileHeader{Name: fmt.Sprintf("lib/%06d.txt", i), Method: zip.Deflate, Comment: fmt.Sprintf("hash-%0200d", i)}
		f, e := w.CreateHeader(h)
		mustOK(t, e)
		_, e = f.Write(bytes.Repeat([]byte(fmt.Sprintf("entry %04d: exact material here\n", i)), 22))
		mustOK(t, e)
	}
	mustOK(t, w.Close())
	return b.Bytes()
}
func TestMA3718RawRoster(t *testing.T) {
	defer func() { ma3718Mode = 0 }()
	stop := errors.New("planned writer refusal")
	for _, family := range []string{"pydantic-core", "sqlglot", "dense", "serial"} {
		t.Run(family, func(t *testing.T) {
			var raw []byte
			if family == "dense" {
				raw = ma3718Fixture(t, 128)
			} else if family == "serial" {
				raw = ma3718Fixture(t, 1)
			} else {
				var e error
				raw, e = os.ReadFile(filepath.Join("..", "..", "lr934", "fixtures", family+".whl"))
				mustOK(t, e)
			}
			l := newAuthLab(t)
			_, c, _, done := f34ZipCall(t, l, "archive", raw)
			defer done()
			segs, e := zipParse(c)
			mustOK(t, e)
			trace := [][2]int64{{0, int64(len(raw))}}
			if len(segs) >= 12 {
				lo, hi := segs[2].out+1, segs[11].out+segs[11].outLen-1
				if hi <= lo {
					t.Fatal("invalid control geometry")
				}
				trace = append(trace, [2]int64{lo, hi - lo})
			}
			rounds := 5
			if os.Getenv("MA3718_RACE") == "1" {
				rounds = 1
			}
			for shape, q := range trace {
				for round := 0; round < rounds; round++ {
					arms := []int{0, 1, 2, 3}
					if round%2 != 0 {
						arms = []int{3, 2, 1, 0}
					}
					for _, a := range arms {
						ma3718Mode = a % 3
						ma3718Raw.Store(0)
						var b bytes.Buffer
						b.Grow(int(q[1]))
						var x, y runtime.MemStats
						runtime.ReadMemStats(&x)
						start := time.Now()
						mustOK(t, zipReadRange(c, q[0], q[1], &b))
						ns := time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&y)
						if !bytes.Equal(b.Bytes(), raw[q[0]:q[0]+q[1]]) {
							t.Fatal("reconstructed bytes changed")
						}
						routes := ma3718Raw.Load()
						if shape == 0 && ma3718Mode != 0 && ((len(segs) >= 8) != (routes > 0)) {
							t.Fatal("incorrect parallel route")
						}
						t.Logf("MA3718 price family=%s shape=%d r=%d arm=%d nseg=%d raw=%d ns=%d bytes=%d allocs=%d", family, shape, round, a, len(segs), routes, ns, y.TotalAlloc-x.TotalAlloc, y.Mallocs-x.Mallocs)
					}
				}
			}
			var prior []byte
			for _, a := range []int{0, 1, 2} {
				ma3718Mode = a
				w := &ma3718Writer{limit: 2, stop: stop}
				if e := zipReadRange(c, 0, int64(len(raw)), w); !errors.Is(e, stop) {
					t.Fatalf("ordered writer error: %v", e)
				}
				if a == 0 {
					prior = bytes.Clone(w.b.Bytes())
				}
				if !bytes.Equal(prior, w.b.Bytes()) || w.writes != 2 {
					t.Fatal("prefix at writer refusal changed")
				}
			}
			t.Log("MA3718 exact: complete and clipped views and ordered writer refusal")
		})
	}
}
