package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func auth233Alloc(root string) (files int, allocated int64, e error) {
	e = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			files++
			allocated += allocatedBytes(path)
		}
		return nil
	})
	return
}

// The reference uses the existing DF105 native component sink, not a new
// format or a transplant of migration/repair error semantics.
func auth233Components(t *testing.T, s *Store, blob []byte) []authPiece {
	t.Helper()
	k := s.newComponentSink()
	defer k.Abort()
	ends := authPieceEnds(blob)
	ps := make([]authPiece, 0, len(ends))
	off := 0
	for _, end := range ends {
		q := blob[off:end]
		sum := sha256.Sum256(q)
		if e := k.add(sum, q); e != nil {
			t.Fatal(e)
		}
		ps = append(ps, authPiece{sum, int64(end - off)})
		off = end
	}
	if e := k.Flush(); e != nil {
		t.Fatal(e)
	}
	return ps
}
func TestBacklogAuth233ComponentEconomics(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_233_ROOT")
	a, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	gz, e := os.ReadFile(filepath.Join(root, "ext94/exact-image-cache/a3.ext4.gz"))
	if e != nil {
		t.Fatal(e)
	}
	bases := []xdSrc{{sha: sha256.Sum256(a), data: a}}
	delta, _, e := xdEncode(bases, b, 4<<10)
	if e != nil {
		t.Fatal(e)
	}
	auth232CheckEnvelope(t, delta, bases, b)
	literal, _, e := xdEncodeOps(nil, []xdOp{{base: -1, lit: gz[:8<<20], n: 8 << 20}}, gz[:8<<20], 4<<10)
	if e != nil {
		t.Fatal(e)
	}
	auth232CheckEnvelope(t, literal, nil, gz[:8<<20])
	for _, cfg := range []struct {
		name string
		blob []byte
	}{{"source-delta", delta}, {"gzip-literal-envelope", literal}, {"raw-gzip", gz[:16<<20]}} {
		t.Run(cfg.name, func(t *testing.T) {
			var expected []authPiece
			// Use real native CAS batch/segment media, exact piece sequence and
			// settled filesystem allocation. This is the component staging stage
			// only; publication record/closure protocol is not changed in this lab.
			for rep := 0; rep < 4; rep++ {
				for _, seg := range []bool{rep%2 == 1, rep%2 == 0} {
					dir, e := os.MkdirTemp(root, "auth233-")
					if e != nil {
						t.Fatal(e)
					}
					func() {
						defer os.RemoveAll(dir)
						s, e := OpenStore(dir)
						if e != nil {
							t.Fatal(e)
						}
						if !s.segmentsEnabled() {
							t.Fatal("fixture segments disabled")
						}
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						done := s.beginOp()
						var ps []authPiece
						if seg {
							ps = auth233Components(t, s, cfg.blob)
						} else {
							ps, e = s.authWritePieces(t.Context(), cfg.blob)
							if e != nil {
								t.Fatal(e)
							}
						}
						done()
						wall := time.Since(at)
						runtime.ReadMemStats(&b)
						if expected == nil {
							expected = append([]authPiece(nil), ps...)
						} else if !reflect.DeepEqual(expected, ps) {
							t.Fatal("piece order and identity changed")
						}
						verify := func() {
							off := 0
							for _, p := range ps {
								q, e := s.casRead(p.SHA)
								if e != nil || int64(len(q)) != p.Len || !bytes.Equal(q, cfg.blob[off:off+len(q)]) {
									t.Fatal("piece not exact", e)
								}
								off += len(q)
							}
							if off != len(cfg.blob) {
								t.Fatal("coverage")
							}
						}
						verify()
						files, alloc, e := auth233Alloc(dir)
						if e != nil {
							t.Fatal(e)
						}
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
						s, e = OpenStore(dir)
						if e != nil {
							t.Fatal(e)
						}
						verify()
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
						t.Logf("family=%s rep=%d components=%t bytes=%d pieces=%d wall=%s alloc=%d files=%d physical=%d", cfg.name, rep, seg, len(cfg.blob), len(ps), wall, b.TotalAlloc-a.TotalAlloc, files, alloc)
					}()
				}
			}
		})
	}
}
