package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type ba411Query struct {
	offset int64
	frames []int
}

func ba411Encode(t *testing.T, s *Store, base, body []byte, gen uint64) (*authRecord, *xdHeader) {
	t.Helper()
	src := xdSrc{sha: sha256.Sum256(base), data: base}
	idx, e := dwDcoreBuildIndex([][]byte{base}, dwDcoreDefaultParams())
	if e != nil {
		t.Fatal(e)
	}
	blob, _, e := xdEncodeOpsPol([]xdSrc{src}, xdFromDw(idx.Match(body)), body, sha256.Sum256(body), xdEncOpts{span: 128 << 10, program: 8 << 10, coding: true, resid: true, dict: true, demote: true})
	if e != nil {
		t.Fatal(e)
	}
	blob, e = xdRecodeFrames(blob, []xdSrc{src}, xdCoders{static: true, lzrc: true}, 0, 0)
	if e != nil {
		t.Fatal(e)
	}
	h, m, e := xdParseHeader(blob)
	if e != nil || m {
		t.Fatal(e)
	}
	rec := &authRecord{SHA: sha256.Sum256(body), Size: int64(len(body)), Gen: 1, Depth: byte(gen), Form: authFormDelta, Bases: h.bases}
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
	return rec, &h
}
func ba411Trace(t *testing.T, s *Store, target *authRecord, want []byte, anchor *authRecord, h *xdHeader, start int) []ba411Query {
	t.Helper()
	by := map[int64]int{}
	for i, f := range h.frames {
		by[f.tpos] = i
	}
	out := []ba411Query{}
	for k := range 128 {
		off := int64((k*97123 + start) % (len(want) - 4096))
		c := s.newAuthCtx()
		c.cc = nil
		c.sparse = true
		c.ranged = true
		q := ba411Query{offset: off}
		c.trace = func(kind byte, sha [32]byte, at, n int64) {
			if kind != 'p' || sha != anchor.SHA {
				return
			}
			i, ok := by[at]
			if !ok {
				t.Fatal("native base program identity")
			}
			q.frames = append(q.frames, i)
		}
		b, _, e := c.body(target.SHA, target.Size, 0)
		if e != nil {
			t.Fatal(e)
		}
		p := make([]byte, 4096)
		n, e := b.ReadAt(p, off)
		c.close()
		if e != nil || n != 4096 || !bytes.Equal(p, want[off:off+4096]) {
			t.Fatal("native exact trace read", e, n)
		}
		out = append(out, q)
	}
	return out
}

func ba411WholeTrace(t *testing.T, s *Store, base *authRecord, h *xdHeader, want []byte) []ba411Query {
	t.Helper()
	by := map[int64]int{}
	for i, f := range h.frames {
		by[f.tpos] = i
	}
	q := ba411Query{}
	c := s.newAuthScanCtx()
	c.trace = func(kind byte, sha [32]byte, at, n int64) {
		if kind == 'p' && sha == base.SHA {
			i, ok := by[at]
			if !ok {
				t.Fatal("native base frame whole trace")
			}
			q.frames = append(q.frames, i)
		}
	}
	body, _, e := c.body(base.SHA, base.Size, 0)
	if e != nil {
		t.Fatal(e)
	}
	p := make([]byte, len(want))
	n, e := body.ReadAt(p, 0)
	c.close()
	if e != nil || n != len(p) || !bytes.Equal(p, want) {
		t.Fatal("native whole", e, n)
	}
	return []ba411Query{q}
}
func ba411Cost(q []ba411Query, frames []xdFrame, positions []int64, block int64) (int64, int64) {
	var windows, trans int64
	for _, r := range q {
		seen := map[int64]bool{}
		prev := int64(-1)
		for _, i := range r.frames {
			lo, hi := positions[i]/block, (positions[i]+frames[i].plen-1)/block
			for p := lo; p <= hi; p++ {
				seen[p] = true
				if p != prev {
					trans++
					prev = p
				}
			}
		}
		windows += int64(len(seen))
	}
	return windows, trans
}
func ba411Case(t *testing.T, name string, srcs [][]byte) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	m := pr402Put(t, s, "A", srcs[0])
	for i, b := range srcs[1:] {
		pr402Put(t, s, string(rune('B'+i)), b)
	}
	pin := &authRecord{SHA: sha256.Sum256(srcs[0]), Size: int64(len(srcs[0])), Form: authFormPin, Gen: 1}
	for i := range m.chunkCount() {
		pin.Pieces = append(pin.Pieces, authPiece{m.sum(i), m.length(i)})
	}
	if e = s.authPublish(pin); e != nil {
		t.Fatal(e)
	}
	base, h := ba411Encode(t, s, srcs[0], srcs[1], 1)
	var train, test []ba411Query
	for _, v := range srcs[2:] {
		rec, _ := ba411Encode(t, s, srcs[1], v, 2)
		train = append(train, ba411Trace(t, s, rec, v, base, h, 1913)...)
		test = append(test, ba411Trace(t, s, rec, v, base, h, 47981)...)
	}
	direct := ba411Trace(t, s, base, srcs[1], base, h, 34671)
	whole := ba411WholeTrace(t, s, base, h, srcs[1])
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal(e, v.Issues)
	}
	n := len(h.frames)
	stock := make([]int64, n)
	hits := make([][]int64, n)
	order := make([]int, n)
	for i, f := range h.frames {
		stock[i] = f.poff
		order[i] = i
	}
	for _, q := range train {
		for _, i := range q.frames {
			hits[i] = append(hits[i], q.offset)
		}
	}
	median := make([]int64, n)
	for i, a := range hits {
		median[i] = h.frames[i].tpos
		if len(a) > 0 {
			slices.Sort(a)
			median[i] = a[len(a)/2]
		}
	}
	slices.SortStableFunc(order, func(a, b int) int {
		if median[a] < median[b] {
			return -1
		}
		if median[a] > median[b] {
			return 1
		}
		return 0
	})
	alt := make([]int64, n)
	at := h.hdrLen + int64(16*n)
	for _, i := range order {
		alt[i] = at
		at += h.frames[i].plen
	}
	for _, q := range []struct {
		name string
		q    []ba411Query
	}{{"train", train}, {"heldout-target", test}, {"direct-base", direct}, {"direct-base-whole", whole}} {
		total := 0
		for _, r := range q.q {
			total += len(r.frames)
		}
		if total == 0 {
			t.Fatal("trace has no base programs", name, q.name)
		}
		for _, block := range []int64{8 << 10, 32 << 10, 128 << 10} {
			a, b := ba411Cost(q.q, h.frames, stock, block)
			c, d := ba411Cost(q.q, h.frames, alt, block)
			t.Logf("family=%s lane=%s queries=%d native_base_frames=%d actual_program_events=%d bytes=%d model_block=%d stock_windows=%d alternative_windows=%d stock_transitions=%d alternative_transitions=%d prospective_mapping_bytes=%d", name, q.name, len(q.q), n, total, at, block, a, c, b, d, 16*n)
		}
	}
}
func TestBacklogBaseAccess411(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	read := func(p string) []byte {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	ids := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "acf2bf82de896654b4f975ba9620f85de9106e7e", "6a8f18084021014b79f5b379c56c77554baa746e"}
	var a, b [][]byte
	for i, id := range ids {
		a = append(a, read("wholetrace47/corpus/"+id+".go.txt"))
		if i != 2 {
			p := read("exe71/" + id + "/zeros3")
			b = append(b, p[:8<<20])
		}
	}
	ba411Case(t, "Go", a)
	ba411Case(t, "ELF-window", b)
}
