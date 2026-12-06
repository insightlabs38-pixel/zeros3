package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"slices"
	"sort"
	"testing"
)

const (
	capFrame72   = 16384
	maxPayload72 = 32 << 20
	minPrior72   = 768
	minNew72     = 384
)

type section72 struct {
	typ     uint16
	lo, hi  int
	offsets []int
	atoms   []uint64
}
type frame72 struct {
	s    section72
	a, b int
}
type cutKey72 struct {
	typ  uint16
	p, q uint64
}
type before72 struct {
	source     [32]byte
	cuts       []int
	raw        []byte
	frames     []frame72
	priorStock []frame72
}
type anchor72 struct {
	a, b  int
	typed bool
}
type stats72 struct{ matches, trials, rawChecked, atomReject, reuseN, reuseB, planningMemory int }
type policy72 struct {
	locked, capped, floor              bool
	name                               string
	typed, weighted, stockAtlas, dense bool
	fixed, target                      int
	floorTarget, floorKind             int
}

func policyList72() []policy72 {
	return []policy72{
		{name: "typed-4096", target: 4096}, {name: "typed-8192", target: 8192}, {name: "fixed-4096", fixed: 4096},
		{name: "payload-prior", dense: true}, {name: "typed-prior", typed: true}, {name: "weighted-prior", typed: true, weighted: true},
		{name: "weighted-stock-atlas", typed: true, weighted: true, stockAtlas: true},
		{name: "minfill", floor: true},
		{name: "minfill-1024", floor: true, floorTarget: 1024},
		{name: "minfill-1536", floor: true, floorTarget: 1536},
		{name: "minfill-2560", floor: true, floorTarget: 2560},
		{name: "minfill-3072", floor: true, floorTarget: 3072},
		{name: "minfill-items", floor: true, floorTarget: 2048, floorKind: 1},
		{name: "minfill-raw", floor: true, floorTarget: 2048, floorKind: 2},
		{name: "locked-prior", typed: true, weighted: true, locked: true, capped: true},
		{name: "locked-with-stock", typed: true, weighted: true, stockAtlas: true, locked: true, capped: true},
	}
}
func snapshot72(secs []repIXSec) []section72 {
	out := make([]section72, 0, len(secs))
	for _, q := range secs {
		if q.End <= q.Off {
			continue
		}
		p := section72{typ: q.Type, lo: q.Off, hi: q.End, offsets: slices.Clone(q.Items), atoms: slices.Clone(q.Hash)}
		if len(p.offsets) != len(p.atoms) || !sort.IntsAreSorted(p.offsets) {
			p.offsets = nil
			p.atoms = nil
		}
		out = append(out, p)
	}
	return out
}
func frames72(cuts []int, secs []section72) []frame72 {
	var q []frame72
	a, s := 0, 0
	for _, b := range cuts {
		for s < len(secs) && secs[s].hi <= a {
			s++
		}
		if s < len(secs) && a >= secs[s].lo && b <= secs[s].hi && b-a >= minPrior72 && b-a <= capFrame72 {
			q = append(q, frame72{secs[s], a, b})
		}
		a = b
	}
	return q
}
func key72(typ uint16, d []byte) cutKey72 {
	return cutKey72{typ, binary.LittleEndian.Uint64(d[:8]), binary.LittleEndian.Uint64(d[8:16])}
}
func marker72(x section72, o int) bool {
	if o == x.lo || o == x.hi || len(x.offsets) < 2 {
		return true
	}
	_, ok := slices.BinarySearch(x.offsets, o)
	return ok
}
func atoms72(x section72, l, h int) ([]uint64, bool) {
	if len(x.offsets) < 2 {
		return nil, false
	}
	a, ok := slices.BinarySearch(x.offsets, l)
	if !ok && l != x.lo {
		return nil, false
	}
	b, ok := slices.BinarySearch(x.offsets, h)
	if !ok && h != x.hi {
		return nil, false
	}
	if a >= b {
		return nil, false
	}
	return x.atoms[a:b], true
}
func edges72(b []byte, s section72, points []int, prior *before72, pol policy72, stats *stats72) []anchor72 {
	if prior == nil {
		return nil
	}
	source := prior.frames
	if pol.stockAtlas {
		source = prior.priorStock
	}
	index := map[cutKey72][]frame72{}
	for _, f := range source {
		if f.s.typ != s.typ || f.b > len(prior.raw) || f.a+16 > f.b {
			continue
		}
		key := key72(f.s.typ, prior.raw[f.a:f.b])
		if len(index[key]) < 8 {
			index[key] = append(index[key], f)
		}
	}
	if len(index) == 0 {
		return nil
	}
	stats.planningMemory = max(stats.planningMemory, len(index)*192)
	var found []anchor72
	try := func(a int) {
		if a < s.lo || a > s.hi-minPrior72 || (pol.capped && stats.rawChecked >= len(b)*8) {
			return
		}
		k := key72(s.typ, b[a:])
		for _, f := range index[k] {
			z := a + (f.b - f.a)
			if z > s.hi || !marker72(s, z) {
				continue
			}
			stats.trials++
			h, ok := atoms72(s, a, z)
			g, gok := atoms72(f.s, f.a, f.b)
			if pol.typed && (ok != gok || ok && !slices.Equal(h, g)) {
				stats.atomReject++
				continue
			}
			stats.rawChecked += z - a
			if !bytes.Equal(b[a:z], prior.raw[f.a:f.b]) {
				continue
			}
			found = append(found, anchor72{a, z, ok && gok && slices.Equal(h, g)})
			stats.matches++
		}
	}
	if len(s.offsets) >= 2 {
		try(s.lo)
		for _, a := range s.offsets {
			if a != s.lo {
				try(a)
			}
		}
	} else if pol.dense {
		// Raw sections can be large. Every candidate takes a bounded prefix
		// lookup; the cap makes the dense probe independent of store size.
		for a := s.lo; a <= min(s.hi, s.lo+4<<20)-minPrior72; a++ {
			try(a)
		}
	} else {
		try(s.lo)
		for _, a := range points {
			if a != s.lo && a < s.hi {
				try(a)
			}
		}
	}
	return found
}
func anchorOrder72(z []anchor72, byEnd bool) {
	sort.Slice(z, func(i, j int) bool {
		a, b := z[i], z[j]
		if byEnd && a.b != b.b {
			return a.b < b.b
		}
		if a.a != b.a {
			return a.a < b.a
		}
		if a.b != b.b {
			return a.b > b.b
		}
		return a.typed && !b.typed
	})
}
func choose72(a []anchor72, s section72, weighted bool) []anchor72 {
	if len(a) == 0 {
		return nil
	}
	if !weighted {
		anchorOrder72(a, false)
		var out []anchor72
		p := s.lo
		for _, q := range a {
			if q.a < p || q.a != p && q.a-p < minNew72 {
				continue
			}
			if s.hi-q.b < minNew72 && q.b != s.hi {
				continue
			}
			out = append(out, q)
			p = q.b
		}
		return out
	}
	anchorOrder72(a, true)
	n := len(a)
	best := make([]int, n+1)
	prev := make([]int, n+1)
	take := make([]bool, n+1)
	for i, k := range a {
		if k.a-s.lo < minNew72 && k.a != s.lo || s.hi-k.b < minNew72 && k.b != s.hi {
			best[i+1] = best[i]
			continue
		}
		// Keep a small gap only when anchors meet exactly; otherwise budget an
		// ordinary replacement chunk and its index record.
		j := sort.Search(i, func(j int) bool { return a[j].b > k.a-minNew72 })
		for jj := sort.Search(i, func(j int) bool { return a[j].b >= k.a }); jj < i && a[jj].b == k.a; jj++ {
			if take[jj+1] && best[jj+1] > best[j] {
				j = jj + 1
			}
		}
		value := k.b - k.a - 2*minNew72
		if !k.typed {
			value /= 2
		}
		if v := best[j] + value; v > best[i] {
			best[i+1] = v
			take[i+1] = true
			prev[i+1] = j
		} else {
			best[i+1] = best[i]
		}
	}
	var out []anchor72
	for i := n; i > 0; {
		if take[i] {
			out = append(out, a[i-1])
			i = prev[i]
		} else {
			i--
		}
	}
	slices.Reverse(out)
	return out
}
func splice72(s section72, stock []int, z []anchor72, stats *stats72) []int {
	if len(z) == 0 {
		return slices.Clone(stock)
	}
	var out []int
	a := s.lo
	push := func(p int) {
		if p > a {
			out = append(out, p)
			a = p
		}
	}
	hole := func(to int, beforeAnchor bool) {
		k := sort.SearchInts(stock, a+1)
		for ; k < len(stock) && stock[k] < to; k++ {
			q := stock[k]
			// Do not leave an extra tiny frame immediately before the anchor.
			if beforeAnchor && to-q < minNew72 && to-a <= capFrame72 {
				break
			}
			push(q)
		}
		push(to)
	}
	for _, w := range z {
		if w.a < a || w.b > s.hi {
			panic("invalid chosen anchors")
		}
		hole(w.a, true)
		push(w.b)
		stats.reuseN++
		stats.reuseB += w.b - w.a
	}
	hole(s.hi, false)
	return out
}
func planner72(t testing.TB, policy policy72, prior *before72, cur *before72, stats *stats72) func(io.ReaderAt, []repIXSec) ([]int, error) {
	return func(r io.ReaderAt, list []repIXSec) ([]int, error) {
		t.Helper()
		if len(list) == 0 {
			return nil, fmt.Errorf("missing native sections")
		}
		n := list[len(list)-1].End
		if n <= 0 || n > maxPayload72 {
			return nil, fmt.Errorf("payload exceeds research budget")
		}
		data := make([]byte, n)
		k, err := r.ReadAt(data, 0)
		if err != nil && err != io.EOF || k != n {
			return nil, fmt.Errorf("payload capture %d/%d: %v", k, n, err)
		}
		all := snapshot72(list)
		stock, err := repMCUnitCutAt(bytes.NewReader(data), list, 4096)
		if err != nil {
			return nil, err
		}
		cur.raw = data
		cur.priorStock = frames72(stock, all)
		var cuts []int
		switch {
		case policy.locked && prior != nil && cur.source != ([32]byte{}) && cur.source == prior.source:
			cuts = slices.Clone(prior.cuts)
			stats.reuseN, stats.reuseB = len(cuts), n
		case policy.floor:
			for _, sec := range all {
				i := sort.SearchInts(stock, sec.lo+1)
				j := sort.SearchInts(stock, sec.hi+1)
				if policy.floorKind == 1 && len(sec.offsets) < 2 || policy.floorKind == 2 && len(sec.offsets) >= 2 {
					cuts = append(cuts, stock[i:j]...)
					continue
				}
				target := policy.floorTarget
				if target == 0 {
					target = 2048
				}
				cuts = append(cuts, floor72(sec, stock[i:j], target)...)
			}
		case policy.fixed > 0:
			for i := policy.fixed; i < n; i += policy.fixed {
				cuts = append(cuts, i)
			}
			cuts = append(cuts, n)
		case policy.target > 0 && policy.target != 4096:
			cuts, err = repMCUnitCutAt(bytes.NewReader(data), list, policy.target)
		case policy.target > 0 || prior == nil:
			cuts = stock
		default:
			for _, s := range all {
				i := sort.SearchInts(stock, s.lo+1)
				j := sort.SearchInts(stock, s.hi+1)
				old := stock[i:j]
				a := edges72(data, s, old, prior, policy, stats)
				if policy.locked {
					cuts = append(cuts, locked72(s, old, a, stats)...)
				} else {
					cuts = append(cuts, splice72(s, old, choose72(a, s, policy.weighted), stats)...)
				}
			}
		}
		if err != nil {
			return nil, err
		}
		if len(cuts) == 0 || cuts[len(cuts)-1] != n {
			return nil, fmt.Errorf("unordered native cut extent")
		}
		before := 0
		for _, c := range cuts {
			if c <= before || c-before > 16<<20 {
				return nil, fmt.Errorf("cast cut bounds")
			}
			before = c
		}
		cur.cuts = slices.Clone(cuts)
		cur.frames = frames72(cuts, all)
		stats.planningMemory += len(data) + len(cur.frames)*48
		return cuts, nil
	}
}

// A context-free comparator: remove short adjacent native pieces within
// a section before attributing any gain to historical boundaries.
func floor72(s section72, stock []int, target int) []int {
	var out []int
	p := s.lo
	for _, cut := range stock {
		if cut-p < target && cut != s.hi {
			continue
		}
		out = append(out, cut)
		p = cut
	}
	return out
}
func locked72(s section72, stock []int, edges []anchor72, stats *stats72) []int {
	if len(edges) == 0 {
		return slices.Clone(stock)
	}
	known := make(map[[2]int]bool)
	for _, e := range edges {
		known[[2]int{e.a, e.b}] = true
	}
	var barriers []anchor72
	last := s.lo
	for _, c := range stock {
		if known[[2]int{last, c}] {
			barriers = append(barriers, anchor72{last, c, true})
		}
		last = c
	}
	var out []int
	p := s.lo
	fill := func(q int) {
		if q <= p {
			return
		}
		lst := stock[sort.SearchInts(stock, p+1):sort.SearchInts(stock, q+1)]
		var available []anchor72
		for _, o := range edges {
			if o.a >= p && o.b <= q {
				available = append(available, o)
			}
		}
		sec := section72{lo: p, hi: q}
		out = append(out, splice72(sec, lst, choose72(available, sec, true), stats)...)
	}
	for _, z := range barriers {
		fill(z.a)
		out = append(out, z.b)
		stats.reuseB += z.b - z.a
		stats.reuseN++
		p = z.b
	}
	fill(s.hi)
	return out
}
