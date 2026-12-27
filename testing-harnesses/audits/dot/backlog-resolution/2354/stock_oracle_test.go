package main
import("bytes";"context";"os";"crypto/sha256")
func (c *streamStateClient) mergeStock2354(ctx context.Context, sp *StreamStateSpec, runs []stateRun, gen uint64, observe func()) (stateRun, error) {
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
	if observe!=nil{observe()}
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
func (c *streamStateClient) mergeSpool2354(ctx context.Context, sp *StreamStateSpec, runs []stateRun, gen uint64, dir string, span int64, observe func()) (stateRun, error) {
	type src struct {
		file *os.File
		ix   *stateRunIndex
		bi   int
		ents [][2][]byte
		at   int
	}
	srcs := make([]*src, len(runs))
	for i, r := range runs {
		ix, spool, err := spoolState2354(ctx,c,r,dir,span)
		if err != nil { return stateRun{},err }
		defer func(){name:=spool.Name();spool.Close();os.Remove(name)}()
		srcs[i] = &src{file:spool, ix:ix,bi:-1}
	}
	if observe!=nil{observe()}
	next := func(s *src) ([]byte, []byte, error) { // the entry at s, loading blocks in turn
		for s.at >= len(s.ents) {
			if s.bi++; s.bi >= len(s.ix.blocks) {
				return nil, nil, nil
			}
			r := s.ix.blocks[s.bi]
			clear(s.ents);s.ents, s.at = s.ents[:0], 0
			data:=make([]byte,r.size);if n,e:=s.file.ReadAt(data,r.off);e!=nil||int64(n)!=r.size||sha256.Sum256(data)!=r.sum{return nil,nil,errStateRun}
			if err := stateBlockEntries(data, func(k, v []byte) error {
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
