package main
import("context";"bytes";"fmt";"slices")
func (c *streamStateClient) querySelective2380(ctx context.Context, q StateQuery) ([]StateEntry, *stateGen, *StreamStateSpec, error) {
	cat, err := c.catalog(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	g := cat.gen(q.Generation)
	if g == nil {
		return nil, nil, nil, fmt.Errorf("stream state: %s has no generation %d (kept: %s)", c.name, q.Generation, stateKept(cat))
	}
	sp := &cat.Spec
	var selectedKeys []string
	if sp.Kind == "window" && len(q.Keys) != 0 {
		selectedKeys = slices.Clone(q.Keys)
		slices.Sort(selectedKeys)
	}
	merged := map[string][]byte{}
	take := func(k, v []byte) error {
		if old, ok := merged[string(k)]; ok {
			m, err := stateMerge(sp, k, old, v)
			if err != nil {
				return err
			}
			merged[string(k)] = m
		} else {
			merged[string(k)] = bytes.Clone(v)
		}
		return nil
	}
	// The oldest run first, so that merging sees values in the order of the runs.
	for i := len(g.Runs) - 1; i >= 0; i-- {
		ix, err := c.index(ctx, g.Runs[i])
		if err != nil {
			return nil, nil, nil, err
		}
		blocks := map[int][][]byte{} // block -> keys asked for in it (nil: all of it)
		switch {
		case len(q.Keys) > 0 && sp.Kind == "latest":
			for _, k := range q.Keys {
				kk := append([]byte{'k'}, k...)
				if b := ix.blockOf(kk); b >= 0 {
					blocks[b] = append(blocks[b], kk)
				}
			}
		default:
			lo, hi := []byte{'k'}, []byte{'l'}
			if sp.Kind == "window" {
				lo, hi = []byte{'w'}, []byte{'x'}
				if q.From != nil {
					lo = stateWindowKey(*q.From, nil)
				}
				if q.To != nil {
					hi = stateWindowKey(*q.To, nil)
				}
			}
			for b := range ix.blocks {
				last := []byte{0xff}
				if b+1 < len(ix.blocks) {
					last = ix.blocks[b+1].first
				}
				if bytes.Compare(last, lo) > 0 && bytes.Compare(ix.blocks[b].first, hi) < 0 {
					blocks[b] = nil
				}
			}
			_ = hi
		}
		order := make([]int, 0, len(blocks))
		for b := range blocks {
			order = append(order, b)
		}
		slices.Sort(order)
		for _, b := range order {
			if len(selectedKeys) != 0 && b+1 < len(ix.blocks) {
				lo, hi := ix.blocks[b].first, ix.blocks[b+1].first
				if len(lo) >= 9 && len(hi) >= 9 && lo[0] == 'w' && bytes.Equal(lo[:9], hi[:9]) {
					at, _ := slices.BinarySearch(selectedKeys, string(lo[9:]))
					if at == len(selectedKeys) || selectedKeys[at] >= string(hi[9:]) {
						continue
					}
				}
			}
			data, err := c.block(ctx, ix, b)
			if err != nil {
				return nil, nil, nil, err
			}
			want := blocks[b]
			if err := stateBlockEntries(data, func(k, v []byte) error {
				if want != nil && !slices.ContainsFunc(want, func(w []byte) bool { return bytes.Equal(w, k) }) {
					return nil
				}
				if !stateSelected(sp, &q, k) {
					return nil
				}
				return take(k, v)
			}); err != nil {
				return nil, nil, nil, err
			}
		}
	}
	keys := make([]string, 0, len(merged))
	for k := range merged {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	out := make([]StateEntry, 0, len(keys))
	for _, k := range keys {
		e, err := stateEntryOf(sp, []byte(k), merged[k])
		if err != nil {
			return nil, nil, nil, err
		}
		if e.Deleted && !q.Deleted {
			continue
		}
		out = append(out, e)
	}
	c.stats.Generation, c.stats.End = g.Gen, g.End
	return out, g, sp, nil
}
