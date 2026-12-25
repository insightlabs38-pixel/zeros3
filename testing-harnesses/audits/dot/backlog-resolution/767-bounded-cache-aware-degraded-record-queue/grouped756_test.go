package main

import (
	"fmt"
	"sort"
)

type range756 struct {
	off int64
	n   int
}
type piece756 struct {
	row, col, req, dst, n int
	in                    int64
}

// Batch-local request grouping only: no persistent cache or changed proof.
// Validate every range before producing any output, use native row() for all
// requested columns of a stripe row, then scatter into original request order.
func grouped756(r *protReader, qs []range756) ([][]byte, error) {
	out := make([][]byte, len(qs))
	var pieces []piece756
	for j, q := range qs {
		if q.off < 0 || q.n < 0 || q.off > r.g.size || int64(q.n) > r.g.size-q.off {
			return nil, fmt.Errorf("range geometry")
		}
		out[j] = make([]byte, q.n)
		for n := 0; n < q.n; {
			pos := q.off + int64(n)
			col, in := int(pos/r.g.colLen()), pos%r.g.colLen()
			row := int(in / r.g.slice)
			_, hi := r.g.span(col, row)
			take := min(q.n-n, int(hi-in))
			if take <= 0 {
				return nil, fmt.Errorf("empty native piece")
			}
			pieces = append(pieces, piece756{row, col, j, n, take, in % r.g.slice})
			n += take
		}
	}
	sort.Slice(pieces, func(i, j int) bool {
		if pieces[i].row != pieces[j].row {
			return pieces[i].row < pieces[j].row
		}
		return pieces[i].col < pieces[j].col
	})
	for a := 0; a < len(pieces); {
		b := a + 1
		for b < len(pieces) && pieces[b].row == pieces[a].row {
			b++
		}
		var need [protMaxData]int
		nn := 0
		for _, p := range pieces[a:b] {
			if nn == 0 || need[nn-1] != p.col {
				need[nn] = p.col
				nn++
			}
		}
		got, e := r.row(pieces[a].row, need[:nn])
		if e != nil {
			return nil, e
		}
		for _, p := range pieces[a:b] {
			src := got[p.col]
			if p.in < 0 || p.in+int64(p.n) > int64(len(src)) {
				return nil, fmt.Errorf("native row coverage")
			}
			copy(out[p.req][p.dst:p.dst+p.n], src[p.in:p.in+int64(p.n)])
		}
		a = b
	}
	return out, nil
}
