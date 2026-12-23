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

func auth236Pieces(t *testing.T, s *Store, b []byte) []authPiece {
	t.Helper()
	k := s.authPieceSink(int64(len(b)))
	defer k.Abort()
	ends := authPieceEnds(b)
	ps := make([]authPiece, 0, len(ends))
	off := 0
	for _, end := range ends {
		q := b[off:end]
		sum := sha256.Sum256(q)
		if e := k.Put(sum, q); e != nil {
			t.Fatal(e)
		}
		ps = append(ps, authPiece{sum, int64(len(q))})
		off = end
	}
	if e := k.Flush(); e != nil {
		t.Fatal(e)
	}
	return ps
}
func TestBacklogAuth236ThreeSinks(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_236_ROOT")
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
	}{{"source-delta", delta}, {"gzip-literal-envelope", literal}, {"raw-gzip", gz[:16<<20]}, {"raw-gzip-128KiB", gz[:128<<10]}, {"raw-gzip-512KiB", gz[:512<<10]}, {"raw-gzip-2MiB", gz[:2<<20]}} {
		t.Run(cfg.name, func(t *testing.T) {
			var expected []authPiece
			// Use real native CAS batch/segment media, exact piece sequence and
			// settled filesystem allocation. This is the component staging stage
			// only; publication record/closure protocol is not changed in this lab.
			for rep := 0; rep < 3; rep++ {
				for _, mode := range []int{rep % 3, (rep + 1) % 3, (rep + 2) % 3} {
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
						if mode == 1 {
							ps = auth233Components(t, s, cfg.blob)
						} else if mode == 2 {
							ps = auth236Pieces(t, s, cfg.blob)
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
						warmAt := time.Now()
						verify()
						warm := time.Since(warmAt)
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
						coldAt := time.Now()
						verify()
						cold := time.Since(coldAt)
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
						t.Logf("family=%s rep=%d mode=%d bytes=%d pieces=%d wall=%s alloc=%d files=%d physical=%d warm=%s reopened=%s", cfg.name, rep, mode, len(cfg.blob), len(ps), wall, b.TotalAlloc-a.TotalAlloc, files, alloc, warm, cold)
					}()
				}
			}
		})
	}
}
