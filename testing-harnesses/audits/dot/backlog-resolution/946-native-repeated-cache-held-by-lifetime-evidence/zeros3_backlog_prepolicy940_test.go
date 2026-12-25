package main

import (
	"fmt"
	"io"
	"sort"
)

func (src *storeRepSource) ReadAt940(id [32]byte, p []byte, off int64, policy int) (int, error) {
	src.mu.Lock()
	defer src.mu.Unlock()
	if len(p) == 0 {
		return 0, nil
	}
	if off < 0 {
		return 0, fmt.Errorf("representation: negative offset %d", off)
	}
	if id == repEmptySHA {
		return 0, io.EOF
	}
	d := src.desc(id)
	if d == nil {
		data, err := src.chunk(id, -1)
		if err != nil {
			return 0, err
		}
		if off >= int64(len(data)) {
			return 0, io.EOF
		}
		n := copy(p, data[off:])
		if n < len(p) {
			return n, io.EOF
		}
		return n, nil
	}
	if off >= d.Size {
		return 0, io.EOF
	}
	offs := d.offsets()
	i := sort.Search(len(d.Refs), func(k int) bool { return offs[k+1] > off })
	// Read ahead as far as the sequential run so far reaches: a scan coalesces whole pack runs, a random read
	// fetches the chunks it covers.
	span := int64(len(p))
	if id == src.seqID && off == src.seqEnd {
		span = max(span, src.seqRun)
	} else {
		src.seqRun = 0
	}
	src.seqID, src.seqRun = id, src.seqRun+int64(len(p))
	n := 0
	defer func() { src.seqEnd = off + int64(n) }()
	for ; n < len(p) && i < len(d.Refs); i++ {
		ref := d.Refs[i]
		if _, cached := src.pre[ref.SHA]; !cached && !(src.lastD != nil && src.last == ref.SHA) {
			// Fetch ahead along the descriptor: one coalesced read for several chunks.
			var sums [][32]byte
			var lens []int64
			for k := i; k < len(d.Refs) && k < i+packRunMaxRecords && offs[k] < off+int64(n)+span; k++ {
				sums, lens = append(sums, d.Refs[k].SHA), append(lens, int64(d.Refs[k].Len))
			}
			src.prefetchSums940(sums, lens, policy)
		}
		data, err := src.chunk(ref.SHA, int64(ref.Len))
		if err != nil {
			return n, err
		}
		from := int64(0)
		if off+int64(n) > offs[i] {
			from = off + int64(n) - offs[i]
		}
		n += copy(p[n:], data[from:])
	}
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}
func (src *storeRepSource) prefetchSums940(sums [][32]byte, lens []int64, policy int) {
	if len(sums) < 2 || len(src.snapshot().packs) == 0 {
		return
	}
	st := src.snapshot()
	ents := make([]repPrefetchEnt, 0, len(sums))
	for i, sum := range sums {
		length := int64(-1)
		if lens != nil {
			length = lens[i]
		}
		if loc, ok := packPrimary(src.s, st, src.bad, sum, length); ok {
			ents = append(ents, repPrefetchEnt{sum, loc})
		}
	}
	src.prefetchEnts940(ents, policy)
}
func (src *storeRepSource) prefetchEnts940(ents []repPrefetchEnt, policy int) {
	if len(ents) > 0 && src.s.hasRemoteBodies() {
		sums := make([][32]byte, len(ents))
		for i := range ents {
			sums[i] = ents[i].sum
		}
		src.plan(sums, nil)
	}
	if src.preB > repPrefetchCap/2 {
		if policy&2 == 0 {
			src.pre, src.preB = nil, 0
		} else {
			// Keep only verified rows that are already within the ordered next descriptor frontier.
			var next map[[32]byte][]byte
			cost := 0
			for _, e := range ents {
				if v, ok := src.pre[e.sum]; ok {
					if next == nil {
						next = make(map[[32]byte][]byte)
					}
					if _, seen := next[e.sum]; !seen {
						next[e.sum] = v
						cost += len(v)
					}
				}
			}
			src.pre, src.preB = next, cost
		}
	}
	if policy&1 != 0 {
		q := ents[:0]
		for _, e := range ents {
			if v, ok := src.pre[e.sum]; ok && int64(len(v)) == int64(e.loc.logical) {
				continue
			}
			q = append(q, e)
		}
		ents = q
	}
	for i := 0; i < len(ents) && src.preB < repPrefetchCap; {
		first := ents[i].loc
		rs, rl := [][32]byte{ents[i].sum}, []packLoc{first}
		rh := int(src.snapshot().locEntry(ents[i].sum, first).recHdr())
		stored, logical := rh+int(first.stored), int(first.logical)
		j := i + 1
		for ; j < len(ents) && len(rl) < packRunMaxRecords; j++ {
			l := ents[j].loc
			prev := rl[len(rl)-1]
			if l.pack != first.pack || int64(l.off)-int64(rh) != int64(prev.off)+int64(prev.stored) ||
				stored+rh+int(l.stored) > packRunMaxStored || logical+int(l.logical) > packRunMaxLogical {
				break
			}
			rs, rl = append(rs, ents[j].sum), append(rl, l)
			stored += rh + int(l.stored)
			logical += int(l.logical)
		}
		if len(rl) > 1 {
			out, errs := src.readerFor(first.pack).read(rs, rl)
			for k := range out {
				if errs[k] != nil {
					if src.bad == nil {
						src.bad = map[int32]bool{}
					}
					src.bad[first.pack] = true
					continue
				}
				if src.pre == nil {
					src.pre = map[[32]byte][]byte{}
				}
				cp := append([]byte(nil), out[k]...)
				src.preB += len(cp) - len(src.pre[rs[k]])
				src.pre[rs[k]] = cp
				src.note(rs[k], cp, &rl[k])
			}
		}
		i = j
	}
}
