package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"io/fs"
	"math/rand/v2"
	"path/filepath"
	"syscall"
	"testing"
)

func sa413Alloc(t *testing.T, root string) (int64, int64) {
	t.Helper()
	var l, p int64
	if e := filepath.WalkDir(root, func(_ string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.Type().IsRegular() {
			return nil
		}
		f, e := d.Info()
		if e != nil {
			return e
		}
		l += f.Size()
		p += f.Sys().(*syscall.Stat_t).Blocks * 512
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	return l, p
}
func sa413Child(t *testing.T, s *Store, a, b []byte, depth byte) {
	src := xdSrc{sha: sha256.Sum256(a), data: a}
	idx, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
	if e != nil {
		t.Fatal(e)
	}
	blob, refs, e := xdEncodeOpsPol([]xdSrc{src}, xdFromDw(idx.Match(b)), b, sha256.Sum256(b), xdEncOpts{span: 128 << 10, program: 32 << 10, coding: true, resid: true})
	if e != nil {
		t.Fatal(e)
	}
	rec := &authRecord{SHA: sha256.Sum256(b), Size: int64(len(b)), Gen: 1, Depth: depth, Form: authFormDelta, Bases: refs}
	rec.Pieces, e = s.authWritePieces(context.Background(), blob)
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = s.authProve(rec, 0); e != nil {
		t.Fatal(e)
	}
	if e = s.authPublish(rec); e != nil {
		t.Fatal(e)
	}
}
func sa413Exact(t *testing.T, s *Store, key string, want []byte) {
	t.Helper()
	_, m, e := s.headServed("b", key)
	if e != nil {
		t.Fatal(e)
	}
	p, e := s.readServedRange(m, 0, int64(len(want)))
	if e != nil || !bytes.Equal(p, want) {
		t.Fatal("exact whole", key, e)
	}
	for i := range 24 {
		off := int64((i*97123 + 1913) % (len(want) - 4096))
		p, e = s.readServedRange(m, off, off+4096)
		if e != nil || !bytes.Equal(p, want[off:off+4096]) {
			t.Fatal("exact range", key, off, e)
		}
	}
}

func sa421Deep(t *testing.T, s *Store) {
	t.Helper()
	if r, e := s.Verify(true); e != nil || !r.OK() {
		t.Fatal(e, r.Issues)
	}
}
func TestBacklogSourceLift421(t *testing.T) {
	// Test-only, no live concurrent writer or maintenance; use the existing
	// native proof and monotone depth rule at each recoverable publication.
	const size = 4 << 20
	src := make([]byte, size)
	r := rand.NewPCG(171, 413)
	state, e := r.MarshalBinary()
	if e != nil {
		t.Fatal(e)
	}
	sp := SourceSpec{Segments: []SourceSegment{{Bytes: size, Random: &SourceRandom{Generator: "gopcg", State: []sourceNum{sourceNum("0x" + hex.EncodeToString(state[4:]))}}}}}
	for i := 0; i < size; i += 8 {
		binary.LittleEndian.PutUint64(src[i:], r.Uint64())
	}
	recipe, e := sp.recipe()
	if e != nil {
		t.Fatal(e)
	}
	built, e := recipe.build(t.Context())
	if e != nil {
		t.Fatal(e)
	}
	a := bytes.Clone(src)
	for i := 123; i < size; i += 4093 {
		a[i] ^= 0x39
	}
	b := bytes.Clone(a)
	for i := 252; i < size; i += 8191 {
		b[i] ^= 0x19
	}
	c := bytes.Clone(b)
	for i := 121; i < size; i += 16381 {
		c[i] ^= 0x21
	}
	edits, base, sha, e := srcEdits(built, bytes.NewReader(a), int64(len(a)))
	if e != nil || base != sha256.Sum256(src) || sha != sha256.Sum256(a) {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	m := pr402Put(t, s, "edited", a)
	pr402Put(t, s, "child", b)
	pr402Put(t, s, "grandchild", c)
	pin := &authRecord{SHA: sha, Size: int64(len(a)), Form: authFormPin, Gen: 1}
	for i := range m.chunkCount() {
		pin.Pieces = append(pin.Pieces, authPiece{m.sum(i), m.length(i)})
	}
	if e = s.authPublish(pin); e != nil {
		t.Fatal(e)
	}
	sa413Child(t, s, a, b, 1)
	sa413Child(t, s, b, c, 2)
	sa421Deep(t, s)
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	l0, p0 := sa413Alloc(t, dir)
	// Exact native existing late-adopt semantics remain unchanged.
	held, e := s.declareEdited(t.Context(), &sp, edits, sha, true)
	if e != nil || !held.held {
		t.Fatal("existing pin", e, held.held)
	}
	// A fresh local reference transaction, no production API change:
	// reserve depth in leaf-to-root order, proving each unchanged program.
	for _, x := range []struct {
		key   string
		raw   []byte
		depth byte
	}{{"grandchild", c, 3}, {"child", b, 2}} {
		before, e := s.authLoad(sha256.Sum256(x.raw))
		if e != nil || before == nil {
			t.Fatal(e)
		}
		lifted := *before
		lifted.Depth = x.depth
		lifted.Gen++
		if _, _, e = s.authProve(&lifted, 0); e != nil {
			t.Fatal("exact lifted record", e)
		}
		if e = s.authPublish(&lifted); e != nil {
			t.Fatal(e)
		}
		sa421Deep(t, s)
		sa413Exact(t, s, "edited", a)
		sa413Exact(t, s, "child", b)
		sa413Exact(t, s, "grandchild", c)
		// Native reopen after every intermediate commit: the older base
		// remains usable, and the higher recorded child bound is valid.
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		sa421Deep(t, s)
		sa413Exact(t, s, x.key, x.raw)
		t.Logf("committed_depth_reservation=%s depth=%d exact_reopen=true", x.key, x.depth)
	}
	sink := s.newComponentSink()
	defer sink.Abort()
	baseRec, e := built.stage(sink, base)
	if e != nil {
		t.Fatal(e)
	}
	wr, e := dwDcoreOpenWRecord(bytes.NewReader(edits), int64(len(edits)))
	if e != nil {
		t.Fatal(e)
	}
	pw := &authPieceWriter{sink: componentChunks{sink}, buf: make([]byte, 0, xdPieceSize)}
	if e = wr.copyTo(pw, edits); e != nil {
		t.Fatal(e)
	}
	pieces, e := pw.finish()
	if e != nil {
		t.Fatal(e)
	}
	if e = sink.Flush(); e != nil {
		t.Fatal(e)
	}
	if _, _, e = s.authProveContext(t.Context(), baseRec, nil, 0); e != nil {
		t.Fatal("exact source base", e)
	}
	if e = s.publishSource(baseRec); e != nil {
		t.Fatal(e)
	}
	replacement := &authRecord{SHA: sha, Size: int64(len(a)), Gen: 2, Form: authFormDelta, Depth: 1, Bases: []xdBaseRef{{base, int64(len(src))}}, Pieces: pieces}
	if _, _, e = s.authProve(replacement, 0); e != nil {
		t.Fatal("replacement exact full", e)
	}
	// Existing source pin remains until this ordinary verified publish.
	if e = s.authPublish(replacement); e != nil {
		t.Fatal(e)
	}
	sa421Deep(t, s)
	sa413Exact(t, s, "edited", a)
	sa413Exact(t, s, "child", b)
	sa413Exact(t, s, "grandchild", c)
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	l1, p1 := sa413Alloc(t, dir)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	sa421Deep(t, s)
	sa413Exact(t, s, "edited", a)
	sa413Exact(t, s, "child", b)
	sa413Exact(t, s, "grandchild", c)
	t.Logf("native_chain_depths=1,2,3 prior_logical=%d prior_allocated=%d final_logical=%d final_allocated=%d edits=%d all_exact=true", l0, p0, l1, p1, len(edits))
}
