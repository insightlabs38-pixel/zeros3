package main

import (
	"cmp"
	"io"
	"slices"
)

func (v *volView) readBlocks423(p []byte, b0 uint64, rows []volRow) error {
	type piece struct {
		src, n, dst int64 // src: in the stream of chunks
	}
	pos := int64(0) // p[:pos] is final
	sm := &servedManifest{}
	var pieces []piece
	total, sorted := int64(0), true
	var recent [128]int
	for i := range rows {
		r := &rows[i]
		if r.kind != volData {
			continue
		}
		o, n := int64(r.start-b0)<<v.geo.blockLog, r.bytes()
		clear(p[pos:o])
		pos = o + n
		k := len(sm.ends)
		slot := int(r.sum[0]) & 127
		if j := recent[slot] - 1; j >= 0 && sm.sum(j) == r.sum && sm.length(j) == int64(r.clen) {
			k = j
		} else if !r.whole() { // its other parts are near, if any
			for j := k - 1; j >= max(0, k-8); j-- {
				if sm.sum(j) == r.sum {
					k = j
					break
				}
			}
		}
		if k == len(sm.ends) {
			total += int64(r.clen)
			sm.sums, sm.ends = append(sm.sums, r.sum[:]...), append(sm.ends, total)
		}
		recent[slot] = k + 1
		x := piece{sm.start(k) + int64(r.off), n, o}
		sorted = sorted && (len(pieces) == 0 || pieces[len(pieces)-1].src <= x.src)
		pieces = append(pieces, x)
	}
	if pos < int64(len(p)) {
		clear(p[pos:])
	}
	if len(pieces) == 0 {
		return nil
	}
	if !sorted {
		slices.SortStableFunc(pieces, func(a, b piece) int { return cmp.Compare(a.src, b.src) })
	}
	end := int64(0)
	for _, x := range pieces {
		end = max(end, x.src+x.n)
	}
	sm.man.TotalLength = total
	at := pieces[0].src
	rd := v.s.newStreamReader(sm, byteRange{start: at, end: end - 1})
	defer rd.close()
	for at < end {
		d, err := rd.next()
		if err != nil {
			if err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
			return err
		}
		to := at + int64(len(d))
		for i := range pieces {
			x := &pieces[i]
			if x.src >= to {
				break
			}
			if lo, hi := max(x.src, at), min(x.src+x.n, to); lo < hi {
				copy(p[x.dst+lo-x.src:], d[lo-at:hi-at])
			}
		}
		for at = to; len(pieces) > 0 && pieces[0].src+pieces[0].n <= at; pieces = pieces[1:] {
		}
	}
	return nil
}

// Admission is only a work estimate, not an identity or integrity proof.
// The read path itself still compares exact immutable digest and length.
func volumeRepeat428(rows []volRow) bool {
	var slots [128]int
	n, hits := 0, 0
	for i := range rows {
		r := &rows[i]
		if r.kind != volData || !r.whole() {
			continue
		}
		n++
		slot := int(r.sum[0]) & 127
		if j := slots[slot] - 1; j >= 0 && rows[j].sum == r.sum && rows[j].clen == r.clen {
			hits++
		}
		slots[slot] = i + 1
	}
	return n >= 16 && hits*4 >= n*3
}
func (v *volView) readBlocks428(p []byte, b0 uint64, rows []volRow) error {
	if volumeRepeat428(rows) {
		return v.readBlocks423(p, b0, rows)
	}
	return v.readBlocks(p, b0, rows)
}
