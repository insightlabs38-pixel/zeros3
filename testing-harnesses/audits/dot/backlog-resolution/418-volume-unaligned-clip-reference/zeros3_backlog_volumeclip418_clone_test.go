package main

import (
	"cmp"
	"io"
	"slices"
)

func (v *volView) readClipped418(p []byte, off int64, rows []volRow) error {
	type piece struct {
		src, n, dst int64 // src: in the stream of chunks
	}
	pos := int64(0) // p[:pos] is final
	sm := &servedManifest{}
	var pieces []piece
	total, sorted := int64(0), true
	for i := range rows {
		r := &rows[i]
		if r.kind != volData {
			continue
		}
		rowStart, rowLen := int64(r.start)<<v.geo.blockLog, r.bytes()
		lo, hi := max(off, rowStart), min(off+int64(len(p)), rowStart+rowLen)
		if lo >= hi {
			continue
		}
		o, n := lo-off, hi-lo
		whole := r.whole() && lo == rowStart && n == rowLen
		clear(p[pos:o])
		pos = o + n
		k := len(sm.ends)
		if !whole { // its other parts are near, if any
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
		x := piece{sm.start(k) + int64(r.off) + lo - rowStart, n, o}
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
func (v *volView) readAt418(p []byte, off int64, patch func(rows []volRow, b0, b1 uint64) []volRow) error {
	bs := v.geo.block()
	for len(p) > 0 {
		n := min(int64(len(p)), volReadWindow-off%volReadWindow)
		b0, b1 := uint64(off>>v.geo.blockLog), v.geo.blocks(off+n)
		var rows []volRow
		if b1 == b0+1 && patch == nil {
			r, err := v.lookup(b0)
			if err != nil {
				return err
			}
			rows = []volRow{r}
		} else {
			var err error
			if rows, err = v.rows(b0, b1); err != nil {
				return err
			}
			if patch != nil {
				rows = patch(rows, b0, b1)
			}
		}
		if off&(bs-1) == 0 && n&(bs-1) == 0 {
			if err := v.readBlocks(p[:n], b0, rows); err != nil {
				return err
			}
		} else if err := v.readClipped418(p[:n], off, rows); err != nil {
			return err
		}
		p, off = p[n:], off+n
	}
	return nil
}
