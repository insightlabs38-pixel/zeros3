package protect

import (
	"fmt"
	"math"
	"sort"
)

// Fault domains of the model.
const (
	DomLocal  = 0 // the store's own disk/filesystem
	DomBucket = 1 // the remote bucket holding offloaded pack bodies
	DomSecond = 2 // a second independent domain for redundancy (modelled)
)

// SchemeSpec names one protection arm at a byte budget (redundancy bytes as
// a fraction of pack bytes).
type SchemeSpec struct {
	Arm    string
	Budget float64
}

func ageOrder(m *Model) []int {
	o := make([]int, len(m.Units))
	for i := range o {
		o[i] = i
	}
	sort.SliceStable(o, func(a, b int) bool { return m.Inv.Packs[o[a]].MTime < m.Inv.Packs[o[b]].MTime })
	return o
}

// codeFor picks the code family member with overhead m/k closest to (and not
// above) the budget, preferring the stated parity count.
func codeFor(family string, budget float64) *Code {
	switch family {
	case "xor":
		k := int(math.Ceil(1/budget - 1e-9))
		k = max(1, min(k, 32))
		if k == 1 {
			return Replication(2)
		}
		return XOR(k)
	case "rs2":
		k := int(math.Ceil(2/budget - 1e-9))
		k = max(2, min(k, 32))
		return RS(k, 2)
	case "rs3":
		k := int(math.Ceil(3/budget - 1e-9))
		k = max(3, min(k, 40))
		return RS(k, 3)
	case "lrc":
		// LRC(k, 2, 2): overhead 4/k
		k := (int(math.Ceil(4/budget-1e-9)) + 1) / 2 * 2
		k = max(4, min(k, 40))
		return LRC(k, 2, 2)
	}
	panic("unknown family " + family)
}

// streamCap is the stream group capacity: one group per k pack-target
// columns, so a column is never shorter than the largest pack.
func streamCap(m *Model, k int) int64 {
	var big int64
	for _, u := range m.Units {
		big = max(big, u.Size)
	}
	return int64(k) * max(big, 64<<20)
}

// Build returns the layout of an arm on a model. All redundancy goes to
// DomSecond. Arms:
//
//	none           no redundancy (today without a peer)
//	rep-age        whole-pack copies, oldest packs first, to budget
//	rep-fanout     whole-pack copies, greedy by root bytes exposed per byte
//	rep-live       copies of live records only, greedy by exposure per live byte
//	intra-xor8     the engine's pack-parity sidecar: XOR(8) of 1 MiB blocks inside each pack (budget ignored)
//	pad-xor        inter-pack XOR, k packs per stripe in age order, padded to the largest
//	size-xor       as pad-xor with packs grouped by size
//	stream-xor     column-interleaved stream striping, XOR
//	stream-rs2/3   stream striping, Reed-Solomon with 2 or 3 parities
//	stream-lrc     stream striping, LRC(k,2,2)
//	live-rs2       stream striping of live records only, RS(k,2)
//	hybrid         half the budget rep-fanout, the rest stream-rs2 over the remaining packs
//	domain-xor     one column per data domain (local / bucket), XOR parity in DomSecond
func Build(m *Model, s SchemeSpec) *Layout {
	all := ageOrder(m)
	pd := FixedDomain(DomSecond)
	budget := int64(s.Budget * float64(m.TotalBytes()))
	name := fmt.Sprintf("%s@%.3g", s.Arm, s.Budget)
	switch s.Arm {
	case "none":
		return &Layout{Name: name, Units: m.Units}
	case "rep-age":
		sel := GreedySelect(m, func(u int) float64 { return -float64(m.Inv.Packs[u].MTime) }, budget, func(u int) int64 { return m.Units[u].Size })
		return Replicate(name, m.Units, sel, 2, pd)
	case "rep-fanout":
		sel := GreedySelect(m, func(u int) float64 { return m.BlastScore(u, 0.25) }, budget, func(u int) int64 { return m.Units[u].Size })
		return Replicate(name, m.Units, sel, 2, pd)
	case "rep-live":
		sel := GreedySelect(m, func(u int) float64 {
			return m.BlastScore(u, 0.25) * float64(m.Units[u].Size) / float64(max(m.LiveBytes(u), 1))
		}, budget, func(u int) int64 { return m.LiveBytes(u) })
		// one copy per pack, so each pack's copy is an independent shard
		var ls []*Layout
		for _, u := range sel {
			ls = append(ls, StreamExtents(name, m.Units, m.LiveExtents([]int{u}), Replication(2), 0, pd))
		}
		if len(ls) == 0 {
			return &Layout{Name: name, Units: m.Units}
		}
		return Merge(name, ls...)
	case "intra-xor8":
		return Intra(name, m.Units, all, XOR(8), 1<<20, pd)
	case "pad-xor":
		return Padded(name, m.Units, all, codeFor("xor", s.Budget), pd)
	case "size-xor":
		return Padded(name, m.Units, BySize(m.Units, all), codeFor("xor", s.Budget), pd)
	case "stream-xor", "stream-rs2", "stream-rs3", "stream-lrc":
		c := codeFor(map[string]string{"stream-xor": "xor", "stream-rs2": "rs2", "stream-rs3": "rs3", "stream-lrc": "lrc"}[s.Arm], s.Budget)
		return Stream(name, m.Units, all, c, streamCap(m, c.K), pd)
	case "live-rs2":
		c := codeFor("rs2", s.Budget)
		ex := m.LiveExtents(all)
		return StreamExtents(name, m.Units, ex, c, streamCap(m, c.K), pd)
	case "hybrid":
		half := budget / 2
		sel := GreedySelect(m, func(u int) float64 { return m.BlastScore(u, 0.25) }, half, func(u int) int64 { return m.Units[u].Size })
		var used int64
		in := map[int]bool{}
		for _, u := range sel {
			in[u] = true
			used += m.Units[u].Size
		}
		var rest []int
		var restBytes int64
		for _, u := range all {
			if !in[u] {
				rest = append(rest, u)
				restBytes += m.Units[u].Size
			}
		}
		left := float64(budget-used) / float64(max(restBytes, 1))
		rep := Replicate(name, m.Units, sel, 2, pd)
		if len(rest) == 0 || left <= 0 {
			return rep
		}
		c := codeFor("rs2", min(left, 1))
		return Merge(name, rep, Stream(name, m.Units, rest, c, streamCap(m, c.K), pd))
	case "sizeaware-rs2":
		// RS(k,2) stream over packs no larger than a column; larger packs are
		// replicated. Iterate until the split is stable within the budget.
		big := map[int]bool{}
		for it := 0; it < 20; it++ {
			var bigBytes, restBytes int64
			var rest []int
			for _, u := range all {
				if big[u] {
					bigBytes += m.Units[u].Size
				} else {
					restBytes += m.Units[u].Size
					rest = append(rest, u)
				}
			}
			left := float64(budget-bigBytes) / float64(max(restBytes, 1))
			if left <= 0 || len(rest) == 0 {
				return Replicate(name, m.Units, GreedySelect(m, func(u int) float64 { return m.BlastScore(u, 0.25) }, budget, func(u int) int64 { return m.Units[u].Size }), 2, pd)
			}
			c := codeFor("rs2", min(left, 1))
			col := (restBytes + int64(c.K) - 1) / int64(c.K)
			changed := false
			for _, u := range rest {
				if m.Units[u].Size > col {
					big[u] = true
					changed = true
				}
			}
			if !changed {
				var bigs []int
				for _, u := range all {
					if big[u] {
						bigs = append(bigs, u)
					}
				}
				return Merge(name, Replicate(name, m.Units, bigs, 2, pd), Stream(name, m.Units, rest, c, streamCap(m, c.K), pd))
			}
		}
		return Replicate(name, m.Units, all, 2, pd)
	case "domain-xor":
		// one stream per data domain; stripe column i holds domain i's stream
		var doms []int
		byDom := map[int][]int{}
		for _, u := range all {
			d := m.Units[u].Domain
			if byDom[d] == nil {
				doms = append(doms, d)
			}
			byDom[d] = append(byDom[d], u)
		}
		sort.Ints(doms)
		if len(doms) < 2 {
			return Replicate(name, m.Units, all, 2, pd)
		}
		c := XOR(len(doms))
		st := Stripe{Code: c, Shards: make([]Shard, c.N())}
		for i, d := range doms {
			var off int64
			for _, u := range byDom[d] {
				st.Shards[i].Pieces = append(st.Shards[i].Pieces, Piece{Unit: u, ShardOff: off, Len: m.Units[u].Size})
				off += m.Units[u].Size
			}
			st.Shards[i].Domain = d
			st.Len = max(st.Len, off)
		}
		st.Shards[c.K].Domain = DomSecond
		return &Layout{Name: name, Units: m.Units, Stripes: []Stripe{st}}
	}
	panic("unknown arm " + s.Arm)
}

// Arms lists every arm Build knows.
var Arms = []string{"none", "rep-age", "rep-fanout", "rep-live", "intra-xor8", "pad-xor", "size-xor",
	"stream-xor", "stream-rs2", "stream-rs3", "stream-lrc", "live-rs2", "hybrid", "sizeaware-rs2", "domain-xor"}
