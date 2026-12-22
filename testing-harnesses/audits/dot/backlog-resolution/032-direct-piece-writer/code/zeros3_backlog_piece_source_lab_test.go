//go:build backloglab

package main

import (
	"bytes"
	"crypto/sha256"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type backlogPieceTrace struct {
	w                 *authPieceWriter
	offered, eligible int64
	calls             int
}

func (t *backlogPieceTrace) Write(p []byte) (int, error) {
	n := len(p)
	t.calls++
	t.offered += int64(n)
	if fill := len(t.w.buf); fill > 0 {
		n -= min(n, xdPieceSize-fill)
	}
	t.eligible += int64(n / xdPieceSize * xdPieceSize)
	return t.w.Write(p)
}
func (t *backlogPieceTrace) align(n int64) { t.w.align(n) }
func TestBacklogPieceWriterSource(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_WHOLE_CORPUS")
	if root == "" {
		t.Fatal("source corpus required")
	}
	a, e := os.ReadFile(filepath.Join(root, "f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(root, "acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	if os.Getenv("ZEROS3_BACKLOG_PIECE_RESIDUAL") == "1" {
		r := rand.New(rand.NewPCG(702, 15))
		for at := 0; at < len(b); at += 256 << 10 {
			for i := at; i < min(at+(64<<10), len(b)); i++ {
				b[i] = byte(r.Uint32())
			}
		}
	}

	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	wp := dwDcoreDefaultWParams()
	wp.Workers = 2
	wp.Window = 1 << 20
	wp.Segment = 128 << 10
	wp.Coded = true
	ar, br := dwDcore_mem(a), dwDcore_mem(b)
	idx, e := dwDcoreBuildWIndex(ar, int64(len(a)), wp.Anchor, wp.Workers, nil)
	if e != nil {
		t.Fatal(e)
	}
	for _, phase := range []string{"first", "repeat"} {
		runtime.GC()
		var pre, post runtime.MemStats
		runtime.ReadMemStats(&pre)
		start := time.Now()
		w := &backlogPieceTrace{w: s.newAuthPieceWriter()}
		_, e = dwDcoreWEncode(w, br, int64(len(b)), ar, int64(len(a)), idx, wp)
		if e != nil {
			t.Fatal(e)
		}
		ps, e := w.w.finish()
		elapsed := time.Since(start)
		runtime.ReadMemStats(&post)
		if e != nil {
			t.Fatal(e)
		}
		var blob bytes.Buffer
		for _, p := range ps {
			v, e := s.casRead(p.SHA)
			if e != nil || int64(len(v)) != p.Len {
				t.Fatalf("piece read %v", e)
			}
			blob.Write(v)
		}
		rec, e := dwDcoreOpenWRecord(bytes.NewReader(blob.Bytes()), int64(blob.Len()))
		if e != nil {
			t.Fatal(e)
		}
		var got bytes.Buffer
		if _, e = rec.Decode(&got, ar, wp); e != nil || !bytes.Equal(got.Bytes(), b) {
			t.Fatalf("decode %v", e)
		}
		for _, off := range []int64{0, int64(len(b)) / 2, int64(len(b)) - 4096} {
			body, _, e := rec.DecodeRange(ar, wp, off, 4096)
			if e != nil || !bytes.Equal(body, b[off:off+4096]) {
				t.Fatalf("range %v", e)
			}
		}
		t.Logf("phase=%s calls=%d offered=%d direct-eligible=%d pieces=%d elapsed=%v allocated=%d mallocs=%d envelope=%x", phase, w.calls, w.offered, w.eligible, len(ps), elapsed, post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs, sha256.Sum256(blob.Bytes()))
		w.w.abort()
	}
}
