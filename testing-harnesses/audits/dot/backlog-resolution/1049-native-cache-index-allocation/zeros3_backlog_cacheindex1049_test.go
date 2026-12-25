package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogCacheIndex1049(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1049_ROOT")
	fs, err := filepath.Glob(filepath.Join(w, "cacheidle1023-study", "corpus", "*.a"))
	if err != nil || len(fs) < 24 {
		t.Fatalf("corpus %d %v", len(fs), err)
	}
	if len(fs) > 32 {
		fs = fs[:32]
	}
	bodies := make([][]byte, 0, len(fs))
	unique := map[[32]byte]bool{}
	for _, p := range fs {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		n := min(len(b), int(ftInlineMax), 512)
		if n == 0 {
			t.Fatal("empty")
		}
		v := append([]byte(nil), b[:n]...)
		id := sha256.Sum256(v)
		if !unique[id] {
			unique[id] = true
			bodies = append(bodies, v)
			t.Logf("source %s sha=%x sample_sha=%x size=%d", filepath.Base(p), sha256.Sum256(b), id, n)
		}
	}
	if len(bodies) < 8 {
		t.Fatal("too few unique real outputs")
	}
	for _, n := range []int{1, 32, 128, 2048, 8192, 16384} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			s, err := OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			root, err := s.FileTreeCreate()
			if err != nil {
				t.Fatal(err)
			}
			empty, err := s.FileTreeOpenReader(root.Tree, 0)
			if err != nil {
				t.Fatal(err)
			}
			e0, e1 := s.buildIndexStock1049(empty, "empty")
			e2, e3 := s.buildIndex(empty, "empty")
			if e1 != nil || e3 != nil || !bytes.Equal(e0.encode(), e2.encode()) || len(e2.actions) != 0 {
				t.Fatalf("empty index %v %v", e1, e3)
			}
			empty.Close()
			set := &buildSet{}
			for _, b := range bodies {
				set.outputs = append(set.outputs, buildOutput{id: sha256.Sum256(b), size: int64(len(b)), how: buildInline, data: b})
			}
			for i := 0; i < n; i++ {
				id := sha256.Sum256([]byte(fmt.Sprintf("cacheindex1049/%d/%d", n, i)))
				set.actions = append(set.actions, buildAction{id: id, out: i % len(bodies), time: 1710000000})
			}
			// Distinct action identities, known collision-free ordinary 64-bit prefixes in this controlled fixture.
			r, err := s.buildCommit(root.Tree, "full", set, 0, 0)
			if err != nil || r.Added != n {
				t.Fatalf("commit %v %v", r, err)
			}
			// Actual second job touches existing outputs/actions in reverse order, sparse job and fallback order differ.
			small := &buildSet{outputs: set.outputs}
			for i := n - 1; i >= 0; i -= 11 {
				small.actions = append(small.actions, set.actions[i])
			}
			if r, err = s.buildCommit(root.Tree, "small", small, 0, 0); err != nil {
				t.Fatal(err)
			}
			s.Close()
			s = nil
			s, err = OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			rd, err := s.FileTreeOpenReader(root.Tree, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer rd.Close()
			if err = rd.Check(); err != nil {
				t.Fatal(err)
			}
			for _, job := range []string{"full", "small", "unknown"} {
				want, e := s.buildIndexStock1049(rd, job)
				if e != nil || len(want.actions) != n {
					t.Fatalf("stock %s %v count %d", job, e, len(want.actions))
				}
				full := want.encode()
				sum := sha256.Sum256(full)
				for _, a := range want.actions {
					o := want.outputs[a.out]
					if !unique[o.id] || sha256.Sum256(o.data) != o.id {
						t.Fatal("output mismatch")
					}
				}
				modes := []string{"stock", "candidate"}
				for pair := 0; pair < 3; pair++ {
					for step := 0; step < 2; step++ {
						mode := modes[(pair+step)%2]
						runtime.GC()
						var m0, m1 runtime.MemStats
						runtime.ReadMemStats(&m0)
						start := time.Now()
						var got *buildSet
						if mode == "stock" {
							got, e = s.buildIndexStock1049(rd, job)
						} else {
							got, e = s.buildIndex(rd, job)
						}
						dt := time.Since(start)
						runtime.ReadMemStats(&m1)
						if e != nil || !bytes.Equal(got.encode(), full) || got.used != want.used {
							t.Fatalf("index difference %s %s used=%d/%d e=%v", job, mode, got.used, want.used, e)
						}
						t.Logf("cacheindex1049 actions=%d job=%s used=%d mode=%s pair=%d ns=%d alloc=%d mallocs=%d sha=%x", n, job, got.used, mode, pair, dt, m1.TotalAlloc-m0.TotalAlloc, m1.Mallocs-m0.Mallocs, sum)
					}
				}
			}
			// Stock full index remains aligned to exact publication order for this job.
			want, err := s.buildIndex(rd, "full")
			if err != nil {
				t.Fatal(err)
			}
			if !slices.EqualFunc(want.actions, set.actions, func(a, b buildAction) bool { return a.id == b.id }) {
				t.Fatal("job order differs")
			}
		})
	}
}
