package main

import (
	"cmp"
	"slices"
	"time"
)

func boundedRepackPacksMA17(sel []packUsage, n int) []packUsage {
	if n > 64 || len(sel) < 256 || n > len(sel)/8 {
		slices.SortStableFunc(sel, func(a, b packUsage) int { return cmp.Compare(b.Reclaimable, a.Reclaimable) })
		return sel[:n]
	}
	var scratch [64]int
	h := scratch[:n]
	cmpIndex := func(a, b int) int {
		return cmp.Or(cmp.Compare(sel[b].Reclaimable, sel[a].Reclaimable), cmp.Compare(a, b))
	}
	for i := range h {
		h[i] = i
	}
	sift := func(i int) {
		for j := i*2 + 1; j < len(h); j = i*2 + 1 {
			if j+1 < len(h) && cmpIndex(h[j], h[j+1]) < 0 {
				j++
			}
			if cmpIndex(h[i], h[j]) >= 0 {
				return
			}
			h[i], h[j] = h[j], h[i]
			i = j
		}
	}
	for i := len(h)/2 - 1; i >= 0; i-- {
		sift(i)
	}
	for i := n; i < len(sel); i++ {
		if cmpIndex(i, h[0]) < 0 {
			h[0] = i
			sift(0)
		}
	}
	slices.SortFunc(h, cmpIndex)
	out := make([]packUsage, n)
	for j, i := range h {
		out[j] = sel[i]
	}
	return out
}

func (p *reconPlan) selectBitsMA17(us, sel []packUsage) []packUsage {
	possible := min(len(p.packs), len(us))
	if possible == 0 {
		return sel
	}
	if possible <= 16 || len(sel)+possible <= 4096/possible {
		for _, u := range us {
			if p.packs[u.idx] && !slices.ContainsFunc(sel, func(v packUsage) bool { return v.idx == u.idx }) {
				sel = append(sel, u)
			}
		}
		return sel
	}
	lo, hi := us[0].idx, us[0].idx
	for _, u := range us {
		lo, hi = min(lo, u.idx), max(hi, u.idx)
	}
	for _, u := range sel {
		lo, hi = min(lo, u.idx), max(hi, u.idx)
	}
	slots := int64(hi) - int64(lo) + 1
	if slots <= 1<<24 && slots <= 8*int64(len(us)+len(sel)) {
		seen := make([]uint64, (slots+63)/64)
		mark := func(idx int32) bool {
			bit := int64(idx) - int64(lo)
			old, mask := seen[bit>>6], uint64(1)<<(bit&63)
			seen[bit>>6] = old | mask
			return old&mask == 0
		}
		for _, v := range sel {
			mark(v.idx)
		}
		for _, u := range us {
			if p.packs[u.idx] && mark(u.idx) {
				sel = append(sel, u)
			}
		}
		return sel
	}
	seen := make(map[int32]struct{}, len(sel))
	for _, v := range sel {
		seen[v.idx] = struct{}{}
	}
	for _, u := range us {
		if !p.packs[u.idx] {
			continue
		}
		if _, ok := seen[u.idx]; ok {
			continue
		}
		seen[u.idx] = struct{}{}
		sel = append(sel, u)
	}
	return sel
}

func (f *reconFamily) layoutDenseMA17(mode int, cluster int64) [][32]byte {
	type key struct {
		cluster, anchor  int64
		depth            int
		hdr, initialized bool
	}
	// order is the unique first-seen list of f.pieces.
	index := make(map[[32]byte]int, len(f.order))
	keys := make([]key, len(f.order))
	order := make([]int, len(f.order))
	for i, sha := range f.order {
		index[sha] = i
		order[i] = i
	}
	for _, r := range f.recs {
		last := int64(0)
		for _, p := range r.Pieces {
			i := index[p.SHA]
			if keys[i].initialized {
				continue
			}
			rp := f.pieces[p.SHA]
			a := rp.anchorOf()
			if a < 0 {
				a = last
			}
			last = a
			c := a / cluster
			if mode == reconPinsApart && rp.coord < 0 {
				c += 1 << 40
			}
			keys[i] = key{cluster: c, anchor: a, depth: rp.depth, hdr: f.isHeader(p.SHA), initialized: true}
		}
	}
	slices.SortFunc(order, func(i, j int) int {
		x, y := keys[i], keys[j]
		if x.hdr != y.hdr {
			if x.hdr {
				return -1
			}
			return 1
		}
		if x.hdr {
			return cmp.Or(cmp.Compare(x.depth, y.depth), cmp.Compare(i, j))
		}
		return cmp.Or(cmp.Compare(x.cluster, y.cluster), cmp.Compare(x.depth, y.depth), cmp.Compare(x.anchor, y.anchor), cmp.Compare(i, j))
	})
	out := make([][32]byte, len(order))
	for i, k := range order {
		out[i] = f.order[k]
	}
	return out
}

func (p *reconPlan) selectPacksMA17(us, sel []packUsage) []packUsage {
	if len(p.packs) == 0 {
		return sel
	}
	var seen map[int32]struct{}
	if len(sel) > 16 && min(len(us), len(p.packs)) > 4096/len(sel) {
		seen = make(map[int32]struct{}, len(sel))
		for _, v := range sel {
			seen[v.idx] = struct{}{}
		}
	}
	for _, u := range us {
		if !p.packs[u.idx] {
			continue
		}
		if seen != nil {
			if _, ok := seen[u.idx]; ok {
				continue
			}
			seen[u.idx] = struct{}{}
		} else if slices.ContainsFunc(sel, func(v packUsage) bool { return v.idx == u.idx }) {
			continue
		}
		sel = append(sel, u)
	}
	return sel
}

func (f *reconFamily) layoutMA17(mode int, cluster int64) [][32]byte {
	type key struct {
		hdr     bool
		cluster int64
		depth   int
		anchor  int64
		seq     int
	}
	keys := map[[32]byte]key{}
	for _, r := range f.recs {
		last := int64(0)
		for _, p := range r.Pieces {
			rp := f.pieces[p.SHA]
			if _, done := keys[p.SHA]; done {
				continue
			}
			a := rp.anchorOf()
			if a < 0 {
				a = last
			}
			last = a
			c := a / cluster
			if mode == reconPinsApart && rp.coord < 0 {
				c += 1 << 40 // every dependent after every pin piece
			}
			keys[p.SHA] = key{f.isHeader(p.SHA), c, rp.depth, a, 0}
		}
	}
	type row struct {
		h [32]byte
		key
	}
	rows := make([]row, len(f.order))
	for i, sha := range f.order {
		rows[i] = row{h: sha, key: keys[sha]}
		rows[i].seq = i
	}
	// The original sequence is a unique tie-breaker, so stability is redundant.
	slices.SortFunc(rows, func(a, b row) int {
		x, y := a.key, b.key
		if x.hdr != y.hdr {
			if x.hdr {
				return -1
			}
			return 1
		}
		if x.hdr {
			return cmp.Or(cmp.Compare(x.depth, y.depth), cmp.Compare(x.seq, y.seq))
		}
		return cmp.Or(cmp.Compare(x.cluster, y.cluster), cmp.Compare(x.depth, y.depth), cmp.Compare(x.anchor, y.anchor), cmp.Compare(x.seq, y.seq))
	})
	out := make([][32]byte, len(rows))
	for i, r := range rows {
		out[i] = r.h
	}
	return out
}

func (s *Store) reconEstimateMA17(f *reconFamily, order [][32]byte) (now, planned float64) {
	st := s.packSnap()
	type win struct {
		pack int64
		w    int64
	}
	type region struct{ pack, off, size, logical int64 }
	cur := make(map[[32]byte]region, len(f.pieces))
	for sha := range f.pieces {
		if loc, ok := st.lookup(sha); ok {
			cur[sha] = region{int64(loc.pack), int64(loc.off), int64(loc.stored), int64(loc.logical)}
		}
	}
	plan := make(map[[32]byte]region, len(order))
	// Planned packs get negative numbers so they never alias a current pack.
	var vpack, voff, vlog int64 = 0, 0, defaultPackTargetBytes
	for _, sha := range order {
		loc, ok := cur[sha]
		if !ok {
			continue
		}
		if vlog >= defaultPackTargetBytes {
			vpack, voff, vlog = vpack-1, packHeaderSize, 0
		}
		plan[sha] = region{vpack, voff + packRecordHeaderSize, loc.size, loc.logical}
		voff += packRecordHeaderSize + loc.size
		vlog += loc.logical + packRecordHeaderSize
	}
	ws := map[win]bool{}
	count := func(where map[[32]byte]region, got [][32]byte) int {
		clear(ws)
		for _, sha := range got {
			p, ok := where[sha]
			if !ok {
				continue
			}
			for w := (p.off - packRecordHeaderSize) >> reconWindow; w <= (p.off+p.size-1)>>reconWindow; w++ {
				ws[win{p.pack, w}] = true
			}
		}
		return len(ws)
	}
	var a, b int
	for _, got := range f.probes {
		a += count(cur, got)
		b += count(plan, got)
	}
	if len(f.probes) == 0 {
		return 0, 0
	}
	return float64(a) / float64(len(f.probes)), float64(b) / float64(len(f.probes))
}

func (f *reconFamily) crossClusterMA17() (n, d int) {
	var scratch []int64
	for _, got := range f.probes {
		cs := scratch[:0]
		for _, sha := range got {
			if p := f.pieces[sha]; p != nil && p.coord >= 0 {
				cs = append(cs, p.coord)
			}
		}
		if len(cs) == 0 {
			continue
		}
		scratch = cs
		slices.Sort(cs)
		mid := cs[len(cs)/2] / reconCluster
		for _, c := range cs {
			d++
			if c/reconCluster != mid {
				n++
			}
		}
	}
	return n, d
}

func (s *Store) maintBeginMA17() (*maintEpoch, error) {
	// Events are read before T0: a file an uncounted event wrote is older than T0.
	events := s.maintEvents.Load()
	ep := &maintEpoch{t0: time.Now(), packs0: map[[2]string]bool{}}
	ep.idle = maintIdleKey{events: events, at: ep.t0}
	s.commitMu.Lock()
	defer s.commitMu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	objs, relObjs, err := s.nsObjectView("")
	if err != nil {
		return nil, err
	}
	hist, relHist, err := s.nsHistoryView("")
	if err != nil {
		relObjs()
		return nil, err
	}
	ep.objs, ep.hist, ep.release = objs, hist, func() { relObjs(); relHist() }
	ep.uploads = s.snapshotUploadsLocked()
	ep.jOff, ep.jSeq = s.journal.writeOffset, s.journal.nextSeq-1
	ep.agMark = s.agEnd()
	st := s.packSnap()
	for i, p := range st.packs {
		if !p.open && !st.isGone(uint32(i)) {
			ep.packs0[[2]string{p.tier.String(), p.id}] = true
			ep.idle.packs += sealedPackKey(p.tier, p.id)
			ep.idle.npacks++
		}
	}
	ep.idle.jSeq = ep.jSeq
	s.maint.Store(ep)
	return ep, nil
}

func sealedPackKey(t tier, id string) uint64 {
	h := uint64(14695981039346656037)
	const prime = 1099511628211
	name := t.String()
	for i := range len(name) {
		h = (h ^ uint64(name[i])) * prime
	}
	h = (h ^ '/') * prime
	for i := range len(id) {
		h = (h ^ uint64(id[i])) * prime
	}
	return h
}

func sealedHashMA17(st *packState) (uint64, int) {
	var h uint64
	n := 0
	for i, p := range st.packs {
		if p.open || st.isGone(uint32(i)) {
			continue
		}
		h += sealedPackKey(p.tier, p.id)
		n++
	}
	return h, n
}
