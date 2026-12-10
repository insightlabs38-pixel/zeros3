package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"reflect"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func ma1038Corpus(t testing.TB, file string, n int) []byte {
	t.Helper()
	f, e := os.Open("../../ma808/inputs/" + file)
	if e != nil {
		t.Fatal(e)
	}
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	b, e := io.ReadAll(io.LimitReader(g, int64(n)))
	g.Close()
	f.Close()
	if e != nil {
		t.Fatal(e)
	}
	if len(b) < n {
		v := len(b)
		b = append(b, make([]byte, n-v)...)
		for i := v; i < n; {
			i += copy(b[i:], b[:v])
		}
	}
	return b
}

type ma1038Short struct {
	b  []byte
	at int64
}

func (r ma1038Short) ReadAt(dst []byte, off int64) (int, error) {
	if off >= r.at {
		return 0, io.ErrUnexpectedEOF
	}
	return bytes.NewReader(r.b).ReadAt(dst, off)
}
func TestMA1038Exact(t *testing.T) {
	b := ma1038Corpus(t, "libarchive.tar.gz", 4<<20)
	data := [][]byte{nil, b[:14], b[:1<<20], b[:(2<<20)+17], b, bytes.Repeat([]byte("012group"), 345811)}
	for j, a := range data {
		for _, w := range []int{4, 16, 64} {
			for _, workers := range []int{1, 4, 9} {
				p := dwDcoreDefaultParams()
				p.Window = w
				p.MaxAnchors = 1 << 17
				h := sha256.Sum256(a)
				var known *[32]byte
				if (j+w+workers)%2 == 0 {
					known = &h
				}
				r := bytes.NewReader(a)
				stock, e := ma1038Stock(r, int64(len(a)), p, workers, known)
				if e != nil || stock.SHA != h {
					t.Fatalf("stock problem %v", e)
				}
				for _, mode := range []int{3} {
					trial, e := dwDcoreBuildWIndex(r, int64(len(a)), p, workers, known)
					if e != nil || !reflect.DeepEqual(trial, stock) {
						t.Fatalf("table j=%d w=%d workers=%d mode=%d differs %v", j, w, workers, mode, e)
					}
					if w == 16 && workers == 4 && j >= 3 {
						q := dwDcoreDefaultWParams()
						q.Anchor = p
						q.Workers = 2
						q.Window = 256 << 10
						q.Segment = 32 << 10
						q.Coded = true
						y := append([]byte(nil), a[:min(len(a), 800<<10)]...)
						for i := 29; i < len(y); i += 5113 {
							y[i] ^= 17
						}
						yr := bytes.NewReader(y)
						var baseline, out bytes.Buffer
						_, e = dwDcoreWEncode(&baseline, yr, int64(len(y)), r, int64(len(a)), stock, q)
						if e != nil {
							t.Fatal(e)
						}
						_, e = dwDcoreWEncode(&out, yr, int64(len(y)), r, int64(len(a)), trial, q)
						if e != nil || !bytes.Equal(baseline.Bytes(), out.Bytes()) {
							t.Fatalf("encoded bytes mismatch %v", e)
						}
					}
				}
			}
		}
	}
	for _, at := range []int64{0, 1 << 20, 2 << 20} {
		p := dwDcoreDefaultParams()
		p.MaxAnchors = 1 << 15
		for _, w := range []int{1, 4} {
			for range 1 {
				x, e := dwDcoreBuildWIndex(ma1038Short{b, at}, int64(len(b)), p, w, nil)
				if x != nil || !errors.Is(e, io.ErrUnexpectedEOF) {
					t.Fatalf("read error lost: %v %v", x != nil, e)
				}
			}
		}
	}
}

func TestMA1038Memory(t *testing.T) {
	for _, name := range []string{"git", "random"} {
		var b []byte
		if name == "git" {
			b = ma1038Corpus(t, "git.tar.gz", 96<<20)
		} else {
			b = make([]byte, 96<<20)
			r := rand.New(rand.NewSource(1447))
			r.Read(b)
		}
		r := bytes.NewReader(b)
		sha := sha256.Sum256(b)
		for _, wk := range []int{1, 4} {
			for _, mode := range []int{-1, 3, -1} {
				p := dwDcoreDefaultParams()
				p.MaxAnchors = 1 << 20
				runtime.GC()
				var m, n runtime.MemStats
				runtime.ReadMemStats(&m)
				var maxHeap atomic.Uint64
				done, finished := make(chan struct{}), make(chan struct{})
				go func() {
					defer close(finished)
					tick := time.NewTicker(5 * time.Millisecond)
					defer tick.Stop()
					for {
						select {
						case <-tick.C:
							var s runtime.MemStats
							runtime.ReadMemStats(&s)
							if s.HeapAlloc > maxHeap.Load() {
								maxHeap.Store(s.HeapAlloc)
							}
						case <-done:
							return
						}
					}
				}()
				began := time.Now()
				var x *dwDcoreWIndex
				var e error
				if mode < 0 {
					x, e = ma1038Stock(r, int64(len(b)), p, wk, &sha)
				} else {
					x, e = dwDcoreBuildWIndex(r, int64(len(b)), p, wk, &sha)
				}
				ns := time.Since(began).Nanoseconds()
				close(done)
				<-finished
				runtime.ReadMemStats(&n)
				if e != nil {
					t.Fatal(e)
				}
				peak := max(n.HeapAlloc, maxHeap.Load()) - m.HeapAlloc
				t.Logf("MA1038 cohort=%s work=%d mode=%d ns=%d bytes=%d allocs=%d peak_delta=%d table=%d anchors=%d reads=%d", name, wk, mode, ns, n.TotalAlloc-m.TotalAlloc, n.Mallocs-m.Mallocs, peak, len(x.table)*8, x.Anchors, x.BuildReads)
				runtime.KeepAlive(x)
			}
		}
	}
}

var ma1038X *dwDcoreWIndex

func BenchmarkMA1038File(b *testing.B) {
	raw := ma1038Corpus(b, "git.tar.gz", 53<<20)
	f, e := os.CreateTemp(b.TempDir(), "base")
	if e != nil {
		b.Fatal(e)
	}
	defer f.Close()
	if _, e = f.Write(raw); e != nil {
		b.Fatal(e)
	}
	h := sha256.Sum256(raw)
	p := dwDcoreDefaultParams()
	p.MaxAnchors = 1 << 19
	for j, m := range []int{-1, 3, -1} {
		b.Run(fmt.Sprintf("%d-mode%d", j, m), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(raw)))
			for b.Loop() {
				if m < 0 {
					ma1038X, e = ma1038Stock(f, int64(len(raw)), p, 4, &h)
				} else {
					ma1038X, e = dwDcoreBuildWIndex(f, int64(len(raw)), p, 4, &h)
				}
				if e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
