package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"slices"
	"sort"
	"testing"
)

var magic73 = []byte{0x80, 0, 'T', '7', '3'}

const max73 = 16 << 20

const (
	raw73 byte = iota
	exact73
	shape73
	lane73
	shared73
)

type sig73 struct {
	lo, hi                int
	k                     byte
	masked, shape, widths []byte
}

func widthCode73(n int) byte {
	switch n {
	case 1:
		return 0
	case 2:
		return 1
	case 4:
		return 2
	}
	panic("invalid CLR slot width")
}
func signatures73(t testing.TB, a asset116) []sig73 {
	t.Helper()
	d := &repCLclrSource{r: bytes.NewReader(a.buf), size: int64(len(a.buf)), lo: -1}
	c, e := repCLnewCtxAt(a.f, d, 3)
	if e != nil {
		t.Fatal(a.name, e)
	}
	m := repCLderiveMarksAt(c)
	pm := repCLposMap{a.f.Excised}
	var out []sig73
	var local [24]repCLSigSlot
	for i, en := range c.Blobs {
		if m[i] == repCLBlobOpaque || en.Len == 0 {
			continue
		}
		b := c.blob[en.DataOff : en.DataOff+en.Len]
		q, _, ok := repCLparseSigInto(m[i], b, true, false, local[:0])
		if !ok {
			t.Fatal("marked signature", a.name, i)
		}
		src := a.f.Blob.Off + int64(en.DataOff)
		lo := pm.payload(src)
		hi := pm.payload(src + int64(en.Len))
		if hi-lo != len(b) {
			t.Fatal(a.name, "split excised signature")
		}
		v := sig73{lo: lo, hi: hi, k: m[i], masked: bytes.Clone(b), widths: make([]byte, (len(q)+3)/4)}
		prev := 0
		for j, x := range q {
			repCLmaskCompressed(v.masked[x.Off:], x.Width)
			v.shape = append(append(v.shape, b[prev:x.Off]...), 0)
			v.widths[j/4] |= widthCode73(x.Width) << (2 * (j % 4))
			prev = x.Off + x.Width
		}
		v.shape = append(v.shape, b[prev:]...)
		out = append(out, v)
	}
	if !sort.SliceIsSorted(out, func(i, j int) bool { return out[i].lo < out[j].lo }) {
		t.Fatal("signature coordinates")
	}
	return out
}
func key73(s sig73, mode byte) string {
	if mode == exact73 {
		return string(s.masked)
	}
	return string(append([]byte{s.k}, s.shape...))
}

type choice73 struct {
	key      string
	n, score int
}

func keys73(ss []sig73, mode byte, limit, minCount int) []string {
	m := map[string]choice73{}
	for _, s := range ss {
		if len(s.masked) < 3 || len(s.masked) > 256 || len(s.widths) > 24 {
			continue
		}
		k := key73(s, mode)
		x := m[k]
		x.key = k
		x.n++
		// A rough positive-margin filter only. The outer V1 cost is measured separately.
		x.score += len(s.masked) - 2
		if mode != exact73 {
			x.score -= len(s.widths)
		}
		m[k] = x
	}
	out := make([]choice73, 0, len(m))
	for _, k := range m {
		k.score -= len(k.key) + 2
		if k.n >= minCount && k.score > 0 {
			out = append(out, k)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].score != out[j].score {
			return out[i].score > out[j].score
		}
		return out[i].key < out[j].key
	})
	keys := make([]string, 0, min(limit, len(out)))
	for _, x := range out[:min(len(out), limit)] {
		keys = append(keys, x.key)
	}
	return keys
}
func put73(dst []byte, n int) []byte       { return binary.AppendUvarint(dst, uint64(n)) }
func putStr73(dst []byte, s string) []byte { return append(put73(dst, len(s)), s...) }

type reader73 struct {
	b   []byte
	err error
}

func (r *reader73) num(limit int) int {
	n, k := binary.Uvarint(r.b)
	if r.err != nil {
		return 0
	}
	if k <= 0 || n > uint64(limit) {
		r.err = fmt.Errorf("template bounded integer")
		return 0
	}
	r.b = r.b[k:]
	return int(n)
}
func (r *reader73) take(n int) []byte {
	if r.err != nil {
		return nil
	}
	if n < 0 || n > len(r.b) {
		r.err = fmt.Errorf("template bounded bytes")
		return nil
	}
	v := r.b[:n]
	r.b = r.b[n:]
	return v
}
func (r *reader73) vec(limit int) []byte { return r.take(r.num(limit)) }
func dictionary73(keys []string) []byte {
	b := append([]byte(nil), []byte("D73")...)
	b = put73(b, len(keys))
	for _, k := range keys {
		b = putStr73(b, k)
	}
	return b
}
func parseDictionary73(b []byte) ([]string, error) {
	r := reader73{b: b}
	if !bytes.Equal(r.take(3), []byte("D73")) {
		return nil, fmt.Errorf("signature dictionary header")
	}
	keys := make([]string, r.num(4096))
	for i := range keys {
		keys[i] = string(r.vec(256 + 1))
	}
	if r.err != nil || len(r.b) != 0 {
		return nil, fmt.Errorf("signature dictionary extent: %v", r.err)
	}
	return keys, nil
}

type sigEvent73 struct {
	lo, hi, id int
	w          []byte
	b          []byte
}

func codePart73(part []byte, ss []sig73, start int, mode byte, shared []string, bound int) ([]byte, int, error) {
	if mode == raw73 || len(ss) == 0 {
		return nil, 0, nil
	}
	var s [repCLNumStreams][]byte
	raw, e := repIXSplitCompInto(part, s[:])
	if e != nil {
		return nil, 0, e
	}
	var keys []string
	switch mode {
	case exact73, shape73:
		keys = keys73(ss, mode, bound, 2)
	case shared73:
		keys = shared
	case lane73:
	default:
		return nil, 0, fmt.Errorf("invalid mode")
	}
	if len(keys) == 0 && mode != lane73 {
		return nil, 0, nil
	}
	idx := make(map[string]int, len(keys))
	for i, k := range keys {
		idx[k] = i
	}
	var ops []sigEvent73
	for _, q := range ss {
		lo, hi := q.lo-start, q.hi-start
		if lo < 0 || hi > len(raw) {
			continue
		}
		if !bytes.Equal(q.masked, raw[lo:hi]) {
			return nil, 0, fmt.Errorf("native signature mask mismatch at %d", q.lo)
		}
		if mode == lane73 {
			ops = append(ops, sigEvent73{lo: lo, hi: hi, id: int(q.k), b: q.masked})
		} else if id, ok := idx[key73(q, mode)]; ok {
			w := q.widths
			if mode == exact73 {
				w = nil
			}
			ops = append(ops, sigEvent73{lo: lo, hi: hi, id: id, w: w})
		}
	}
	if len(ops) == 0 {
		return nil, 0, nil
	}
	// Store each original reference stream byte-for-byte; only payload coordinates change.
	b := append(bytes.Clone(magic73), mode)
	b = put73(b, len(raw))
	if mode == exact73 || mode == shape73 {
		b = put73(b, len(keys))
		for _, k := range keys {
			b = putStr73(b, k)
		}
	}
	b = put73(b, len(ops))
	var lit, side, wids []byte
	var byKind [repCLnumBlobKinds][]byte
	prev := 0
	for _, o := range ops {
		if o.lo < prev {
			return nil, 0, fmt.Errorf("overlapping template positions")
		}
		b = put73(b, o.lo-prev)
		b = put73(b, o.id)
		lit = append(lit, raw[prev:o.lo]...)
		if mode == lane73 {
			b = put73(b, len(o.b))
			byKind[o.id] = append(byKind[o.id], o.b...)
		}
		wids = append(wids, o.w...)
		prev = o.hi
	}
	lit = append(lit, raw[prev:]...)
	if mode == lane73 {
		for _, q := range byKind {
			side = append(put73(side, len(q)), q...)
		}
	}
	b = append(put73(b, len(lit)), lit...)
	b = append(put73(b, len(wids)), wids...)
	b = append(put73(b, len(side)), side...)
	for _, q := range s {
		b = append(put73(b, len(q)), q...)
	}
	return b, len(ops), nil
}

type shapeDec73 struct {
	b   []byte
	off []repCLSigSlot
}

func prepShape73(s string) (shapeDec73, error) {
	if len(s) < 2 {
		return shapeDec73{}, fmt.Errorf("empty shape")
	}
	q := []byte(s[1:])
	ref, ok := repCLParseSig(s[0], q, false)
	if !ok {
		return shapeDec73{}, fmt.Errorf("invalid signature shape")
	}
	for _, z := range ref {
		if z.Width != 1 || z.Val != 0 {
			return shapeDec73{}, fmt.Errorf("noncanonical signature hole")
		}
	}
	return shapeDec73{q, ref}, nil
}
func expandShape73(out []byte, q shapeDec73, w []byte) ([]byte, error) {
	if len(w) != (len(q.off)+3)/4 {
		return nil, fmt.Errorf("signature widths")
	}
	prev := 0
	for i, z := range q.off {
		out = append(out, q.b[prev:z.Off]...)
		switch (w[i/4] >> (2 * (i % 4))) & 3 {
		case 0:
			out = append(out, 0)
		case 1:
			out = append(out, 0x80, 0)
		case 2:
			out = append(out, 0xc0, 0, 0, 0)
		default:
			return nil, fmt.Errorf("signature width code")
		}
		prev = z.Off + 1
	}
	return append(out, q.b[prev:]...), nil
}
func decodePart73(b []byte, shared []string) ([]byte, error) {
	if !bytes.HasPrefix(b, magic73) {
		return b, nil
	}
	r := reader73{b: b[len(magic73):]}
	q := r.take(1)
	if len(q) != 1 || q[0] < exact73 || q[0] > dictRefs73 {
		return nil, fmt.Errorf("signature lane")
	}
	mode := q[0]
	if mode >= shufRefs73 {
		return unpackRefs73(&r, mode)
	}
	outN := r.num(max73)
	if mode >= ordExact73 {
		return decodeOrdinal73(&r, mode, outN, shared)
	}
	var keys []string
	if mode == exact73 || mode == shape73 {
		keys = make([]string, r.num(512))
		for i := range keys {
			keys[i] = string(r.vec(257))
			if len(keys[i]) == 0 {
				return nil, fmt.Errorf("empty template key")
			}
		}
	} else if mode == shared73 {
		keys = shared
	}
	shapes := make(map[int]shapeDec73)
	ops := make([]sigEvent73, r.num(16384))
	for i := range ops {
		ops[i].lo = r.num(outN)
		if mode == lane73 {
			ops[i].id = r.num(int(repCLnumBlobKinds) - 1)
			ops[i].hi = r.num(outN)
		} else {
			ops[i].id = r.num(max(0, len(keys)-1))
			if len(keys) == 0 {
				return nil, fmt.Errorf("empty template dictionary")
			}
		}
	}
	l, w, lane := reader73{b: r.vec(max73)}, reader73{b: r.vec(max73)}, reader73{b: r.vec(max73)}
	var byKind [repCLnumBlobKinds]reader73
	if mode == lane73 {
		for i := range byKind {
			byKind[i].b = lane.vec(max73)
		}
	}
	var s [repCLNumStreams][]byte
	for i := range s {
		s[i] = r.vec(max73)
	}
	if r.err != nil || lane.err != nil || len(r.b)+len(lane.b) != 0 {
		return nil, fmt.Errorf("template component extents")
	}
	out := make([]byte, 0, outN)
	for _, o := range ops {
		out = append(out, l.take(o.lo)...)
		switch mode {
		case exact73:
			out = append(out, keys[o.id]...)
		case lane73:
			out = append(out, byKind[o.id].take(o.hi)...)
		case shape73, shared73:
			x, ok := shapes[o.id]
			if !ok {
				var e error
				x, e = prepShape73(keys[o.id])
				if e != nil {
					return nil, e
				}
				shapes[o.id] = x
			}
			var e error
			out, e = expandShape73(out, x, w.take((len(x.off)+3)/4))
			if e != nil {
				return nil, e
			}
		}
		if len(out) > outN || l.err != nil || w.err != nil {
			return nil, fmt.Errorf("template output bounds")
		}
	}
	for _, q := range byKind {
		if q.err != nil || len(q.b) != 0 {
			return nil, fmt.Errorf("template lane extents")
		}
	}
	out = append(out, l.b...)
	if len(out) != outN || len(w.b) != 0 {
		return nil, fmt.Errorf("template logical length")
	}
	return repIXPackComp(out, s[:]), nil
}

type native73 struct {
	a     asset116
	cuts  []int
	parts [][]byte
	meta  []byte
	sig   []sig73
	blobs []blobLoc73
	hash  [32]byte
}

func nativeAsset73(t testing.TB, a asset116) native73 {
	t.Helper()
	n := native73{a: a, sig: signatures73(t, a), blobs: blobs73(t, a), hash: sha256.Sum256(a.buf)}
	r, e := repCLEncodeAt(a.f, bytes.NewReader(a.buf), repCLStreamConfig{Auto: 12, TempDir: t.TempDir(),
		Cut:  func(p io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(p, s, 4096) },
		Emit: func(b []byte) error { n.parts = append(n.parts, bytes.Clone(b)); return nil },
	})
	if e != nil {
		t.Fatal(a.name, e)
	}
	n.cuts = slices.Clone(r.Cuts)
	n.meta = r.Meta
	if len(n.parts) != len(n.cuts) {
		t.Fatal("physical geometry")
	}
	return n
}
