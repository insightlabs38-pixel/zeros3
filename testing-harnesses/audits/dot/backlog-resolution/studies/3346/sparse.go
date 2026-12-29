package main

import (
	"container/heap"
	"fmt"
	"math/big"
	"math/bits"
	"sort"
)

type sparseNat struct {
	hi, lo uint64
	wide   *big.Int
}

func (n sparseNat) bigValue() *big.Int {
	if n.wide != nil {
		return new(big.Int).Set(n.wide)
	}
	a := new(big.Int).SetUint64(n.hi)
	a.Lsh(a, 64)
	return a.Or(a, new(big.Int).SetUint64(n.lo))
}
func sparseProduct(a, b uint64) sparseNat { h, l := bits.Mul64(a, b); return sparseNat{hi: h, lo: l} }
func (n sparseNat) add(m sparseNat) sparseNat {
	if n.wide == nil && m.wide == nil {
		l, c := bits.Add64(n.lo, m.lo, 0)
		h, c := bits.Add64(n.hi, m.hi, c)
		if c == 0 {
			return sparseNat{hi: h, lo: l}
		}
	}
	return sparseNat{wide: new(big.Int).Add(n.bigValue(), m.bigValue())}
}
func (n sparseNat) cmp(m sparseNat) int {
	if n.wide != nil || m.wide != nil {
		return n.bigValue().Cmp(m.bigValue())
	}
	if n.hi < m.hi || n.hi == m.hi && n.lo < m.lo {
		return -1
	}
	if n.hi > m.hi || n.hi == m.hi && n.lo > m.lo {
		return 1
	}
	return 0
}
func (n sparseNat) sub(m sparseNat) (sparseNat, error) {
	if n.cmp(m) < 0 {
		return sparseNat{}, fmt.Errorf("negative squared distance")
	}
	if n.wide == nil && m.wide == nil {
		l, c := bits.Sub64(n.lo, m.lo, 0)
		h, _ := bits.Sub64(n.hi, m.hi, c)
		return sparseNat{hi: h, lo: l}, nil
	}
	return sparseNat{wide: new(big.Int).Sub(n.bigValue(), m.bigValue())}, nil
}

type sparseTerm struct{ col, value uint64 }
type sparseRow struct {
	id    uint64
	terms []sparseTerm
}
type sparsePosting struct{ row, value uint64 }
type sparseNorm struct {
	row  uint64
	norm sparseNat
}
type sparseCounts struct {
	rows, dims uint64
	norms      []sparseNorm
	posts      map[uint64][]sparsePosting
}

func sparseVectorNorm(v []sparseTerm, dims uint64) (sparseNat, error) {
	var n sparseNat
	for i, p := range v {
		if p.col >= dims || p.value == 0 || i > 0 && v[i-1].col >= p.col {
			return sparseNat{}, fmt.Errorf("noncanonical sparse vector")
		}
		n = n.add(sparseProduct(p.value, p.value))
	}
	return n, nil
}
func buildSparseCounts(rows, dims uint64, in []sparseRow, maxNonzero uint64) (*sparseCounts, error) {
	if dims == 0 {
		return nil, fmt.Errorf("sparse shape")
	}
	s := &sparseCounts{rows: rows, dims: dims, posts: map[uint64][]sparsePosting{}}
	var nnz uint64
	for i, r := range in {
		if r.id >= rows || i > 0 && in[i-1].id >= r.id {
			return nil, fmt.Errorf("sparse row identity")
		}
		if uint64(len(r.terms)) > maxNonzero-nnz {
			return nil, fmt.Errorf("sparse nonzero budget")
		}
		nnz += uint64(len(r.terms))
		n, e := sparseVectorNorm(r.terms, dims)
		if e != nil {
			return nil, e
		}
		if len(r.terms) == 0 {
			continue
		}
		s.norms = append(s.norms, sparseNorm{r.id, n})
		for _, p := range r.terms {
			s.posts[p.col] = append(s.posts[p.col], sparsePosting{r.id, p.value})
		}
	}
	return s, nil
}

type sparseRank struct {
	row uint64
	d   sparseNat
}

func sparseRankCmp(a, b sparseRank) int {
	if c := a.d.cmp(b.d); c != 0 {
		return c
	}
	if a.row < b.row {
		return -1
	}
	if a.row > b.row {
		return 1
	}
	return 0
}

type sparseHeap []sparseRank

func (h sparseHeap) Len() int           { return len(h) }
func (h sparseHeap) Less(i, j int) bool { return sparseRankCmp(h[i], h[j]) > 0 }
func (h sparseHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *sparseHeap) Push(x any)        { *h = append(*h, x.(sparseRank)) }
func (h *sparseHeap) Pop() any {
	b := *h
	n := len(b) - 1
	x := b[n]
	b[n] = sparseRank{}
	*h = b[:n]
	return x
}
func sparseAdmit(h *sparseHeap, k int, x sparseRank) {
	if len(*h) < k {
		heap.Push(h, x)
	} else if sparseRankCmp(x, (*h)[0]) < 0 {
		(*h)[0] = x
		heap.Fix(h, 0)
	}
}

type sparseQueryReceipt struct {
	hits               []sparseRank
	postings, zeroRows uint64
}

func (s *sparseCounts) search(q []sparseTerm, k, maxK int, maxTouched uint64) (sparseQueryReceipt, error) {
	var out sparseQueryReceipt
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
	h := sparseHeap{}
	for _, r := range s.norms {
		dot := dots[r.row]
		d, e := r.norm.add(qn).sub(dot.add(dot))
		if e != nil {
			return sparseQueryReceipt{}, e
		}
		sparseAdmit(&h, k, sparseRank{r.row, d})
	}
	// Every omitted row is the exact zero vector. Only the first k zero rows
	// may win an exact stable tie; no iteration over a huge empty shape.
	at := uint64(0)
	left := k
	for _, r := range s.norms {
		for at < r.row && left > 0 {
			sparseAdmit(&h, k, sparseRank{at, qn})
			at++
			left--
			out.zeroRows++
		}
		if left == 0 {
			break
		}
		at = r.row + 1
	}
	for at < s.rows && left > 0 {
		sparseAdmit(&h, k, sparseRank{at, qn})
		at++
		left--
		out.zeroRows++
	}
	sort.Slice(h, func(i, j int) bool { return sparseRankCmp(h[i], h[j]) < 0 })
	out.hits = h
	return out, nil
}
