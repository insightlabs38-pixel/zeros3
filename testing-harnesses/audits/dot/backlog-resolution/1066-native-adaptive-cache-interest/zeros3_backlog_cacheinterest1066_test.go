package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogCacheInterest1066(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1066_ROOT")
	paths, e := filepath.Glob(filepath.Join(w, "cacheidle1023-study", "corpus", "*.a"))
	if e != nil || len(paths) < 16 {
		t.Fatal(e, len(paths))
	}
	setBodies := [][]byte{}
	seen := map[[32]byte]bool{}
	for _, p := range paths[:16] {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		b = append([]byte(nil), b[:min(len(b), 512)]...)
		id := sha256.Sum256(b)
		if !seen[id] {
			seen[id] = true
			setBodies = append(setBodies, b)
		}
	}
	for _, cc := range [][2]int{{128, 8192}, {2048, 8192}, {8192, 0}, {128, 128}, {8192, 128}, {8192, 1}, {2048, 16384}} {
		t.Run(fmt.Sprintf("%d-%d", cc[0], cc[1]), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			root, e := s.FileTreeCreate()
			if e != nil {
				t.Fatal(e)
			}
			set := &buildSet{}
			for _, b := range setBodies {
				set.outputs = append(set.outputs, buildOutput{id: sha256.Sum256(b), size: int64(len(b)), how: buildInline, data: b})
			}
			for i := 0; i < cc[0]; i++ {
				set.actions = append(set.actions, buildAction{id: sha256.Sum256([]byte(fmt.Sprintf("1062/%d/%d", cc[0], i))), out: i % len(set.outputs), time: 1710000000})
			}
			res, e := s.buildCommit(root.Tree, "cache", set, 0, 0)
			if e != nil || res.Added != cc[0] {
				t.Fatal("cache generation", res, e)
			}
			if cc[1] > 0 {
				tr, e := s.FileTreeOpen(root.Tree, 0)
				if e != nil {
					t.Fatal(e)
				}
				for _, d := range []string{"ordinary", "ordinary/nested", "zz"} {
					if e = tr.MkdirAll(d, 0755); e != nil {
						t.Fatal(e)
					}
				}
				for i := 0; i < cc[1]; i++ {
					d := []string{"ordinary", "ordinary/nested", "zz"}[i%3]
					name := fmt.Sprintf("%s/file-%06d", d, i)
					f, e := tr.OpenFile(name, os.O_CREATE|os.O_WRONLY, 0644)
					if e != nil {
						t.Fatal(e)
					}
					b := setBodies[i%len(setBodies)]
					if n, e := f.WriteAt(b, 0); e != nil || n != len(b) {
						t.Fatal(e, n)
					}
					if e = f.Close(); e != nil {
						t.Fatal(e)
					}
				}
				if cc[1] >= 128 {
					if e = tr.Link("ordinary/file-000000", "zz/alias"); e != nil {
						t.Fatal(e)
					}
					if e = tr.Rename("ordinary/nested", "ordinary/renamed"); e != nil {
						t.Fatal(e)
					}
					if e = tr.Symlink("ordinary/file-000000", "link-to-file"); e != nil {
						t.Fatal(e)
					}
				}
				if _, e = tr.Commit(); e != nil {
					t.Fatal(e)
				}
				if e = tr.Close(); e != nil {
					t.Fatal(e)
				}
			}
			s.Close()
			s = nil
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			rd, e := s.FileTreeOpenReader(root.Tree, 0)
			if e != nil {
				t.Fatal(e)
			}
			defer rd.Close()
			if e = rd.Check(); e != nil {
				t.Fatal(e)
			}
			a, e := rd.st.view.buildScanStock1066()
			if e != nil {
				t.Fatal(e)
			}
			b, e := rd.st.view.buildScanAdaptive(rd.root.Counts.Files)
			if e != nil || !reflect.DeepEqual(a, b) {
				t.Fatal("exact build view", e)
			}
			want, e := s.buildIndexStock1066(rd, "cache")
			if e != nil || len(want.actions) != cc[0] {
				t.Fatal("stock index", e)
			}
			raw := want.encode()
			h := sha256.Sum256(raw)
			for pair := 0; pair < 4; pair++ {
				for j := 0; j < 2; j++ {
					mode := (pair + j) % 2
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					start := time.Now()
					var g *buildSet
					if mode == 0 {
						g, e = s.buildIndexStock1066(rd, "cache")
					} else {
						g, e = s.buildIndex(rd, "cache")
					}
					dt := time.Since(start)
					runtime.ReadMemStats(&m1)
					if e != nil || !bytes.Equal(raw, g.encode()) {
						t.Fatal("index bytes", e)
					}
					t.Logf("cacheinterest1066 actions=%d unrelated=%d mode=%d pair=%d ns=%d alloc=%d mallocs=%d sha=%x", cc[0], cc[1], mode, pair, dt, m1.TotalAlloc-m0.TotalAlloc, m1.Mallocs-m0.Mallocs, h)
				}
			}
		})
	}
}
