package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogCanonicalCorpusSelectedSpans2114(t *testing.T) {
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
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	f, e := w.OpenFile("real.tar", os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
	must(e)
	src, e := os.Open("/tmp/zs-resume/studies/2088/real.tar")
	must(e)
	buf := make([]byte, 1<<20)
	at := int64(0)
	for {
		n, e := src.Read(buf)
		if n > 0 {
			m, x := f.WriteAt(buf[:n], at)
			must(x)
			if m != n {
				t.Fatal("source write")
			}
			at += int64(n)
		}
		if e == io.EOF {
			break
		}
		must(e)
	}
	must(src.Close())
	must(f.Close())
	root, e = w.Commit()
	must(e)
	must(w.Close())
	corpus, e := s.CorpusBuild(ctx, CorpusBuild{Version: corpusAPI, Tree: newUUIDv7(), Create: true, Sources: []CorpusSource{{Tree: root.Tree, Gen: root.Gen}}, Samples: "tar", Split: &CorpusSplit{By: "hash", Seed: "real-canonical", Parts: []CorpusShare{{Name: "train", Weight: 4}, {Name: "validation", Weight: 1}}}})
	must(e)
	if corpus.Samples != 55 {
		t.Fatal("actual producer count", corpus.Samples)
	}
	for _, q := range []struct {
		name        string
		plan        CorpusPlan
		from, count int64
	}{{"full", CorpusPlan{}, 0, -1}, {"first", CorpusPlan{}, 0, 1}, {"middle", CorpusPlan{}, 25, 1}, {"last", CorpusPlan{}, 54, 1}, {"eight", CorpusPlan{}, 17, 8}, {"zero", CorpusPlan{}, 0, 0}, {"rank-small", CorpusPlan{Rank: 2, World: 4}, 2, 2}, {"rank-full", CorpusPlan{Rank: 2, World: 4}, 0, -1}, {"split", CorpusPlan{Split: "validation"}, 2, 3}, {"window", CorpusPlan{Shuffle: "window", Seed: "a", Epoch: 9, Window: 2}, 1, 5}, {"global", CorpusPlan{Shuffle: "global", Seed: "a", Epoch: 9}, 2, 5}} {
		t.Run(q.name, func(t *testing.T) {
			// Actual native g.sample uses the selected exact page spans. Observe
			// bytes held at flush before the page is dropped, not provider requests.
			var stockIDs []string
			for _, candidate := range []bool{false, true} {
				g, e := s.cpOpen(corpus.Tree, corpus.Generation)
				must(e)
				var total, peak int64
				var ids []string
				g.flush = func() error { total += g.held; peak = max(peak, g.held); return nil }
				call := func(pos int64, r *cpRec) error {
					x, e := g.sample(r)
					if e != nil {
						return e
					}
					if cpSampleID(cpNames(r), x) != r.id {
						t.Fatal("exact sample ID")
					}
					ids = append(ids, hex.EncodeToString(r.id[:]))
					return nil
				}
				if candidate {
					must(g.walk(ctx, q.plan, q.from, q.count, call))
				} else {
					must(g.stockWalk2114(ctx, q.plan, q.from, q.count, call))
				}
				if !candidate {
					stockIDs = ids
				} else if !bytes.Equal([]byte(join2114(stockIDs)), []byte(join2114(ids))) {
					t.Fatal("native selected order")
				}
				t.Logf("actual %s candidate=%t samples=%d page-span-held-total=%d peak=%d", q.name, candidate, len(ids), total, peak)
				g.close()
			}
			var oracle [32]byte
			var size int
			for pair := 0; pair < 3; pair++ {
				for step := 0; step < 2; step++ {
					candidate := (pair+step)%2 != 0
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					start := time.Now()
					var b bytes.Buffer
					query := CorpusQuery{Tree: corpus.Tree, Generation: corpus.Generation, Plan: q.plan, From: q.from, Count: q.count, Meta: true}
					if candidate {
						must(s.CorpusStream(ctx, query, &b, nil))
					} else {
						must(s.stockCorpusStream2114(ctx, query, &b, nil))
					}
					runtime.ReadMemStats(&m1)
					h := sha256.Sum256(b.Bytes())
					if pair == 0 && step == 0 {
						oracle, size = h, b.Len()
					} else if h != oracle || b.Len() != size {
						t.Fatal("native tar output exact")
					}
					t.Logf("actual %s pair=%d candidate=%t wall=%d alloc=%d tar=%d", q.name, pair, candidate, time.Since(start).Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc, b.Len())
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
func join2114(a []string) string {
	var b bytes.Buffer
	for _, x := range a {
		b.WriteString(x)
		b.WriteByte('\n')
	}
	return b.String()
}
