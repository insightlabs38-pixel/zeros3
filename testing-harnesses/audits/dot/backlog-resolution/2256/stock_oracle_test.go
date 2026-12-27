package main

import (
	"bytes"
	"context"
)

func (c *streamStateClient) mergeStock2256(ctx context.Context, sp *StreamStateSpec, runs []stateRun, gen uint64) (stateRun, error) {
	type src struct {
		data []byte
		ix   *stateRunIndex
		bi   int
		ents [][2][]byte
		at   int
	}
	srcs := make([]*src, len(runs))
	for i, r := range runs {
		ix, b, err := c.whole(ctx, r)
		if err != nil {
			return stateRun{}, err
		}
		srcs[i] = &src{data: b, ix: ix, bi: -1}
	}
	next := func(s *src) ([]byte, []byte, error) { // the entry at s, loading blocks in turn
		for s.at >= len(s.ents) {
			if s.bi++; s.bi >= len(s.ix.blocks) {
				return nil, nil, nil
			}
			r := s.ix.blocks[s.bi]
			s.ents, s.at = s.ents[:0], 0
			if err := stateBlockEntries(s.data[r.off:r.off+r.size], func(k, v []byte) error {
				s.ents = append(s.ents, [2][]byte{k, v})
				return nil
			}); err != nil {
				return nil, nil, err
			}
		}
		e := s.ents[s.at]
		return e[0], e[1], nil
	}
	w := newStateRunWriter()
	for {
		var low []byte
		for _, s := range srcs {
			k, _, err := next(s)
			if err != nil {
				return stateRun{}, err
			}
			if k != nil && (low == nil || bytes.Compare(k, low) < 0) {
				low = k
			}
		}
		if low == nil {
			break
		}
		low = bytes.Clone(low)
		var val []byte
		for i := len(srcs) - 1; i >= 0; i-- { // the oldest first
			s := srcs[i]
			if k, v, _ := next(s); k != nil && bytes.Equal(k, low) {
				if val == nil {
					val = v
				} else {
					var err error
					if val, err = stateMerge(sp, low, val, v); err != nil {
						return stateRun{}, err
					}
				}
				s.at++
			}
		}
		if err := w.add(low, val); err != nil {
			return stateRun{}, err
		}
	}
	b, row := w.finish()
	row.Written = gen
	if err := c.putRun(ctx, b, row); err != nil {
		return stateRun{}, err
	}
	c.stats.RunsMerged += len(runs)
	return row, nil
}
