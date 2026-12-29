package main

import (
	"fmt"
	"math/big"
	"math/bits"
	"sort"
)

type tfTerm struct {
	col   uint32
	value sourceDyad3327
}
type tfPosting struct {
	row   int
	value sourceDyad3327
}
type tfDot struct{ positive, negative exactDyad3327 }

func (d *tfDot) add(x, y sourceDyad3327) {
	if x.sig == 0 || y.sig == 0 {
		return
	}
	h, l := bits.Mul64(x.sig, y.sig)
	a := &d.positive
	if x.neg != y.neg {
		a = &d.negative
	}
	a.add128(h, l, x.exp+y.exp)
}
func cloneDyad3358(a exactDyad3327) exactDyad3327 {
	if a.large != nil {
		a.large = new(big.Int).Set(a.large)
	}
	return a
}
func addDyad3358(a, b exactDyad3327) exactDyad3327 {
	a = cloneDyad3358(a)
	if b.large == nil {
		a.add128(b.hi, b.lo, b.exp)
	} else {
		a.addBig(b.large, b.exp)
	}
	return a
}
func subDyad3358(a, b exactDyad3327) (exactDyad3327, error) {
	var z exactDyad3327
	if a.cmp(&b) < 0 {
		return z, fmt.Errorf("negative exact sparse distance")
	}
	if b.bitlen() == 0 {
		return cloneDyad3358(a), nil
	}
	e := min(a.exp, b.exp)
	if a.large == nil && b.large == nil {
		ah, al, ao := shift1283327(a.hi, a.lo, a.exp-e)
		bh, bl, bo := shift1283327(b.hi, b.lo, b.exp-e)
		if !ao && !bo {
			lo, c := bits.Sub64(al, bl, 0)
			hi, c := bits.Sub64(ah, bh, c)
			if c != 0 {
				return z, fmt.Errorf("dyadic subtraction borrow")
			}
			z.add128(hi, lo, e)
			return z, nil
		}
	}
	x, y := a.mantissa(), b.mantissa()
	x.Lsh(x, uint(a.exp-e))
	y.Lsh(y, uint(b.exp-e))
	x.Sub(x, y)
	z.addBig(x, e)
	return z, nil
}
func norm3358(row []tfTerm) exactDyad3327 {
	var n exactDyad3327
	for _, x := range row {
		if x.value.sig == 0 {
			continue
		}
		h, l := bits.Mul64(x.value.sig, x.value.sig)
		n.add128(h, l, 2*x.value.exp)
	}
	return n
}
func distance3358(a, b exactDyad3327, d tfDot) (exactDyad3327, error) {
	x := addDyad3358(a, b)
	neg := cloneDyad3358(d.negative)
	pos := cloneDyad3358(d.positive)
	if neg.init {
		neg.exp++
	}
	if pos.init {
		pos.exp++
	}
	x = addDyad3358(x, neg)
	return subDyad3358(x, pos)
}

type tfHit struct {
	row int
	d   exactDyad3327
}

func search3358(norms []exactDyad3327, posts map[uint32][]tfPosting, q []tfTerm) ([]tfHit, int, error) {
	dot := map[int]tfDot{}
	for _, p := range q {
		for _, x := range posts[p.col] {
			v := dot[x.row]
			v.add(p.value, x.value)
			dot[x.row] = v
		}
	}
	qn := norm3358(q)
	hits := make([]tfHit, len(norms))
	promote := 0
	for i, n := range norms {
		d, e := distance3358(n, qn, dot[i])
		if e != nil {
			return nil, 0, e
		}
		if d.large != nil {
			promote++
		}
		hits[i] = tfHit{i, d}
	}
	sort.Slice(hits, func(i, j int) bool {
		a, b := &hits[i], &hits[j]
		if c := a.d.cmp(&b.d); c != 0 {
			return c < 0
		}
		return a.row < b.row
	})
	return hits, promote, nil
}
