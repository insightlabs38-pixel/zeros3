package main

import (
	"fmt"
	"sort"
)

// A source-bound derived index over verified row norms. It has no persistent
// representation or authority independent of the canonical sparse source.
type sparseNormRank struct {
	s     *sparseCounts
	byRow map[uint64]sparseNat
	rank  []sparseNorm
}

func makeSparseNormRank(s *sparseCounts) *sparseNormRank {
	r := &sparseNormRank{s: s, byRow: make(map[uint64]sparseNat, len(s.norms)), rank: append([]sparseNorm(nil), s.norms...)}
	for _, x := range s.norms {
		r.byRow[x.row] = x.norm
	}
	sort.Slice(r.rank, func(i, j int) bool {
		a, b := r.rank[i], r.rank[j]
		if c := a.norm.cmp(b.norm); c != 0 {
			return c < 0
		}
		return a.row < b.row
	})
	return r
}

type sparseRankReceipt struct {
	hits                                      []sparseRank
	postings, touched, normExamined, zeroRows uint64
	full                                      bool
}

func (r *sparseNormRank) search(q []sparseTerm, k, maxK int, maxTouched uint64) (sparseRankReceipt, error) {
	var out sparseRankReceipt
	s := r.s
	if k <= 0 || k > maxK {
		return out, fmt.Errorf("sparse top-k budget")
	}
	qn, e := sparseVectorNorm(q, s.dims)
	if e != nil {
		return out, e
	}
	dots := map[uint64]sparseNat{}
	for _, p := range q {
		for _, x := range s.posts[p.col] {
			v, ok := dots[x.row]
			if !ok && uint64(len(dots)) >= maxTouched {
				return out, fmt.Errorf("sparse touched row budget")
			}
			dots[x.row] = v.add(sparseProduct(p.value, x.value))
			if out.postings == ^uint64(0) {
				return out, fmt.Errorf("sparse counter overflow")
			}
			out.postings++
		}
	}
	out.touched = uint64(len(dots))
	h := sparseHeap{}
	// The choice avoids traversing a supplementary rank when most rows
	// are already touched. It changes neither ranking nor selected identities.
	if len(dots) > len(s.norms)/2 {
		out.full = true
		for _, n := range s.norms {
			dot := dots[n.row]
			d, e := n.norm.add(qn).sub(dot.add(dot))
			if e != nil {
				return sparseRankReceipt{}, e
			}
			sparseAdmit(&h, k, sparseRank{n.row, d})
			out.normExamined++
		}
	} else {
		for row, dot := range dots {
			n, ok := r.byRow[row]
			if !ok {
				return out, fmt.Errorf("missing verified norm")
			}
			d, e := n.add(qn).sub(dot.add(dot))
			if e != nil {
				return out, e
			}
			sparseAdmit(&h, k, sparseRank{row, d})
			out.normExamined++
		}
	}
	at := uint64(0)
	left := k
	for _, n := range s.norms {
		for at < n.row && left > 0 {
			sparseAdmit(&h, k, sparseRank{at, qn})
			at++
			left--
			out.zeroRows++
		}
		if left == 0 {
			break
		}
		at = n.row + 1
	}
	for at < s.rows && left > 0 {
		sparseAdmit(&h, k, sparseRank{at, qn})
		at++
		left--
		out.zeroRows++
	}
	if !out.full {
		remaining := k
		for _, n := range r.rank {
			out.normExamined++
			if _, ok := dots[n.row]; ok {
				continue
			}
			d := n.norm.add(qn)
			// Sorted by exact norm, then row. Strict bound retains ties.
			if len(h) == k && d.cmp(h[0].d) > 0 {
				break
			}
			sparseAdmit(&h, k, sparseRank{n.row, d})
			remaining--
			if remaining == 0 {
				break
			}
		}
	}
	sort.Slice(h, func(i, j int) bool { return sparseRankCmp(h[i], h[j]) < 0 })
	out.hits = h
	return out, nil
}
