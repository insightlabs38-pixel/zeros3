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

type sst248Read struct {
	r     io.ReaderAt
	calls int
	bytes int64
}

func (r *sst248Read) ReadAt(p []byte, off int64) (int, error) {
	n, e := r.r.ReadAt(p, off)
	r.calls++
	r.bytes += int64(n)
	return n, e
}
func TestBacklogSST248ExactSource(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_248_ROOT")
	files, e := filepath.Glob(filepath.Join(root, "sst117/fixtures/*.sst"))
	if e != nil || len(files) != 6 {
		t.Fatal(e, len(files))
	}
	for _, path := range files {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			if len(raw) > 4<<20 {
				t.Fatal("fixture outside bounded reference")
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
			s.rep.hardCodecs.Store(true)
			lim := repStructuredSSTLimits()
			lim.Hard = true
			f, e := repSSOpen(bytes.NewReader(raw), int64(len(raw)), lim)
			if e != nil {
				t.Fatal("valid native table", e)
			}
			t.Logf("family=%s bytes=%d data_end=%d blocks=%d sha=%x", filepath.Base(path), len(raw), f.DataEnd, len(f.Blocks), sha256.Sum256(raw))
			var want [32]byte
			var wantBudget int64
			var refused string
			var initialized bool
			for rep := 0; rep < 4; rep++ {
				for _, cached := range []bool{rep%2 == 1, rep%2 == 0} {
					done := s.beginOp()
					r := s.newManifestReaderAt(man)
					cr := &sst248Read{r: r}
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
						// Whole exact, trusted manifest digest before any parsing. No parser,
						// callback, header checks or logical inspection budget is skipped.
						owned := make([]byte, len(raw))
						n, e := cr.ReadAt(owned, 0)
						sha, e2 := decodeHexSHA256(man.ObjectSHA256)
						if e != nil || e2 != nil || n != len(owned) || sha256.Sum256(owned) != sha {
							t.Fatal("native snapshot proof", e, e2, n)
						}
						src = bytes.NewReader(owned)
					}
					logical := &sst248Read{r: src}
					obj, e := b.encodeStructured(logical, int64(len(raw)), repKindSST)
					if e != nil {
						if !initialized {
							refused = e.Error()
							initialized = true
						}
						if refused != e.Error() {
							t.Fatal("native refusal differs", e, refused)
						}
						t.Logf("family=%s rep=%d cached=%t unchanged_refusal=%s inspected=%d", filepath.Base(path), rep, cached, e, b.budget.inspected)
						b.close()
						r.close()
						done()
						continue
					}
					if initialized && refused != "" {
						t.Fatal("unexpected successful lane after refusal")
					}
					initialized = true
					id, e := b.finishRep(obj)
					if e != nil {
						t.Fatal(e)
					}
					if e = b.flush(); e != nil {
						t.Fatal(e)
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&z)
					if e = b.proof(id, int64(len(raw)), sha256.Sum256(raw)); e != nil {
						t.Fatal("exact whole proof", e)
					}
					budget := b.budget.inspected
					if want == ([32]byte{}) {
						want, wantBudget = id, budget
					}
					if id != want || budget != wantBudget {
						t.Fatal("representation or logical budget changed")
					}
					t.Logf("family=%s rep=%d cached=%t native_calls=%d native_bytes=%d logical_calls=%d logical_bytes=%d inspected=%d wall=%s alloc=%d id=%x", filepath.Base(path), rep, cached, cr.calls, cr.bytes, logical.calls, logical.bytes, budget, wall, z.TotalAlloc-a.TotalAlloc, id)
					b.close()
					r.close()
					done()
				}
			}
		})
	}
}
