package main

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestBacklogPQ247Concurrent(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_245_WIDE")
	for _, name := range []string{"wide-1024-stats.parquet", "wide-1024-nostats.parquet"} {
		t.Run(name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, name))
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
			ent, e := seal199Put(s, "b", "p", raw, "application/octet-stream", nil)
			if e != nil {
				t.Fatal(e)
			}
			man, _, e := s.readManifestSHA(ent.manifestUUID, ent.manifestSHA256)
			if e != nil {
				t.Fatal(e)
			}
			build := func() (id [32]byte, inspected int64, e error) {
				done := s.beginOp()
				defer done()
				r := s.newManifestReaderAt(man)
				defer r.close()
				b := s.newRepBuilder(int64(len(raw)), nil, nil)
				defer b.close()
				b.sink.Abort()
				b.src.mem = make(map[[32]byte][]byte)
				b.sink = b.newSink()
				rep, e := b.encodeStructured(r, int64(len(raw)), repKindParquet)
				if e != nil {
					return
				}
				id, e = b.finishRep(rep)
				if e != nil {
					return
				}
				if e = b.flush(); e != nil {
					return
				}
				inspected = b.budget.inspected
				e = b.proof(id, int64(len(raw)), sha256.Sum256(raw))
				return
			}
			want, budget, e := build()
			if e != nil {
				t.Fatal(e)
			}
			var wg sync.WaitGroup
			for i := 0; i < 2; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					id, n, e := build()
					if e != nil || id != want || n != budget {
						t.Errorf("concurrent exact native stage %v", e)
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
