package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"math/rand"
	"os"
	"runtime"
	"runtime/metrics"
	"testing"
	"time"
)

type resultWriter2133 struct {
	h hash.Hash
	n int64
}

func (w *resultWriter2133) Write(p []byte) (int, error) {
	n, e := w.h.Write(p)
	w.n += int64(n)
	return n, e
}
func peak2133(call func() error) (uint64, uint64, time.Duration, error) {
	runtime.GC()
	var m0, m1 runtime.MemStats
	runtime.ReadMemStats(&m0)
	read := func() uint64 {
		v := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
		metrics.Read(v)
		return v[0].Value.Uint64()
	}
	base := read()
	done := make(chan struct{})
	out := make(chan uint64, 1)
	go func() {
		peak := base
		tick := time.NewTicker(2 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-tick.C:
				peak = max(peak, read())
			case <-done:
				out <- max(peak, read())
				return
			}
		}
	}()
	start := time.Now()
	e := call()
	wall := time.Since(start)
	close(done)
	peak := <-out
	runtime.ReadMemStats(&m1)
	return peak - base, m1.TotalAlloc - m0.TotalAlloc, wall, e
}
func TestBacklogNativeGlobalCorpusBatchBudget2133(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	ctx := context.Background()
	create := func(files map[string]io.Reader, mode string) *CorpusBuilt {
		root, e := s.FileTreeCreate()
		must(e)
		w, e := s.FileTreeOpen(root.Tree, root.Gen)
		must(e)
		buf := make([]byte, 1<<20)
		for name, rd := range files {
			f, e := w.OpenFile(name, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
			must(e)
			off := int64(0)
			for {
				n, e := rd.Read(buf)
				if n > 0 {
					m, x := f.WriteAt(buf[:n], off)
					must(x)
					if m != n {
						t.Fatal("native source short")
					}
					off += int64(n)
				}
				if e == io.EOF {
					break
				}
				must(e)
			}
			must(f.Close())
		}
		root, e = w.Commit()
		must(e)
		must(w.Close())
		b, e := s.CorpusBuild(ctx, CorpusBuild{Version: corpusAPI, Tree: newUUIDv7(), Create: true, Sources: []CorpusSource{{Tree: root.Tree, Gen: root.Gen}}, Samples: mode})
		must(e)
		return b
	}
	// A 144MiB logical real native corpus, mostly shared source bytes, unique
	// sample tails. It stresses payload retention, not physical disk capacity.
	base := make([]byte, 3<<20)
	rand.New(rand.NewSource(2133)).Read(base)
	files := map[string]io.Reader{}
	for i := range 48 {
		tail := []byte(fmt.Sprintf("actual-native-sample-%06d", i))
		files[fmt.Sprintf("sample-%03d.bin", i)] = io.MultiReader(bytes.NewReader(base[:len(base)-len(tail)]), bytes.NewReader(tail))
	}
	large := create(files, "files")
	if large.Samples != 48 {
		t.Fatal("native sample count")
	}
	var many []io.Reader
	for range 23 {
		many = append(many, bytes.NewReader(base))
	}
	single := create(map[string]io.Reader{"huge.bin": io.MultiReader(many...)}, "files")
	if single.Samples != 1 {
		t.Fatal("native oversized individual")
	}
	real, e := os.Open("/tmp/zs-resume/studies/2088/real.tar")
	must(e)
	small := create(map[string]io.Reader{"real.tar": real}, "tar")
	must(real.Close())
	// Independently sized actual source slices exercise a second unequal-size geometry.
	actual, e := os.ReadFile("/tmp/zs-base219/zeros3.go")
	must(e)
	sh := sha256.Sum256(actual)
	if hex.EncodeToString(sh[:]) != "f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890" {
		t.Fatal("actual pinned source")
	}
	mixed := map[string]io.Reader{}
	for i := range 30 {
		n := (1 + i%7) << 20
		off := (i * 65537) % (len(actual) - n)
		mixed[fmt.Sprintf("actual-%02d.bin", i)] = bytes.NewReader(actual[off : off+n])
	}
	skew := create(mixed, "files")
	if skew.Samples != 30 {
		t.Fatal("actual unequal native samples", skew)
	}
	for _, q := range []struct {
		name  string
		b     *CorpusBuilt
		plan  CorpusPlan
		pairs int
	}{{"large-global", large, CorpusPlan{Shuffle: "global", Seed: "native", Epoch: 4}, 3}, {"large-canonical", large, CorpusPlan{}, 1}, {"large-window", large, CorpusPlan{Shuffle: "window", Seed: "native", Window: 2}, 1}, {"single-over-budget", single, CorpusPlan{Shuffle: "global"}, 1}, {"real-small", small, CorpusPlan{Shuffle: "global"}, 2}, {"actual-skew", skew, CorpusPlan{Shuffle: "global", Seed: "mixed-sizes"}, 3}} {
		t.Run(q.name, func(t *testing.T) {
			var oracle [32]byte
			var n int64
			for pair := 0; pair < q.pairs; pair++ {
				for step := 0; step < 2; step++ {
					candidate := (pair+step)%2 != 0
					w := &resultWriter2133{h: sha256.New()}
					query := CorpusQuery{Tree: q.b.Tree, Generation: q.b.Generation, Plan: q.plan, Count: -1, Meta: true}
					peak, alloc, wall, e := peak2133(func() error {
						if candidate {
							return s.CorpusStream(ctx, query, w, nil)
						}
						return s.stockCorpusStream2133(ctx, query, w, nil)
					})
					must(e)
					var h [32]byte
					w.h.Sum(h[:0])
					if pair == 0 && step == 0 {
						oracle, n = h, w.n
					} else if oracle != h || n != w.n {
						t.Fatal("complete native tar identity")
					}
					t.Logf("actual %s pair=%d candidate=%t sampled-heap-above-baseline=%d alloc=%d wall=%d tar=%d", q.name, pair, candidate, peak, alloc, wall.Nanoseconds(), w.n)
				}
			}
		})
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
