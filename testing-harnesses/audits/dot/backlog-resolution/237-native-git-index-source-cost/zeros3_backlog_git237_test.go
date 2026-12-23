package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type git237Read struct {
	r     io.ReaderAt
	calls int
	bytes int64
}

func (r *git237Read) ReadAt(p []byte, off int64) (int, error) {
	n, e := r.r.ReadAt(p, off)
	r.calls++
	r.bytes += int64(n)
	return n, e
}
func TestBacklogGit237SourceCost(t *testing.T) {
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
		t.Fatal("missing real indexes")
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			if len(raw) > 2<<20 {
				t.Log("large index outside bounded-copy reference")
				return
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
			want := sha256.Sum256(raw)
			x, e := repGTParseIdxAt(bytes.NewReader(raw), int64(len(raw)), repGTSHA1, repGitLimits())
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("index=%x bytes=%d objects=%d", want, len(raw), x.N)
			for rep := 0; rep < 4; rep++ {
				for _, cached := range []bool{rep%2 == 1, rep%2 == 0} {
					r := s.newManifestReaderAt(man)
					cr := &git237Read{r: r}
					b := s.newRepBuilder(int64(len(raw)), nil, nil)
					b.sink.Abort()
					b.src.mem = make(map[[32]byte][]byte)
					b.sink = b.newSink()
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					var src io.ReaderAt = cr
					if cached {
						// Only this bounded, already verified, immutable native source. Retain
						// the same native logical inspection budget on every later read.
						owned := make([]byte, len(raw))
						if n, e := cr.ReadAt(owned, 0); e != nil || n != len(owned) {
							t.Fatal("exact native read", n, e)
						}
						src = bytes.NewReader(owned)
					}
					logical := &git237Read{r: src}
					obj, e := b.encodeGitIdx(repGitBudgetSource{src: logical, budget: &b.budget}, int64(len(raw)))
					if e != nil {
						t.Fatal(e)
					}
					id, e := b.finishRep(obj)
					if e != nil {
						t.Fatal(e)
					}
					if e = b.flush(); e != nil {
						t.Fatal(e)
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&z)
					if e = b.proof(id, int64(len(raw)), want); e != nil {
						t.Fatal("exact representation", e)
					}
					t.Logf("bytes=%d objects=%d rep=%d cached=%t native_calls=%d native_bytes=%d logical_calls=%d logical_bytes=%d inspected=%d wall=%s alloc=%d id=%x", len(raw), x.N, rep, cached, cr.calls, cr.bytes, logical.calls, logical.bytes, b.budget.inspected, wall, z.TotalAlloc-a.TotalAlloc, id)
					b.close()
					r.close()
				}
			}
		})
	}
}
