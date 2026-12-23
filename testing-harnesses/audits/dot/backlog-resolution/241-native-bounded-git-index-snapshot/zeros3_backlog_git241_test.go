package main

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func git241Build(s *Store, man manifestV1, old bool) (id [32]byte, budget int64, wall time.Duration, alloc uint64, e error) {
	done := s.beginOp()
	defer done()
	r := s.newManifestReaderAt(man)
	defer r.close()
	b := s.newRepBuilder(man.TotalLength, nil, nil)
	defer b.close()
	b.sink.Abort()
	b.src.mem = make(map[[32]byte][]byte)
	b.sink = b.newSink()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	at := time.Now()
	var obj *repObject
	if old {
		var magic [4]byte
		if e = repReadFullAt(r, magic[:], 0); e != nil {
			return
		}
		obj, e = b.encodeGitIdx(repGitBudgetSource{src: r, budget: &b.budget}, man.TotalLength)
	} else {
		obj, e = b.encodeGit(r, man.TotalLength)
	}
	if e != nil {
		return
	}
	id, e = b.finishRep(obj)
	if e != nil {
		return
	}
	if e = b.flush(); e != nil {
		return
	}
	wall = time.Since(at)
	runtime.ReadMemStats(&z)
	alloc = z.TotalAlloc - a.TotalAlloc
	budget = b.budget.inspected
	want, e := decodeHexSHA256(man.ObjectSHA256)
	if e != nil {
		return
	}
	e = b.proof(id, man.TotalLength, want)
	return
}
func TestBacklogGit241Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_237_ROOT")
	paths := []string{}
	for _, dir := range []string{filepath.Join(root, "git55-corpus"), os.Getenv("ZEROS3_BACKLOG_237_EXTRA")} {
		if dir == "" {
			continue
		}
		e := filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if !d.IsDir() && filepath.Ext(p) == ".idx" {
				paths = append(paths, p)
			}
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
	}
	if len(paths) < 2 {
		t.Fatal("missing fixtures")
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			ent, e := seal199Put(s, "b", "index", raw, "application/octet-stream", nil)
			if e != nil {
				t.Fatal(e)
			}
			man, _, e := s.readManifestSHA(ent.manifestUUID, ent.manifestSHA256)
			if e != nil {
				t.Fatal(e)
			}
			var want [32]byte
			var wantBudget int64
			for rep := 0; rep < 6; rep++ {
				for _, old := range []bool{rep%2 == 0, rep%2 != 0} {
					runtime.GC()
					id, budget, wall, alloc, e := git241Build(s, man, old)
					if e != nil {
						t.Fatal(e)
					}
					if want == ([32]byte{}) {
						want, wantBudget = id, budget
					}
					if id != want || budget != wantBudget {
						t.Fatal("native identity or logical budget", id, budget)
					}
					t.Logf("bytes=%d sha=%x rep=%d old=%t budget=%d wall=%s alloc=%d id=%x", len(raw), sha256.Sum256(raw), rep, old, budget, wall, alloc, id)
				}
			}
			var wg sync.WaitGroup
			for worker := 0; worker < 4; worker++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					id, budget, _, _, e := git241Build(s, man, false)
					if id != want || budget != wantBudget || e != nil {
						t.Errorf("concurrent native plan %v", e)
					}
				}()
			}
			wg.Wait()
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal(e, v.Issues)
			}
		})
	}
}
