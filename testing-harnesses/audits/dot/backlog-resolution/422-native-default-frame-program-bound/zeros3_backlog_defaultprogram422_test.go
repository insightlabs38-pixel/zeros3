package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func p422Measure(t *testing.T, s *Store, rec *authRecord, b []byte) (int64, int64, int64, time.Duration, time.Duration, uint64) {
	t.Helper()
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	at := time.Now()
	c := s.newAuthScanCtx()
	body, _, e := c.body(rec.SHA, rec.Size, 0)
	if e != nil {
		t.Fatal(e)
	}
	p := make([]byte, len(b))
	n, e := body.ReadAt(p, 0)
	c.close()
	if e != nil || n != len(b) || !bytes.Equal(p, b) {
		t.Fatal("whole", e, n)
	}
	whole := time.Since(at)
	at = time.Now()
	var progs, programBytes, pieceBytes int64
	for i := 0; i < 64; i++ {
		off := int64((i*97123 + 1913) % (len(b) - 4096))
		c := s.newAuthCtx()
		c.cc = nil
		c.sparse = true
		c.ranged = true
		d, _, e := c.body(rec.SHA, rec.Size, 0)
		if e != nil {
			t.Fatal(e)
		}
		p := make([]byte, 4096)
		n, e := d.ReadAt(p, off)
		c.close()
		if e != nil || n != 4096 || !bytes.Equal(p, b[off:off+4096]) {
			t.Fatal("range", off, e, n)
		}
		progs += c.st.progs.Load()
		programBytes += c.st.progBytes.Load()
		pieceBytes += c.st.pieceBytes.Load()
	}
	wall := time.Since(at)
	runtime.ReadMemStats(&z)
	return progs, programBytes, pieceBytes, whole, wall, z.TotalAlloc - a.TotalAlloc
}
func p422Case(t *testing.T, name string, a, b []byte) {
	t.Helper()
	src := xdSrc{sha: sha256.Sum256(a), data: a}
	idx, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
	if e != nil {
		t.Fatal(e)
	}
	ops := xdFromDw(idx.Match(b))
	for _, program := range []int64{0, 8 << 10, 32 << 10} {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		base := pr402Put(t, s, "base", a)
		pr402Put(t, s, "target", b)
		pin := &authRecord{SHA: src.sha, Size: int64(len(a)), Form: authFormPin, Gen: 1}
		for i := range base.chunkCount() {
			pin.Pieces = append(pin.Pieces, authPiece{base.sum(i), base.length(i)})
		}
		if e = s.authPublish(pin); e != nil {
			t.Fatal(e)
		}
		at := time.Now()
		blob, _, e := xdEncodeOpsPol([]xdSrc{src}, ops, b, sha256.Sum256(b), xdEncOpts{span: (AuthPolicy{}).norm().FrameSpan, program: program, coding: true, resid: true, demote: true, dict: true})
		if e != nil {
			t.Fatal(e)
		}
		cold, e := xdRecodeFrames(blob, []xdSrc{src}, xdCoders{static: true, lzrc: true}, 0, 0)
		if e != nil {
			t.Fatal(e)
		}
		enc := time.Since(at)
		h, more, e := xdParseHeader(cold)
		if e != nil || more {
			t.Fatal(e)
		}
		r := &authRecord{SHA: sha256.Sum256(b), Size: int64(len(b)), Gen: 1, Depth: 1, Form: authFormDelta, Bases: h.bases}
		r.Pieces, e = s.authWritePieces(context.Background(), cold)
		if e != nil {
			t.Fatal(e)
		}
		if _, _, e = s.authProve(r, 0); e != nil {
			t.Fatal(e)
		}
		if e = s.authPublish(r); e != nil {
			t.Fatal(e)
		}
		pack, physical := pr402Pack(t, s, r.Pieces)
		if v, e := s.Verify(true); e != nil || !v.OK() {
			t.Fatal(e, v.Issues)
		}
		for rep := range 3 {
			n, p, c, w, rr, alloc := p422Measure(t, s, r, b)
			t.Logf("family=%s bound=%d rep=%d actual_frames=%d actual_envelope_bytes=%d pack=%d allocated_pack=%d encode=%s programs=%d program_bytes=%d fetched_piece_bytes=%d whole=%s ranges=%s allocated=%d", name, program, rep, len(h.frames), len(cold), pack, physical, enc, n, p, c, w, rr, alloc)
		}
		root := s.root
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(root)
		if e != nil {
			t.Fatal(e)
		}
		if v, e := s.Verify(true); e != nil || !v.OK() {
			t.Fatal(e, v.Issues)
		}
		s.Close()
	}
}
func TestBacklogDefaultProgram422(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	read := func(p string) []byte {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	ids := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185"}
	p422Case(t, "Go", read("wholetrace47/corpus/"+ids[0]+".go.txt"), read("wholetrace47/corpus/"+ids[1]+".go.txt"))
	a, b := read("exe71/"+ids[0]+"/zeros3"), read("exe71/"+ids[1]+"/zeros3")
	p422Case(t, "ELF-window", a[:8<<20], b[:8<<20])
	a, b = pr402Pair(t, filepath.Join(root, "ref64-structured/cldr-dates/01"), filepath.Join(root, "ref64-structured/cldr-dates/02"), ".json")
	if len(a) < 4096 || len(b) < 4096 {
		t.Fatal("source fixture")
	}
	p422Case(t, "CLDR", a, b)
}
