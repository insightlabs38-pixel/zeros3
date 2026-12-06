package main

import (
	"bytes"
	"fmt"
	"sort"
	"testing"
)

const (
	ordExact73 byte = shared73 + iota + 1
	ordShape73
	ordShared73
)

type blobLoc73 struct{ pre, lo, hi int }

func blobs73(t testing.TB, a asset116) []blobLoc73 {
	t.Helper()
	f := a.f
	b := a.buf[f.Blob.Off : f.Blob.Off+f.Blob.Size]
	n, e := repCLscanHeapEntries(b, nil)
	if e != nil {
		t.Fatal(a.name, e)
	}
	es := make([]repCLBlobEntry, n)
	_, e = repCLscanHeapEntries(b, es)
	if e != nil {
		t.Fatal(e)
	}
	pm := repCLposMap{f.Excised}
	x := make([]blobLoc73, 0, n)
	for _, q := range es {
		pre, lo, hi := pm.payload(f.Blob.Off+int64(q.Off)), pm.payload(f.Blob.Off+int64(q.DataOff)), pm.payload(f.Blob.Off+int64(q.DataOff)+int64(q.Len))
		if hi-lo != int(q.Len) || (lo-pre != 1 && lo-pre != 2 && lo-pre != 4) {
			t.Fatal("blob record geometry")
		}
		x = append(x, blobLoc73{pre, lo, hi})
	}
	return x
}

// The length prefixes are already part of the authentic payload. Do not pay
// for a second sequence of positional deltas for dictionary hits.
func ordinal73(part []byte, ss []sig73, loc []blobLoc73, start int, mode byte, shared []string, limit int) ([]byte, int, error) {
	if len(ss) == 0 || len(loc) == 0 || len(loc) > 16384 {
		return nil, 0, nil
	}
	var s [repCLNumStreams][]byte
	raw, e := repIXSplitCompInto(part, s[:])
	if e != nil {
		return nil, 0, e
	}
	kind := shape73
	if mode == ordExact73 {
		kind = exact73
	}
	keys := shared
	if mode == ordFrag73 {
		keys = fragments73(ss, abs73(limit), limit > 0)
	} else if mode != ordShared73 {
		keys = keys73(ss, kind, limit, 2)
	}
	if len(keys) == 0 {
		return nil, 0, nil
	}
	index := make(map[string]int, len(keys))
	var fi fragIndex73
	if mode == ordFrag73 {
		fi = indexFragments73(keys)
	}
	for j, k := range keys {
		index[k] = j
	}
	first, last := loc[0].pre-start, 0
	if first < 0 || loc[len(loc)-1].hi-start > len(raw) {
		return nil, 0, fmt.Errorf("ordinal bounds")
	}
	var lit, ids, widths []byte
	flags := make([]byte, (len(loc)+7)/8)
	n, j := 0, 0
	for i, x := range loc {
		if i > 0 && loc[i-1].hi != x.pre {
			return nil, 0, nil
		}
		for j < len(ss) && ss[j].lo < x.lo {
			j++
		}
		if j == len(ss) || ss[j].lo != x.lo {
			continue
		}
		o := ss[j]
		lo, hi := x.lo-start, x.hi-start
		if o.hi != x.hi || !bytes.Equal(o.masked, raw[lo:hi]) {
			return nil, 0, fmt.Errorf("ordinal signature span")
		}
		if mode == ordFrag73 {
			code := encodeFragments73(o.masked, keys, fi)
			if len(code) == 0 {
				continue
			}
			ids = append(put73(ids, len(code)), code...)
		} else {
			id, ok := index[key73(o, kind)]
			if !ok {
				continue
			}
			ids = put73(ids, id)
			if kind != exact73 {
				widths = append(widths, o.widths...)
			}
		}
		lit = append(lit, raw[last:lo]...)
		last = hi
		flags[i/8] |= 1 << (i % 8)
		n++
	}
	if n == 0 {
		return nil, 0, nil
	}
	lit = append(lit, raw[last:]...)
	b := append(bytes.Clone(magic73), mode)
	b = put73(b, len(raw))
	if mode != ordShared73 {
		b = put73(b, len(keys))
		for _, k := range keys {
			b = putStr73(b, k)
		}
	}
	b = put73(b, first)
	b = put73(b, len(loc))
	b = append(b, flags...)
	for _, q := range [][]byte{ids, widths, lit} {
		b = append(put73(b, len(q)), q...)
	}
	for _, q := range s {
		b = append(put73(b, len(q)), q...)
	}
	return b, n, nil
}
func decodeOrdinal73(r *reader73, mode byte, outN int, shared []string) ([]byte, error) {
	keys := shared
	if mode != ordShared73 {
		keys = make([]string, r.num(512))
		for i := range keys {
			keys[i] = string(r.vec(257))
			if len(keys[i]) == 0 {
				return nil, fmt.Errorf("empty ordinal key")
			}
		}
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("missing ordinal dictionary")
	}
	first, n := r.num(outN), r.num(16384)
	flags := r.take((n + 7) / 8)
	ids, ws, ls := reader73{b: r.vec(max73)}, reader73{b: r.vec(max73)}, reader73{b: r.vec(max73)}
	var s [repCLNumStreams][]byte
	for i := range s {
		s[i] = r.vec(max73)
	}
	if r.err != nil || len(r.b) != 0 {
		return nil, fmt.Errorf("ordinal extents")
	}
	out := append(make([]byte, 0, outN), ls.take(first)...)
	cache := map[int]shapeDec73{}
	for i := 0; i < n; i++ {
		// Borrow the input so the original, possibly wider, prefix is copied verbatim.
		q := repCLsigp{b: ls.b}
		n0, w := q.cu()
		if q.bad || n0 > uint32(outN-len(out)) {
			return nil, fmt.Errorf("ordinal prefix")
		}
		out = append(out, ls.take(w)...)
		before := len(out)
		if (flags[i/8]>>(i%8))&1 == 0 {
			out = append(out, ls.take(int(n0))...)
		} else if mode == ordFrag73 {
			var e error
			out, e = decodeFragments73(out, ids.vec(int(n0)), keys, int(n0))
			if e != nil || ids.err != nil {
				return nil, fmt.Errorf("ordinal fragment: %v", e)
			}
		} else {
			id := ids.num(len(keys) - 1)
			if ids.err != nil {
				return nil, ids.err
			}
			if mode == ordExact73 {
				out = append(out, keys[id]...)
			} else {
				a, ok := cache[id]
				if !ok {
					var e error
					a, e = prepShape73(keys[id])
					if e != nil {
						return nil, e
					}
					cache[id] = a
				}
				var e error
				out, e = expandShape73(out, a, ws.take((len(a.off)+3)/4))
				if e != nil {
					return nil, e
				}
			}
		}
		if len(out)-before != int(n0) || len(out) > outN || ls.err != nil {
			return nil, fmt.Errorf("ordinal payload extent")
		}
	}
	out = append(out, ls.b...)
	if len(out) != outN || len(ids.b)+len(ws.b) != 0 || ls.err != nil || ws.err != nil {
		return nil, fmt.Errorf("ordinal tail")
	}
	return repIXPackComp(out, s[:]), nil
}
func selectLoc73(q []blobLoc73, lo, hi int) []blobLoc73 {
	i := sort.Search(len(q), func(i int) bool { return q[i].pre >= lo })
	j := sort.Search(len(q), func(i int) bool { return q[i].hi > hi })
	if j < i {
		return nil
	}
	return q[i:j]
}

// This removes material without recovery bytes. It is not a codec or a formal
// upper bound; it estimates how much isolated signature material stock DEFLATE charges.
func elide73(t testing.TB, comp *packCompressor, part []byte, ss []sig73, start int) int {
	t.Helper()
	if len(ss) == 0 {
		return 0
	}
	var s [repCLNumStreams][]byte
	raw, e := repIXSplitCompInto(part, s[:])
	if e != nil {
		t.Fatal(e)
	}
	orig, _ := comp.encode(part)
	n0 := len(orig)
	var p []byte
	last := 0
	for _, x := range ss {
		lo, hi := x.lo-start, x.hi-start
		if lo < last || hi > len(raw) || !bytes.Equal(x.masked, raw[lo:hi]) {
			t.Fatal("oracle signature span")
		}
		p = append(p, raw[last:lo]...)
		last = hi
	}
	p = append(p, raw[last:]...)
	out, _ := comp.encode(repIXPackComp(p, s[:]))
	return n0 - len(out)
}

func abs73(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
