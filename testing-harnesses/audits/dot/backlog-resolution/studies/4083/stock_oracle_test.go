package main

import "runtime"

func (p *repGTPack) auditResolve4083(clear bool, receipt *retained4083, source func(int, []byte)) (repGTResolveStats, error) {
	var st repGTResolveStats
	lim := p.Lim
	n := len(p.Entries)
	ofsKids := map[int][]int{}
	refWait := map[string][]int{}
	var roots []int
	for i := range p.Entries {
		e := &p.Entries[i]
		switch e.Kind {
		case repGTofsDelta:
			b, ok := p.byOff[e.BaseOff]
			if !ok {
				return st, repGTcorrupt("OFS base offset %d is not an entry boundary", e.BaseOff)
			}
			e.Base = b
			ofsKids[b] = append(ofsKids[b], i)
		case repGTrefDelta:
			refWait[string(e.BaseRef)] = append(refWait[string(e.BaseRef)], i)
		default:
			roots = append(roots, i)
		}
	}
	ids := make(map[string]int, n)
	done := 0
	type frame struct {
		idx     int
		payload []byte
		kids    []int
		next    int
	}
	var stack []frame
	observe := func(root bool) {
		live, stale := int64(0), int64(0)
		for i, f := range stack[:cap(stack)] {
			if i < len(stack) {
				live += int64(cap(f.payload))
			} else {
				stale += int64(cap(f.payload))
			}
		}
		receipt.MaxLive = max(receipt.MaxLive, live)
		receipt.MaxStale = max(receipt.MaxStale, stale)
		receipt.MaxCombined = max(receipt.MaxCombined, live+stale)
		receipt.StaleSum += stale
		receipt.Events++
		if root {
			runtime.GC()
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			receipt.RootStale = append(receipt.RootStale, stale)
			receipt.RootHeap = append(receipt.RootHeap, m.HeapAlloc)
			runtime.KeepAlive(stack)
		}
	}

	register := func(i int, t repGTObjType, payload []byte, depth int) error {
		e := &p.Entries[i]
		e.Type, e.RSize, e.Depth = t, int64(len(payload)), depth
		e.ID = repGTObjectID(p.Algo, t, payload)
		source(i, payload)
		if _, dup := ids[string(e.ID)]; dup {
			return repGTErrUnsupported
		}
		ids[string(e.ID)] = i
		done++
		if depth > st.MaxDepth {
			st.MaxDepth = depth
		}
		kids := append([]int(nil), ofsKids[i]...)
		if w, ok := refWait[string(e.ID)]; ok {
			kids = append(kids, w...)
			delete(refWait, string(e.ID))
		}
		if len(kids) == 0 {
			return nil
		}
		stack = append(stack, frame{idx: i, payload: payload, kids: kids})
		observe(false)
		return nil
	}
	for _, r := range roots {
		e := &p.Entries[r]
		pl, err := p.Inflate(r)
		if err != nil {
			return st, err
		}
		st.Inflated += int64(len(pl))
		st.Full++
		if err := register(r, repGTObjType(e.Kind), pl, 0); err != nil {
			return st, err
		}
		for len(stack) > 0 {
			f := &stack[len(stack)-1]
			if f.next >= len(f.kids) {
				if clear {
					stack[len(stack)-1] = frame{}
				}
				stack = stack[:len(stack)-1]
				observe(false)
				continue
			}
			k := f.kids[f.next]
			f.next++
			ke := &p.Entries[k]
			if depth := p.Entries[f.idx].Depth + 1; depth > lim.MaxDeltaDepth {
				return st, repGTlimit("delta depth %d", depth)
			}
			d, err := p.Inflate(k)
			if err != nil {
				return st, err
			}
			st.Inflated += int64(len(d))
			if st.Inflated > lim.MaxInflated {
				return st, repGTlimit("inflated bytes > %d", lim.MaxInflated)
			}
			_, tgt, _, herr := repGTParseDeltaHeader(d)
			if herr != nil {
				return st, herr
			}
			if tgt > uint64(lim.MaxObjectSize) {
				return st, repGTlimit("delta target %d", tgt)
			}
			if st.DeltaOut += int64(tgt); st.DeltaOut > lim.MaxDeltaOut {
				return st, repGTlimit("delta output > %d", lim.MaxDeltaOut)
			}
			out, err := repGTApplyDelta(f.payload, d, lim.MaxObjectSize)
			if err != nil {
				return st, err
			}
			ke.Base = f.idx
			st.Delta++
			if err := register(k, p.Entries[f.idx].Type, out, p.Entries[f.idx].Depth+1); err != nil {
				return st, err
			}
		}
		observe(true)
	}
	if done != n {
		return st, repGTErrThin
	}
	p.ids = ids
	p.resolved = true
	return st, nil
}
