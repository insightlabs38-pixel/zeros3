package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"path/filepath"
	"slices"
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

type sd429Lift struct {
	sha    [32]byte
	depth  byte
	oldGen uint64
}

func sd429Plan(s *Store, root [32]byte, newDepth byte) ([]sd429Lift, error) {
	files, e := s.authFiles()
	if e != nil {
		return nil, e
	}
	records := map[[32]byte]*authRecord{}
	children := map[[32]byte][][32]byte{}
	for _, h := range files {
		r, e := s.authLoad(h)
		if e != nil {
			return nil, e
		}
		if r == nil {
			continue
		}
		records[h] = r
		for _, b := range r.Bases {
			children[b.SHA] = append(children[b.SHA], h)
		}
	}
	if records[root] == nil {
		return nil, fmt.Errorf("missing root")
	}
	needs := map[[32]byte]byte{root: newDepth}
	queue := [][32]byte{root}
	for len(queue) > 0 {
		parent := queue[0]
		queue = queue[1:]
		d := needs[parent]
		for _, c := range children[parent] {
			old := records[c].Depth
			d2 := max(old, d+1)
			if d2 > authHardDepth {
				return nil, fmt.Errorf("depth budget")
			}
			if d2 > old && d2 > needs[c] {
				needs[c] = d2
				queue = append(queue, c)
			}
		}
	}
	var plan []sd429Lift
	for h, d := range needs {
		if h != root {
			plan = append(plan, sd429Lift{h, d, records[h].Gen})
		}
	}
	slices.SortFunc(plan, func(a, b sd429Lift) int {
		if a.depth != b.depth {
			return int(b.depth) - int(a.depth)
		}
		return bytes.Compare(a.sha[:], b.sha[:])
	})
	return plan, nil
}
func sd429Joint(t *testing.T, s *Store, b, c, d []byte) {
	t.Helper()
	half := int64(len(d) / 2)
	bs := []xdSrc{{sha: sha256.Sum256(b), data: b}, {sha: sha256.Sum256(c), data: c}}
	ops := []xdOp{{tpos: 0, n: half, base: 0, off: 0}, {tpos: half, n: half, base: 1, off: half}}
	blob, refs, e := xdEncodeOpsPol(bs, ops, d, sha256.Sum256(d), xdEncOpts{span: 128 << 10, program: 32 << 10, coding: true})
	if e != nil || len(refs) != 2 {
		t.Fatal("native two-base joint", e, len(refs))
	}
	rec := &authRecord{SHA: sha256.Sum256(d), Size: int64(len(d)), Gen: 1, Depth: 2, Form: authFormDelta, Bases: refs}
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
func TestBacklogSourceDAG429(t *testing.T) {
	const size = 4 << 20
	src := make([]byte, size)
	r := rand.NewPCG(171, 413)
	state, e := r.MarshalBinary()
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < size; i += 8 {
		binary.LittleEndian.PutUint64(src[i:], r.Uint64())
	}
	sp := SourceSpec{Segments: []SourceSegment{{Bytes: size, Random: &SourceRandom{Generator: "gopcg", State: []sourceNum{sourceNum("0x" + hex.EncodeToString(state[4:]))}}}}}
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
	b, c := bytes.Clone(a), bytes.Clone(a)
	for i := 173; i < size; i += 8191 {
		b[i] ^= 0x19
	}
	for i := 211; i < size; i += 7919 {
		c[i] ^= 0x21
	}
	d := append(bytes.Clone(b[:size/2]), c[size/2:]...)
	ee := bytes.Clone(d)
	for i := 263; i < size; i += 16381 {
		ee[i] ^= 0x17
	}
	f := bytes.Clone(ee)
	f[319] ^= 1
	edits, base, sha, e := srcEdits(built, bytes.NewReader(a), int64(len(a)))
	if e != nil || sha != sha256.Sum256(a) || base != sha256.Sum256(src) {
		t.Fatal(e)
	}
	for _, deep := range []bool{true, false} {
		dir := t.TempDir()
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		m := pr402Put(t, s, "a", a)
		pr402Put(t, s, "b", b)
		pr402Put(t, s, "c", c)
		pr402Put(t, s, "d", d)
		pr402Put(t, s, "e", ee)
		if deep {
			pr402Put(t, s, "f", f)
		}
		pin := &authRecord{SHA: sha, Size: size, Form: authFormPin, Gen: 1}
		for i := range m.chunkCount() {
			pin.Pieces = append(pin.Pieces, authPiece{baseSum(m, i), m.length(i)})
		}
		if e = s.authPublish(pin); e != nil {
			t.Fatal(e)
		}
		sa413Child(t, s, a, b, 1)
		sa413Child(t, s, a, c, 1)
		sd429Joint(t, s, b, c, d)
		sa413Child(t, s, d, ee, 3)
		if deep {
			sa413Child(t, s, ee, f, 4)
		}
		sa421Deep(t, s)
		plan, e := sd429Plan(s, sha, 1)
		if deep {
			if e == nil || len(plan) != 0 {
				t.Fatal("depth preflight must refuse")
			}
			sa421Deep(t, s)
			sa413Exact(t, s, "f", f)
			s.Close()
			t.Log("depth overflow refused before any reservation")
			continue
		}
		if e != nil || len(plan) != 4 {
			t.Fatal("exact branch plan", e, len(plan))
		}
		for _, x := range plan {
			r, e := s.authLoad(x.sha)
			if e != nil || r == nil || r.Gen != x.oldGen {
				t.Fatal("generation changed", e)
			}
			rec := *r
			rec.Depth = x.depth
			rec.Gen++
			if _, _, e = s.authProve(&rec, 0); e != nil {
				t.Fatal(e)
			}
			if e = s.authPublish(&rec); e != nil {
				t.Fatal(e)
			}
			sa421Deep(t, s)
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			sa421Deep(t, s)
			t.Logf("actual dependency reserved depth=%d exact_reopen=true", x.depth)
		}
		sink := s.newComponentSink()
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
			t.Fatal(e)
		}
		if e = s.publishSource(baseRec); e != nil {
			t.Fatal(e)
		}
		replacement := &authRecord{SHA: sha, Size: size, Gen: 2, Depth: 1, Form: authFormDelta, Bases: []xdBaseRef{{base, size}}, Pieces: pieces}
		if _, _, e = s.authProve(replacement, 0); e != nil {
			t.Fatal(e)
		}
		if e = s.authPublish(replacement); e != nil {
			t.Fatal(e)
		}
		sink.Abort()
		sa421Deep(t, s)
		for k, b := range map[string][]byte{"a": a, "b": b, "c": c, "d": d, "e": ee} {
			sa413Exact(t, s, k, b)
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
func baseSum(m *servedManifest, i int) [32]byte { return m.sum(i) }
