package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu2097() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogCrossCorpusMembership2097(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	tree := root.Tree
	w, e := s.FileTreeOpen(tree, root.Gen)
	must(e)
	must(w.MkdirAll("train", 0755))
	must(w.MkdirAll("validation", 0755))
	duplicate := []byte(`{"label":"shared-occurrence"}`)
	var stable bytes.Buffer
	stable.Write(duplicate)
	stable.WriteByte('\n')
	for i := 0; i < 8192; i++ {
		fmt.Fprintf(&stable, "{\"stable\":%d}\n", i)
	}
	put := func(w *FileTree, p string, b []byte) {
		t.Helper()
		f, e := w.OpenFile(p, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
		must(e)
		n, e := f.WriteAt(b, 0)
		must(e)
		if n != len(b) {
			t.Fatal("short input")
		}
		must(f.Close())
	}
	put(w, "train/stable.jsonl", stable.Bytes())
	root, e = w.Commit()
	must(e)
	must(w.Close())
	corpus := newUUIDv7()
	var versions []uint64
	target := map[[32]byte]bool{cpSampleID([]string{"json"}, [][]byte{duplicate}): true, cpSampleID([]string{"json"}, [][]byte{[]byte(`{"stable":4096}`)}): true, sha256.Sum256([]byte("absent sample")): true}
	for v := 0; v < 5; v++ {
		var changed bytes.Buffer
		changed.Write(duplicate)
		changed.WriteByte('\n')
		for i := 0; i < 4096; i++ {
			fmt.Fprintf(&changed, "{\"validation\":%d}\n", i)
		}
		last := []byte(fmt.Sprintf("{\"new\":%d}", v))
		changed.Write(last)
		changed.WriteByte('\n')
		target[cpSampleID([]string{"json"}, [][]byte{last})] = true
		w, e := s.FileTreeOpen(tree, root.Gen)
		must(e)
		put(w, "validation/change.jsonl", changed.Bytes())
		root, e = w.Commit()
		must(e)
		must(w.Close())
		res, e := s.CorpusBuild(context.Background(), CorpusBuild{Version: corpusAPI, Tree: corpus, Create: v == 0, Sources: []CorpusSource{{Tree: tree, Gen: root.Gen}}, Samples: "lines", Split: &CorpusSplit{By: "dir"}})
		must(e)
		versions = append(versions, res.Generation)
		z, e := s.CorpusVerify(context.Background(), corpus, res.Generation)
		must(e)
		if !z.OK {
			t.Fatal(z.Problems)
		}
	}
	type hit struct {
		id [32]byte
		at string
	}
	type countKey struct {
		gen   uint64
		split string
		id    [32]byte
	}
	var oracle map[countKey]int
	for pair := 0; pair < 4; pair++ {
		for step := 0; step < 2; step++ {
			memo := (pair+step)%2 != 0
			cache := map[[32]byte][]hit{}
			out := map[countKey]int{}
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start, ct := time.Now(), cpu2097()
			pages, read, shared := 0, int64(0), 0
			for _, gen := range versions {
				g, e := s.cpOpen(corpus, gen)
				must(e)
				names := g.sourceNames()
				for i, p := range g.head.Pages {
					var key [32]byte
					if memo {
						info, e := g.rd.Stat(p.path())
						must(e)
						h := sha256.New()
						h.Write([]byte(p.SHA256))
						var f [16]byte
						binary.LittleEndian.PutUint64(f[:8], uint64(p.Samples))
						binary.LittleEndian.PutUint64(f[8:], uint64(info.Size))
						h.Write(f[:])
						done := s.beginRead()
						ext, e := g.rd.st.view.extents(info.Ino, 0, info.Size)
						done()
						must(e)
						for _, x := range ext {
							v := x.encode()
							binary.LittleEndian.PutUint64(f[:8], uint64(x.end))
							binary.LittleEndian.PutUint64(f[8:], uint64(len(v)))
							h.Write(f[:])
							h.Write(v)
						}
						h.Sum(key[:0])
					}
					hs, ok := cache[key]
					if !memo || !ok {
						l, e := g.page(i)
						must(e)
						pages++
						read += p.Bytes
						hs = nil
						for _, r := range l {
							if target[r.id] {
								hs = append(hs, hit{r.id, r.at})
							}
						}
						if memo {
							cache[key] = hs
						}
					} else {
						shared++
					}
					for _, x := range hs {
						split := g.head.Split.of(&cpRec{id: x.id, at: x.at}, names)
						out[countKey{gen, split, x.id}]++
						out[countKey{gen, "", x.id}]++
					}
				}
				g.close()
			}
			wall, cpu := time.Since(start), cpu2097()-ct
			runtime.ReadMemStats(&b)
			if oracle == nil {
				oracle = out
			} else if !reflect.DeepEqual(out, oracle) {
				t.Fatal("exact membership counts")
			}
			t.Logf("actual versions=%d targets=%d pair=%d memo=%t decoded-pages=%d decoded-bytes=%d cache-hits=%d cpu=%d wall=%d alloc=%d", len(versions), len(target), pair, memo, pages, read, shared, cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
		}
	}
	for _, gen := range versions {
		for _, split := range []string{"", "train", "validation"} {
			g, e := s.cpOpen(corpus, gen)
			must(e)
			counts := map[[32]byte]int{}
			must(g.walk(context.Background(), CorpusPlan{Split: split, Shuffle: "window", Seed: "same-membership", Epoch: 7, Window: 2}, 0, -1, func(_ int64, r *cpRec) error {
				if target[r.id] {
					counts[r.id]++
				}
				return nil
			}))
			g.close()
			for id := range target {
				if counts[id] != oracle[countKey{gen, split, id}] {
					t.Fatal("independent exact plan membership")
				}
			}
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual exact membership, duplicate and absence across %d native generations, no actual training-use claim", len(versions))
}
