package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

type l43Meter struct {
	io.ReaderAt
	n, c atomic.Int64
}

func (m *l43Meter) ReadAt(p []byte, o int64) (int, error) {
	n, e := m.ReaderAt.ReadAt(p, o)
	m.n.Add(int64(n))
	m.c.Add(1)
	return n, e
}
func (m *l43Meter) Reset() { m.n.Store(0); m.c.Store(0) }
func l43OK(t testing.TB, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func l43Log(t testing.TB, m map[string]any) { b, e := json.Marshal(m); l43OK(t, e); t.Log(string(b)) }
func l43Contents() []byte {
	var output bytes.Buffer
	r := rand.New(rand.NewPCG(46717, 99))
	for output.Len() < 3<<20 {
		fmt.Fprintf(&output, "actor: class_%04d user_%06d match_%05d environment_%d source_%d error=%x\n", r.IntN(8192), r.IntN(1<<18), r.IntN(2048), r.IntN(16), r.IntN(32), r.Uint32())
	}
	return output.Bytes()
}
func l43Object(t testing.TB, kind string) (data []byte, exe bool) {
	t.Helper()
	if kind == "exe" || kind == "gofmt" {
		name := "linux-amd64-v2-linked.bin"
		if kind == "gofmt" {
			name = "gofmt-holdout.bin"
		}
		p := filepath.Join(os.Getenv("LR43_FIXTURES"), name)
		b, e := os.ReadFile(p)
		l43OK(t, e)
		return b, true
	}
	plain := l43Contents()
	var b bytes.Buffer
	if kind == "gzip" {
		w, _ := gzip.NewWriterLevel(&b, 6)
		w.ModTime = time.Unix(1700000000, 0)
		w.Name = "seek-trace.dat"
		_, e := w.Write(plain)
		l43OK(t, e)
		l43OK(t, w.Close())
		return b.Bytes(), false
	}
	m := uint16(zip.Store)
	if kind == "zip-deflate" {
		m = zip.Deflate
	}
	w := zip.NewWriter(&b)
	f, e := w.CreateHeader(&zip.FileHeader{Name: "trace.dat", Method: m})
	l43OK(t, e)
	_, e = f.Write(plain)
	l43OK(t, e)
	l43OK(t, w.Close())
	return b.Bytes(), false
}

type l43Case struct {
	name  string
	raw   []byte
	call  *repCall
	meter *l43Meter
}

func l43Open(t testing.TB, kind string) l43Case {
	t.Helper()
	data, exe := l43Object(t, kind)
	s, e := OpenStore(t.TempDir())
	l43OK(t, e)
	t.Cleanup(func() { s.Close() })
	man := manifestV1{ManifestUUID: "lr43-" + kind, TotalLength: int64(len(data)), ObjectSHA256: fmt.Sprintf("%x", sha256.Sum256(data))}
	root, c, e := s.repConstructCanon(man, bytes.NewReader(data), 0, nil, exe)
	l43OK(t, e)
	t.Cleanup(func() { c.close() })
	m := &l43Meter{ReaderAt: c.File}
	env := &repEnv{Src: s.newRepSource(root.Descs, nil), Limits: repProdLimits, Cache: newRepReadCache(64 << 20),
		Body: func(h [32]byte, n int64) (io.ReaderAt, error) {
			if h == c.SHA && n == c.Size {
				return m, nil
			}
			return nil, errRepMissing
		}}
	call, e := env.open(root.Rep)
	l43OK(t, e)
	if n, h, e := env.reconstruct(root.Rep, io.Discard); e != nil || n != int64(len(data)) || h != sha256.Sum256(data) {
		t.Fatalf("native case %s proof: %d %x %v", kind, n, h, e)
	}
	return l43Case{kind, data, call, m}
}

type l43Query struct{ a, n int64 }

func (x l43Case) read(t testing.TB, q l43Query, cache *winCache, repeats int) (ns, body, calls int64) {
	t.Helper()
	durs := make([]int64, 0, repeats)
	for range repeats {
		x.call.work = nil
		x.meter.Reset()
		start := time.Now()
		var w bytes.Buffer
		if cache == nil {
			f, e := repRangeReader(x.call, q.a, q.n)
			l43OK(t, e)
			if f == nil {
				t.Fatal("no native range reader")
			}
			l43OK(t, f(&w))
		} else {
			l43OK(t, winRangeReader(cache, x.call, q.a, q.n)(&w))
		}
		durs = append(durs, time.Since(start).Nanoseconds())
		if !bytes.Equal(w.Bytes(), x.raw[q.a:q.a+q.n]) {
			t.Fatalf("%s %d+%d differs", x.name, q.a, q.n)
		}
	}
	slices.Sort(durs)
	return durs[len(durs)/2], x.meter.n.Load(), x.meter.c.Load()
}
func TestLR43NativeCosts(t *testing.T) {
	for _, kind := range []string{"exe", "gofmt", "gzip", "zip-stored", "zip-deflate"} {
		if only := os.Getenv("LR43_KIND"); only != "" && only != kind {
			continue
		}
		t.Run(kind, func(t *testing.T) {
			x := l43Open(t, kind)
			for _, slot := range []int64{2, 4, 7} {
				for _, n := range []int64{128, 1024, 4096, 8192, 16384} {
					for _, rel := range []int64{0, winSize / 2} {
						if rel+n > winSize || (slot+1)*winSize > int64(len(x.raw)) {
							continue
						}
						q := l43Query{slot*winSize + rel, n}
						ns, b, c := x.read(t, q, nil, 3)
						wn, wb, wc := x.read(t, l43Query{slot * winSize, winSize}, nil, 3)
						w := newWinCache(2 << 20)
						_, _, _ = x.read(t, q, w, 1)
						_, _, _ = x.read(t, q, w, 1)
						h, _, _ := x.read(t, q, w, 3)
						l43Log(t, map[string]any{"type": "cost", "kind": kind, "slot": slot, "rel": rel, "n": n, "direct_ns": ns, "direct_B": b, "direct_calls": c, "fill_ns": wn, "fill_B": wb, "fill_calls": wc, "hit_ns": h})
					}
				}
			}
		})
	}
}
func l43Trace(shape string, maxKey int) []l43Query {
	var q []l43Query
	at := func(k int, r, n int64) { q = append(q, l43Query{int64(2+k%maxKey)*winSize + r, n}) }
	switch shape {
	case "twice":
		for k := 0; k < 16; k++ {
			at(k, 256, 128)
			at(k, 256, 128)
		}
	case "hot":
		for round := 0; round < 16; round++ {
			for k := 0; k < 5; k++ {
				at(k, 512, 1024)
			}
		}
	case "mix":
		for k := 0; k < 26; k++ {
			at(k+5, 256, 128)
			at(k+5, 256, 128)
			for j := 0; j < 3; j++ {
				at(j, 512+int64(k%2)*4096, 1024)
			}
		}
	case "phase":
		for round := 0; round < 32; round++ {
			for k := 0; k < 5; k++ {
				base := 0
				if round >= 16 {
					base = 9
				}
				at(base+k, 256+int64(round%2)*4096, 1024)
			}
		}
	case "wide":
		for k := 0; k < 14; k++ {
			for range 4 {
				at(k, 3500, 8192)
			}
		}
	}
	return q
}
func TestLR43NativeTrace(t *testing.T) {
	for _, kind := range []string{"exe", "gofmt", "gzip", "zip-stored", "zip-deflate"} {
		if which := os.Getenv("LR43_KIND"); which != "" && which != kind {
			continue
		}
		t.Run(kind, func(t *testing.T) {
			x := l43Open(t, kind)
			keys := int(int64(len(x.raw))/winSize) - 3
			if keys < 1 {
				t.Fatal("fixture has too few windows")
			}
			for _, budget := range []int64{0, 256 << 10, 1 << 20} {
				for _, shape := range []string{"twice", "hot", "mix", "phase", "wide"} {
					if only := os.Getenv("LR43_SHAPE"); only != "" && only != shape {
						continue
					}
					q := l43Trace(shape, keys)
					var w *winCache
					if budget != 0 {
						w = newWinCache(budget)
					}
					sum, body, calls := int64(0), int64(0), int64(0)
					for _, p := range q {
						n, b, c := x.read(t, p, w, 1)
						sum += n
						body += b
						calls += c
					}
					line := map[string]any{"type": "trace", "kind": kind, "shape": shape, "budget": budget, "n": len(q), "ns": sum, "body_B": body, "calls": calls}
					if w != nil {
						line["hits"] = w.st.hits.Load()
						line["misses"] = w.st.misses.Load()
						line["joins"] = w.st.joins.Load()
						line["bypass"] = w.st.bypass.Load()
						line["evictions"] = w.st.evict.Load()
						line["decoded_B"] = w.st.decoded.Load()
						var live int64
						for i := range w.sh {
							live += w.sh[i].tot
						}
						line["resident_B"] = live
						if live > budget {
							t.Fatal("window budget exceeded")
						}
					}
					l43Log(t, line)
				}
			}
		})
	}
}
