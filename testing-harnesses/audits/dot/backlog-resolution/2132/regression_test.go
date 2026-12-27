package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"hash"
	"io"
	"math"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

type hashWriter2132 struct {
	h hash.Hash
	n int64
}

func (w *hashWriter2132) Write(p []byte) (int, error) {
	n, e := w.h.Write(p)
	w.n += int64(n)
	return n, e
}
func TestBacklogNativeGlobalCorpusPrefix2132(t *testing.T) {
	// Deterministic tie control and exact overflow fallback.
	for _, limit := range []int64{1, 7, 128, 2048} {
		var h cpPrefixHeap
		var all []cpKeyed
		for i := 0; i < 10000; i++ {
			x := cpKeyed{k: uint64((i * 319) % 29), at: int64(i), rec: &cpRec{}}
			all = append(all, x)
			h.offer(x, limit)
		}
		cpSortKeyed(all)
		cpSortKeyed(h)
		if int64(len(h)) != limit || !slices.Equal(all[:limit], h) {
			t.Fatal("exact tied order")
		}
	}
	if cpGlobalPrefix(math.MaxInt64, 1, 0, 1, math.MaxInt64) != 0 ||
		cpGlobalPrefix(math.MaxInt64/2, 2, 0, 3, math.MaxInt64) != 0 ||
		cpGlobalPrefix(0, -1, 0, 1, 100) != 0 ||
		cpGlobalPrefix(0, 0, 0, 1, 100) != 0 || cpGlobalPrefix(3, 5, 2, 4, 300) != 31 {
		t.Fatal("bounded prefix arithmetic")
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	create := func(name, mode string, src io.Reader) *CorpusBuilt {
		root, e := s.FileTreeCreate()
		must(e)
		w, e := s.FileTreeOpen(root.Tree, root.Gen)
		must(e)
		f, e := w.OpenFile(name, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
		must(e)
		buf := make([]byte, 1<<20)
		at := int64(0)
		for {
			n, e := src.Read(buf)
			if n > 0 {
				m, x := f.WriteAt(buf[:n], at)
				must(x)
				if m != n {
					t.Fatal("native write")
				}
				at += int64(n)
			}
			if e == io.EOF {
				break
			}
			must(e)
		}
		must(f.Close())
		root, e = w.Commit()
		must(e)
		must(w.Close())
		c, e := s.CorpusBuild(ctx, CorpusBuild{Version: corpusAPI, Tree: newUUIDv7(), Create: true, Sources: []CorpusSource{{Tree: root.Tree, Gen: root.Gen}}, Samples: mode, Split: &CorpusSplit{By: "hash", Seed: "global-prefix", Parts: []CorpusShare{{Name: "train", Weight: 4}, {Name: "validation", Weight: 1}}}})
		must(e)
		return c
	}
	tar, e := os.Open("/tmp/zs-resume/studies/2088/real.tar")
	must(e)
	real := create("real.tar", "tar", tar)
	must(tar.Close())
	src, e := os.ReadFile("/tmp/zs-base219/zeros3.go")
	must(e)
	h := sha256.Sum256(src)
	if hex.EncodeToString(h[:]) != "f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890" {
		t.Fatal("owner source identity")
	}
	lines := bytes.SplitN(src, []byte{'\n'}, 20001)
	lineBody := bytes.Join(lines[:20000], []byte{'\n'})
	code := create("owner-source.txt", "lines", bytes.NewReader(lineBody))
	if code.Pages < 2 || code.Samples < 10000 {
		t.Fatal("actual multi-page source count", code)
	}
	for _, c := range []struct {
		name   string
		b      *CorpusBuilt
		middle int64
	}{{"real-tar", real, 15}, {"actual-source-lines", code, 1500}} {
		t.Logf("actual corpus %s samples=%d pages=%d", c.name, c.b.Samples, c.b.Pages)
		for _, q := range []struct {
			name        string
			p           CorpusPlan
			from, count int64
			pairs       int
		}{{"head1", CorpusPlan{Shuffle: "global", Seed: "a", Epoch: 1}, 0, 1, 3}, {"middle5", CorpusPlan{Shuffle: "global", Seed: "b", Epoch: 2}, c.middle, 5, 3}, {"rank-small", CorpusPlan{Shuffle: "global", Seed: "a", Rank: 2, World: 4}, 3, 3, 2}, {"split-small", CorpusPlan{Shuffle: "global", Seed: "split", Split: "validation"}, 1, 4, 2}, {"full-global", CorpusPlan{Shuffle: "global", Seed: "full"}, 0, -1, 1}, {"empty", CorpusPlan{Shuffle: "global", Seed: "a"}, 3, 0, 1}, {"beyond", CorpusPlan{Shuffle: "global", Seed: "a"}, c.b.Samples + 1, 5, 1}, {"canonical-control", CorpusPlan{}, 0, 3, 1}, {"window-control", CorpusPlan{Shuffle: "window", Window: 3, Seed: "a"}, 3, 5, 1}} {
			t.Run(c.name+"/"+q.name, func(t *testing.T) {
				var ids0 []string
				for _, candidate := range []bool{false, true} {
					g, e := s.cpOpen(c.b.Tree, c.b.Generation)
					must(e)
					var ids []string
					fn := func(pos int64, r *cpRec) error { ids = append(ids, hex.EncodeToString(r.id[:])+":"+r.key); return nil }
					if candidate {
						must(g.walk(ctx, q.p, q.from, q.count, fn))
					} else {
						must(g.stockWalk2132(ctx, q.p, q.from, q.count, fn))
					}
					if !candidate {
						ids0 = ids
					} else if !slices.Equal(ids0, ids) {
						t.Fatal("exact native order")
					}
					g.close()
				}
				var oracle [32]byte
				var size int64
				for pair := 0; pair < q.pairs; pair++ {
					for step := 0; step < 2; step++ {
						candidate := (pair+step)%2 != 0
						w := &hashWriter2132{h: sha256.New()}
						runtime.GC()
						var m0, m1 runtime.MemStats
						runtime.ReadMemStats(&m0)
						start := time.Now()
						query := CorpusQuery{Tree: c.b.Tree, Generation: c.b.Generation, Plan: q.p, From: q.from, Count: q.count, Meta: true}
						if candidate {
							must(s.CorpusStream(ctx, query, w, nil))
						} else {
							must(s.stockCorpusStream2132(ctx, query, w, nil))
						}
						runtime.ReadMemStats(&m1)
						var h [32]byte
						w.h.Sum(h[:0])
						if pair == 0 && step == 0 {
							oracle, size = h, w.n
						} else if h != oracle || w.n != size {
							t.Fatal("exact native stream")
						}
						rank, world := int64(q.p.Rank), int64(q.p.World)
						if world == 0 {
							world = 1
						}
						t.Logf("actual %s/%s pair=%d candidate=%t wall=%d alloc=%d tar=%d prefix=%d", c.name, q.name, pair, candidate, time.Since(start).Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc, w.n, cpGlobalPrefix(q.from, q.count, rank, world, c.b.Samples))
					}
				}
			})
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
