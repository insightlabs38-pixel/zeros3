package main

import (
	"errors"
	"math"
)

// Minimize unary switch costs plus component presence costs. Literal old=true
// is active on an old state. A fixed component is active independently of the
// variable choices. One variable may occur at most once per nonfixed component.
type lr39Lit struct {
	v   int
	old bool
}
type lr39Term struct {
	bytes int64
	fixed bool
	ls    []lr39Lit
}
type lr39Problem struct {
	switchCost []int64
	terms      []lr39Term
}
type lr39Answer struct {
	switches                    []bool
	delta                       int64
	arcs, mixed, flipped, scans int64
}

var (
	lr39Range  = errors.New("invalid or unrepresentable closure model")
	lr39Parity = errors.New("no single global sign assignment for component terms")
	lr39Work   = errors.New("closure work cap exhausted")
)

func (p lr39Problem) cost(x []bool) (c int64) {
	for i, b := range x {
		if b {
			c += p.switchCost[i]
		}
	}
	for _, t := range p.terms {
		a := t.fixed
		for _, l := range t.ls {
			a = a || x[l.v] != l.old
		}
		if a {
			c += t.bytes
		}
	}
	return
}

type lr39Link struct {
	v, next  int
	residual int64
}
type lr39Flow struct {
	head, work, level, q []int
	links                []lr39Link
	scans, limit         int64
	abort                bool
}

func (f *lr39Flow) charge() bool {
	if f.scans == f.limit {
		f.abort = true
		return false
	}
	f.scans++
	return true
}
func (f *lr39Flow) add(u, v int, c int64) {
	f.links = append(f.links, lr39Link{v, f.head[u], c}, lr39Link{u, f.head[v], 0})
	f.head[u], f.head[v] = len(f.links)-2, len(f.links)-1
}
func (f *lr39Flow) levelGraph(s, t int) bool {
	for i := range f.level {
		f.level[i] = -1
	}
	f.level[s] = 0
	f.q = append(f.q[:0], s)
	for i := 0; i < len(f.q); i++ {
		u := f.q[i]
		for j := f.head[u]; j >= 0; j = f.links[j].next {
			if !f.charge() {
				return false
			}
			a := f.links[j]
			if a.residual == 0 || f.level[a.v] >= 0 {
				continue
			}
			f.level[a.v] = f.level[u] + 1
			f.q = append(f.q, a.v)
		}
		// Last no-path BFS always traverses the entire residual source side.
		if f.level[t] >= 0 {
			return true
		}
	}
	return f.level[t] >= 0
}
func (f *lr39Flow) augment(u, t int, w int64) int64 {
	if u == t {
		return w
	}
	for ; f.work[u] >= 0; f.work[u] = f.links[f.work[u]].next {
		if !f.charge() {
			return 0
		}
		j := f.work[u]
		a := f.links[j]
		if a.residual == 0 || f.level[a.v] != f.level[u]+1 {
			continue
		}
		x := f.augment(a.v, t, min(w, a.residual))
		if f.abort {
			return 0
		}
		if x != 0 {
			f.links[j].residual -= x
			f.links[j^1].residual += x
			return x
		}
	}
	return 0
}

// The bound counts candidate/component incidence visits plus residual arc
// scans, not initialization or representation construction. Graph size is
// separately bounded. A cap failure never exports a partial selection.
func (p lr39Problem) solve(signed bool, cap int64) (out lr39Answer, err error) {
	n, m := len(p.switchCost), len(p.terms)
	if n > 16384 || m > 131072 || cap < 0 {
		return out, lr39Range
	}
	f := lr39Flow{limit: cap}
	defer func() { out.scans = f.scans }()
	var bound int64
	reserve := func(c int64) bool {
		if c == math.MinInt64 {
			return false
		}
		if c < 0 {
			c = -c
		}
		if c >= math.MaxInt64-bound {
			return false
		}
		bound += c
		return true
	}
	for _, c := range p.switchCost {
		if !reserve(c) {
			return out, lr39Range
		}
	}
	prefix := make([]int, n+1)
	for _, t := range p.terms {
		if t.bytes < 0 || !reserve(t.bytes) {
			return out, lr39Range
		}
		prev := -1
		for _, l := range t.ls {
			if !f.charge() {
				return out, lr39Work
			}
			if l.v <= prev || l.v >= n {
				return out, lr39Range
			}
			prev = l.v
			if !t.fixed && t.bytes != 0 {
				prefix[l.v+1]++
			}
		}
	}
	for i := range n {
		prefix[i+1] += prefix[i]
	}
	if prefix[n] > 524288 {
		return out, lr39Range
	}
	type incidence struct {
		term int
		old  bool
	}
	rev := make([]incidence, prefix[n])
	cursors := append([]int(nil), prefix[:n]...)
	for i, t := range p.terms {
		if t.fixed || t.bytes == 0 {
			continue
		}
		if len(t.ls) > 1 {
			for _, l := range t.ls[1:] {
				if !f.charge() {
					return out, lr39Work
				}
				if l.old != t.ls[0].old {
					out.mixed++
					if !signed {
						return out, lr39Parity
					}
					break
				}
			}
		}
		for _, l := range t.ls {
			if !f.charge() {
				return out, lr39Work
			}
			rev[cursors[l.v]] = incidence{i, l.old}
			cursors[l.v]++
		}
	}
	// 0 unassigned; 1 unchanged/+; 2 complemented/-. A variable's
	// flip XOR the component's common oldness must equal literal oldness.
	sign := make([]uint8, n+m)
	q := make([]int, 0, n+m)
	assign := func(v int, b uint8) bool {
		if sign[v] == 0 {
			sign[v] = b
			q = append(q, v)
		}
		return sign[v] == b
	}
	for root := range n {
		if sign[root] != 0 {
			continue
		}
		q = q[:0]
		assign(root, 1)
		for i := 0; i < len(q); i++ {
			u := q[i]
			b := sign[u]
			if u < n {
				for _, a := range rev[prefix[u]:prefix[u+1]] {
					if !f.charge() {
						return out, lr39Work
					}
					want := b
					if a.old {
						want = 3 - b
					}
					if !assign(n+a.term, want) {
						return out, lr39Parity
					}
				}
			} else {
				for _, l := range p.terms[u-n].ls {
					if !f.charge() {
						return out, lr39Work
					}
					want := b
					if l.old {
						want = 3 - b
					}
					if !assign(l.v, want) {
						return out, lr39Parity
					}
				}
			}
		}
	}
	s, t := n+m, n+m+1
	f.head, f.work, f.level = make([]int, t+1), make([]int, t+1), make([]int, t+1)
	for i := range f.head {
		f.head[i] = -1
	}
	for i, c := range p.switchCost {
		if sign[i] == 2 {
			c = -c
			out.flipped++
		}
		if c < 0 {
			f.add(s, i, -c)
		} else if c > 0 {
			f.add(i, t, c)
		}
	}
	for j, q := range p.terms {
		id := j + n
		switch sign[id] {
		case 1:
			f.add(id, t, q.bytes)
			for _, l := range q.ls {
				if !f.charge() {
					return out, lr39Work
				}
				f.add(l.v, id, bound+1)
			}
		case 2:
			f.add(s, id, q.bytes)
			for _, l := range q.ls {
				if !f.charge() {
					return out, lr39Work
				}
				f.add(id, l.v, bound+1)
			}
		}
	}
	out.arcs = int64(len(f.links) / 2)
	for f.levelGraph(s, t) {
		copy(f.work, f.head)
		for f.augment(s, t, bound+1) > 0 {
		}
		if f.abort {
			return out, lr39Work
		}
	}
	if f.abort {
		return out, lr39Work
	}
	out.switches = make([]bool, n)
	for i := range n {
		out.switches[i] = (f.level[i] >= 0) != (sign[i] == 2)
	}
	zero := make([]bool, n)
	out.delta = p.cost(out.switches) - p.cost(zero)
	return out, nil
}
