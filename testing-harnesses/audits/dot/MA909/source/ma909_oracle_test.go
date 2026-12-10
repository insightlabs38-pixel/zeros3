package main

import (
	"bytes"
	"encoding/binary"
	"sort"
)

func ma909Oracle(codec uint64, recs []carIndexRec) []byte {
	rs := append([]carIndexRec(nil), recs...)
	sort.SliceStable(rs, func(i, j int) bool {
		a, b := rs[i], rs[j]
		if a.mh != b.mh {
			return a.mh < b.mh
		}
		if len(a.digest) != len(b.digest) {
			return len(a.digest) < len(b.digest)
		}
		if c := bytes.Compare(a.digest, b.digest); c != 0 {
			return c < 0
		}
		return a.offset < b.offset
	})
	out := binary.AppendUvarint(nil, codec)
	le32 := func(v uint32) { out = binary.LittleEndian.AppendUint32(out, v) }
	le64 := func(v uint64) { out = binary.LittleEndian.AppendUint64(out, v) }
	type run struct{ lo, hi int }
	groups := func(rs []carIndexRec, key func(carIndexRec) uint64) []run {
		var out []run
		for i := 0; i < len(rs); {
			j := i
			for j < len(rs) && key(rs[j]) == key(rs[i]) {
				j++
			}
			out = append(out, run{i, j})
			i = j
		}
		return out
	}
	widthRuns := func(rs []carIndexRec) {
		wr := groups(rs, func(r carIndexRec) uint64 { return uint64(len(r.digest)) })
		le32(uint32(len(wr)))
		for _, g := range wr {
			w := len(rs[g.lo].digest) + 8
			le32(uint32(w))
			le64(uint64(w * (g.hi - g.lo)))
			for _, r := range rs[g.lo:g.hi] {
				out = append(out, r.digest...)
				le64(r.offset)
			}
		}
	}
	if codec == carIdxSorted {
		widthRuns(rs)
		return out
	}
	mr := groups(rs, func(r carIndexRec) uint64 { return r.mh })
	le32(uint32(len(mr)))
	for _, g := range mr {
		le64(rs[g.lo].mh)
		widthRuns(rs[g.lo:g.hi])
	}
	return out
}
