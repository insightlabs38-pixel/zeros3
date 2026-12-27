package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogGlobalPrefixLargeRetention2153(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	src, e := os.ReadFile("/tmp/zs-base219/zeros3.go")
	must(e)
	sh := sha256.Sum256(src)
	if hex.EncodeToString(sh[:]) != "f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890" {
		t.Fatal("pinned full actual source")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	f, e := w.OpenFile("owner-source.go", os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
	must(e)
	for off := 0; off < len(src); {
		end := min(off+1<<20, len(src))
		n, e := f.WriteAt(src[off:end], int64(off))
		must(e)
		if n != end-off {
			t.Fatal("exact write")
		}
		off = end
	}
	must(f.Close())
	root, e = w.Commit()
	must(e)
	must(w.Close())
	c, e := s.CorpusBuild(ctx, CorpusBuild{Version: corpusAPI, Tree: newUUIDv7(), Create: true, Sources: []CorpusSource{{Tree: root.Tree, Gen: root.Gen}}, Samples: "lines", Split: &CorpusSplit{By: "hash", Seed: "full-source", Parts: []CorpusShare{{Name: "train", Weight: 4}, {Name: "validation", Weight: 1}}}})
	must(e)
	if c.Samples < 100000 || c.Pages < 10 {
		t.Fatal("large actual source corpus", c)
	}
	for _, p := range []struct {
		name        string
		plan        CorpusPlan
		from, count int64
	}{{"first", CorpusPlan{Shuffle: "global", Seed: "large", World: 1}, 0, 10}, {"rank-middle", CorpusPlan{Shuffle: "global", Seed: "rank", Epoch: 3, World: 8, Rank: 6}, 100, 10}, {"split", CorpusPlan{Shuffle: "global", Seed: "split", World: 1, Split: "validation"}, 10, 20}} {
		t.Run(p.name, func(t *testing.T) {
			var expected []string
			limit := cpGlobalPrefix(p.from, p.count, int64(p.plan.Rank), int64(p.plan.World), c.Samples)
			if limit == 0 {
				t.Fatal("actual bounded query")
			}
			for pair := 0; pair < 2; pair++ {
				for step := 0; step < 2; step++ {
					bounded := (pair+step)%2 != 0
					g, e := s.cpOpen(c.Tree, c.Generation)
					must(e)
					names := g.sourceNames()
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					start := time.Now()
					var all cpPrefixHeap
					var ord int64
					for i := range g.head.Pages {
						l, e := g.page(i)
						must(e)
						for _, r := range l {
							if p.plan.Split != "" && g.head.Split.of(r, names) != p.plan.Split {
								continue
							}
							x := cpKeyed{cpOrderKey(p.plan.Seed, p.plan.Epoch, hex.EncodeToString(r.id[:])), ord, r}
							if bounded {
								all.offer(x, limit)
							} else {
								all = append(all, x)
							}
							ord++
						}
					}
					scan := time.Since(start)
					// Isolate live native decoded record retention before the sort, not total host RSS.
					runtime.GC()
					runtime.ReadMemStats(&after)
					live := int64(after.HeapAlloc) - int64(before.HeapAlloc)
					cpSortKeyed(all)
					n := min(int(limit), len(all))
					var ids []string
					for _, x := range all[:n] {
						ids = append(ids, hex.EncodeToString(x.rec.id[:])+":"+x.rec.key)
					}
					if len(expected) == 0 {
						expected = ids
					} else if !slices.Equal(expected, ids) {
						t.Fatal("exact prefix including tie ordinal")
					}
					if bounded && int64(len(all)) > limit {
						t.Fatal("physical retention bound")
					}
					t.Logf("actual %s candidate=%t pair=%d samples=%d retained-records=%d cap=%d heap-delta=%d scan=%v total-alloc=%d", p.name, bounded, pair, ord, len(all), limit, live, scan, after.TotalAlloc-before.TotalAlloc)
					// Do not hold stock graph across paired observations; only digest/key strings remain.
					runtime.KeepAlive(all)
					g.close()
				}
			}
			// Actual native production plan and bytes in the same generation.
			var out bytes.Buffer
			must(s.CorpusStream(ctx, CorpusQuery{Tree: c.Tree, Generation: c.Generation, Plan: p.plan, From: p.from, Count: p.count, Format: "index"}, &out, nil))
			if out.Len() == 0 {
				t.Fatal("actual index")
			}
			must(s.CorpusStream(ctx, CorpusQuery{Tree: c.Tree, Generation: c.Generation, Plan: p.plan, From: p.from, Count: p.count, Meta: true}, io.Discard, nil))
		})
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
