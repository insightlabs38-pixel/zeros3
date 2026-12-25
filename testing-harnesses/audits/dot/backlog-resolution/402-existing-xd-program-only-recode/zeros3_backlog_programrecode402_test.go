package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

// Existing XD grammar, same underlying encoded operations and dictionary
// descriptor. Only LZRC program compression is replaced by native DEFLATE.
// The ordinary immutable record is never mutated in place.
func pr402Warm(blob []byte, srcs []xdSrc) ([]byte, int, error) {
	h, more, e := xdParseHeader(blob)
	if e != nil || more || h.total != int64(len(blob)) {
		return nil, 0, errDelta
	}
	modes := make([]byte, len(h.frames))
	pays := make([][]byte, len(h.frames))
	changed := 0
	for i, f := range h.frames {
		p := blob[f.poff : f.poff+f.plen]
		modes[i], pays[i] = f.mode, p
		if f.mode&xdModeLZRC == 0 {
			continue
		}
		var desc, dict []byte
		body := p
		if f.mode&xdModeDict != 0 {
			segs, rest, e := xdParseDictDesc(&h, p)
			if e != nil {
				return nil, 0, e
			}
			desc = p[:len(p)-len(rest)]
			body = rest
			for _, q := range segs {
				k := slices.IndexFunc(srcs, func(x xdSrc) bool { return x.sha == h.bases[q.base].SHA })
				if k < 0 || q.off < 0 || q.n < 0 || q.off+q.n > int64(len(srcs[k].data)) {
					return nil, 0, errDelta
				}
				dict = append(dict, srcs[k].data[q.off:q.off+q.n]...)
			}
		}
		prog, e := xdLZRCDecode(body, dict, min(8*f.span+(64<<10), xdMaxProgram))
		if e != nil {
			return nil, 0, e
		}
		var z []byte
		if len(dict) > 0 {
			z = xdDeflateDict(prog, dict)
		} else {
			z = xdDeflate(prog, 6)
		}
		check, e := xdInflateDict(z, dict, min(8*f.span+(64<<10), xdMaxProgram))
		if e != nil || !bytes.Equal(check, prog) {
			return nil, 0, errDelta
		}
		modes[i] = f.mode&^xdModeLZRC | xdModeDeflate
		pays[i] = append(bytes.Clone(desc), z...)
		changed++
	}
	if changed == 0 {
		return blob, 0, nil
	}
	out := append([]byte(xdMagic), h.ver)
	out = binary.AppendUvarint(out, uint64(h.size))
	out = append(out, h.sha[:]...)
	out = append(out, byte(len(h.bases)))
	for _, b := range h.bases {
		out = append(out, b.SHA[:]...)
		out = binary.AppendUvarint(out, uint64(b.Size))
	}
	out = binary.AppendUvarint(out, uint64(len(h.frames)))
	for i, f := range h.frames {
		out = binary.AppendUvarint(out, uint64(f.span))
		out = append(out, modes[i])
		out = binary.AppendUvarint(out, uint64(len(pays[i])))
	}
	for _, p := range pays {
		out = append(out, p...)
	}
	return out, changed, nil
}
func pr402Put(t *testing.T, s *Store, key string, p []byte) *servedManifest {
	t.Helper()
	done := s.beginOp()
	defer done()
	ing, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p))})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{}); e != nil {
		t.Fatal(e)
	}
	_, m, e := s.headServed("b", key)
	if e != nil {
		t.Fatal(e)
	}
	m, e = s.listWhole(m)
	if e != nil {
		t.Fatal(e)
	}
	return m
}
func pr402Pack(t *testing.T, s *Store, pieces []authPiece) (int64, int64) {
	t.Helper()
	var batch []compactCandidate
	seen := map[[32]byte]bool{}
	for _, p := range pieces {
		if !seen[p.SHA] {
			seen[p.SHA] = true
			batch = append(batch, compactCandidate{sum: p.SHA, size: p.Len})
		}
	}
	path, entries, e := s.stagePack(tierHot, batch, s.casRead, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(path)
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	st, e := f.Stat()
	if e != nil {
		f.Close()
		t.Fatal(e)
	}
	ident, e := readPackIndexIdentity(f, st.Size())
	f.Close()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = verifyPackStaged(path, entries, ident.bodySHA, packVerifyRaw, nil); e != nil {
		t.Fatal(e)
	}

	return st.Size(), st.Sys().(*syscall.Stat_t).Blocks * 512
}
func pr402Measure(t *testing.T, s *Store, rec *authRecord, b []byte) (time.Duration, time.Duration, uint64) {
	t.Helper()
	var ws, rs []time.Duration
	var allocated []uint64
	for range 3 {
		runtime.GC()
		var m0, m1 runtime.MemStats
		runtime.ReadMemStats(&m0)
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
			t.Fatal("exact whole native", e, n)
		}
		ws = append(ws, time.Since(at))
		at = time.Now()
		for i := 0; i < 48; i++ {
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
			if e != nil || n != len(p) || !bytes.Equal(p, b[off:off+4096]) {
				t.Fatal("exact cold range", off, e)
			}
		}
		rs = append(rs, time.Since(at))
		runtime.ReadMemStats(&m1)
		allocated = append(allocated, m1.TotalAlloc-m0.TotalAlloc)
	}
	slices.Sort(ws)
	slices.Sort(rs)
	slices.Sort(allocated)
	return ws[1], rs[1], allocated[1]
}
func pr402Case(t *testing.T, name string, a, b []byte) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	base := pr402Put(t, s, "base", a)
	pr402Put(t, s, "target", b)
	src := xdSrc{sha: sha256.Sum256(a), data: a}
	pin := &authRecord{SHA: src.sha, Size: int64(len(a)), Form: authFormPin, Gen: 1}
	for i := range base.chunkCount() {
		pin.Pieces = append(pin.Pieces, authPiece{base.sum(i), base.length(i)})
	}
	if e = s.authPublish(pin); e != nil {
		t.Fatal(e)
	}
	index, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
	if e != nil {
		t.Fatal(e)
	}
	blob, _, e := xdEncodeOpsPol([]xdSrc{src}, xdFromDw(index.Match(b)), b, sha256.Sum256(b), xdEncOpts{span: 1 << 20, program: 32 << 10, coding: true, resid: true, demote: true, dict: true})
	if e != nil {
		t.Fatal(e)
	}
	cold, e := xdRecodeFrames(blob, []xdSrc{src}, xdCoders{static: true, lzrc: true}, 0, 0)
	if e != nil {
		t.Fatal(e)
	}
	h, more, e := xdParseHeader(cold)
	if e != nil || more {
		t.Fatal(e)
	}
	count := 0
	for _, f := range h.frames {
		if f.mode&xdModeLZRC != 0 {
			count++
		}
	}
	rec := &authRecord{SHA: sha256.Sum256(b), Size: int64(len(b)), Gen: 1, Depth: 1, Form: authFormDelta, Bases: h.bases}
	rec.Pieces, e = s.authWritePieces(context.Background(), cold)
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = s.authProve(rec, 0); e != nil {
		t.Fatal("initial native proof", e)
	}
	if e = s.authPublish(rec); e != nil {
		t.Fatal(e)
	}
	coldPack, coldPhysical := pr402Pack(t, s, rec.Pieces)
	if count == 0 {
		t.Logf("family=%s actual_cold_frames=%d lzrc=0 native_blob=%d no_recode_needed=true", name, len(h.frames), len(cold))
		return
	}
	w0, r0, a0 := pr402Measure(t, s, rec, b)
	start := time.Now()
	warm, changed, e := pr402Warm(cold, []xdSrc{src})
	if e != nil || changed != count {
		t.Fatal("exact warm program recode", e, changed, count)
	}
	rec2 := *rec
	rec2.Gen++
	rec2.Pieces, e = s.authWritePieces(context.Background(), warm)
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = s.authProve(&rec2, 0); e != nil {
		t.Fatal("replacement native proof", e)
	}
	if e = s.authPublish(&rec2); e != nil {
		t.Fatal("replacement generation", e)
	}
	rewrite := time.Since(start)
	warmPack, warmPhysical := pr402Pack(t, s, rec2.Pieces)
	w1, r1, a1 := pr402Measure(t, s, &rec2, b)
	// Reverse to cold without matching: actual existing native recoder chooses
	// the priced codec again, and ordinary fresh proof/publication follows.
	start = time.Now()
	cold2, e := xdRecodeFrames(warm, []xdSrc{src}, xdCoders{static: true, lzrc: true}, 0, 0)
	if e != nil {
		t.Fatal(e)
	}
	rec3 := rec2
	rec3.Gen++
	rec3.Pieces, e = s.authWritePieces(context.Background(), cold2)
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = s.authProve(&rec3, 0); e != nil {
		t.Fatal("reverse proof", e)
	}
	if e = s.authPublish(&rec3); e != nil {
		t.Fatal(e)
	}
	reverse := time.Since(start)
	w2, r2, a2 := pr402Measure(t, s, &rec3, b)
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal(e, vr.Issues)
	}
	t.Logf("family=%s native_frames=%d recoded_lzrc=%d cold_blob=%d warm_blob=%d reverse_blob=%d cold_pack=%d warm_pack=%d cold_physical=%d warm_physical=%d cold_whole=%v warm_whole=%v reverse_whole=%v cold_ranges=%v warm_ranges=%v reverse_ranges=%v allocated_cold=%d allocated_warm=%d allocated_reverse=%d native_rewrite=%v native_reverse=%v", name, len(h.frames), changed, len(cold), len(warm), len(cold2), coldPack, warmPack, coldPhysical, warmPhysical, w0, w1, w2, r0, r1, r2, a0, a1, a2, rewrite, reverse)
}
func pr402Pair(t *testing.T, a, b, ext string) ([]byte, []byte) {
	t.Helper()
	var names []string
	e := filepath.WalkDir(a, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() && filepath.Ext(p) == ext {
			rel, e := filepath.Rel(a, p)
			if e != nil {
				return e
			}
			if _, e = os.Stat(filepath.Join(b, rel)); e == nil {
				names = append(names, rel)
			}
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	slices.Sort(names)
	var x, y []byte
	for _, n := range names {
		l, e := os.ReadFile(filepath.Join(a, n))
		if e != nil {
			t.Fatal(e)
		}
		r, e := os.ReadFile(filepath.Join(b, n))
		if e != nil {
			t.Fatal(e)
		}
		if len(x)+len(l) > 4<<20 || len(y)+len(r) > 4<<20 {
			break
		}
		x = append(x, l...)
		y = append(y, r...)
	}
	return x, y
}
func TestBacklogProgramRecode402(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	read := func(p string) []byte {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	a := read("wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt")
	b := read("wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt")
	pr402Case(t, fmt.Sprint("Go"), a, b)
	for _, q := range []struct{ name, a, b, ext string }{{"CLDR", "ref64-structured/cldr-dates/01", "ref64-structured/cldr-dates/02", ".json"}, {"Gateway", "ref72-structured/gateway-crd/01", "ref72-structured/gateway-crd/05", ".yaml"}} {
		a, b := pr402Pair(t, filepath.Join(root, q.a), filepath.Join(root, q.b), q.ext)
		if len(a) == 0 || len(b) == 0 {
			t.Fatal("empty pair")
		}
		pr402Case(t, q.name, a, b)
	}
}
