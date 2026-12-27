package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"hash"
	"io"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

type hashWriter2128 struct {
	h hash.Hash
	n int64
}

func (w *hashWriter2128) Write(p []byte) (int, error) {
	n, e := w.h.Write(p)
	w.n += int64(n)
	return n, e
}
func TestBacklogNativeWindowCorpusSelectedSpans2128(t *testing.T) {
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
		c, e := s.CorpusBuild(ctx, CorpusBuild{Version: corpusAPI, Tree: newUUIDv7(), Create: true, Sources: []CorpusSource{{Tree: root.Tree, Gen: root.Gen}}, Samples: mode, Split: &CorpusSplit{By: "hash", Seed: "window-multi", Parts: []CorpusShare{{Name: "train", Weight: 4}, {Name: "validation", Weight: 1}}}})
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
		}{{"head1", CorpusPlan{Shuffle: "window", Window: 3, Seed: "a", Epoch: 1}, 0, 1, 3}, {"middle5", CorpusPlan{Shuffle: "window", Window: 2, Seed: "b", Epoch: 2}, c.middle, 5, 3}, {"rank-small", CorpusPlan{Shuffle: "window", Window: 4, Seed: "a", Rank: 2, World: 4}, 3, 3, 2}, {"split-small", CorpusPlan{Shuffle: "window", Window: 2, Seed: "split", Split: "validation"}, 1, 4, 2}, {"full-window", CorpusPlan{Shuffle: "window", Window: 2, Seed: "full"}, 0, -1, 1}, {"canonical-control", CorpusPlan{}, 0, 3, 1}, {"global-control", CorpusPlan{Shuffle: "global", Seed: "a"}, 3, 5, 1}} {
			t.Run(c.name+"/"+q.name, func(t *testing.T) {
				var ids0 []string
				for _, candidate := range []bool{false, true} {
					g, e := s.cpOpen(c.b.Tree, c.b.Generation)
					must(e)
					var ids []string
					var total, peak int64
					g.flush = func() error { total += g.held; peak = max(peak, g.held); return nil }
					fn := func(_ int64, r *cpRec) error {
						data, e := g.sample(r)
						if e != nil {
							return e
						}
						if cpSampleID(cpNames(r), data) != r.id {
							t.Fatal("native exact sample")
						}
						ids = append(ids, hex.EncodeToString(r.id[:]))
						return nil
					}
					if candidate {
						must(g.walk(ctx, q.p, q.from, q.count, fn))
					} else {
						must(g.stockWalk2128(ctx, q.p, q.from, q.count, fn))
					}
					if !candidate {
						ids0 = ids
					} else if !slices.Equal(ids0, ids) {
						t.Fatal("actual plan order changed")
					}
					g.close()
					t.Logf("actual %s/%s candidate=%t samples=%d held-total=%d peak=%d", c.name, q.name, candidate, len(ids), total, peak)
				}
				var oracle [32]byte
				var size int64
				for pair := 0; pair < q.pairs; pair++ {
					for step := 0; step < 2; step++ {
						candidate := (pair+step)%2 != 0
						w := &hashWriter2128{h: sha256.New()}
						runtime.GC()
						var m0, m1 runtime.MemStats
						runtime.ReadMemStats(&m0)
						start := time.Now()
						query := CorpusQuery{Tree: c.b.Tree, Generation: c.b.Generation, Plan: q.p, From: q.from, Count: q.count, Meta: true}
						if candidate {
							must(s.CorpusStream(ctx, query, w, nil))
						} else {
							must(s.stockCorpusStream2128(ctx, query, w, nil))
						}
						runtime.ReadMemStats(&m1)
						var h [32]byte
						w.h.Sum(h[:0])
						if pair == 0 && step == 0 {
							oracle, size = h, w.n
						} else if h != oracle || w.n != size {
							t.Fatal("exact native stream")
						}
						t.Logf("actual %s/%s pair=%d candidate=%t wall=%d alloc=%d tar=%d", c.name, q.name, pair, candidate, time.Since(start).Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc, w.n)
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
