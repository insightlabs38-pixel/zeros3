package main

import "io"

func repPQEncodeOpened246(f *repPQFile, r io.ReaderAt, size int64, opt repPQOptions, emit repPQEmit) ([]byte, repPQSizes, repPQStats, error) {
	opt.norm()
	st := repPQStats{FileBytes: size, OpaqueWhy: map[string]int64{}, CompPages: map[string]int{}, CompBytes: map[string]int64{},
		ClassBytes: map[string]int64{}, ClassCount: map[string]int{}}
	spans, err := f.Spans()
	if err != nil {
		return nil, repPQSizes{}, st, err
	}
	e := &repPQencoder{f: f, r: r, opt: &opt, st: &st, user: emit, members: map[repPQID]int{}, seen: map[repPQID]bool{}}
	e.an = repPQNewAnalyzer(r, f, opt.Limits)
	e.an.NoPredict = opt.NoPredict
	e.rec = &repPQRecipe{Size: size, Cols: make([]repPQColRec, len(f.Columns))}
	e.vs = make([]*repPQstreamWriter, len(f.Columns))
	e.ls = make([]*repPQstreamWriter, len(f.Columns))
	for i, c := range f.Columns {
		e.rec.Cols[i] = repPQColRec{Phys: c.Phys, TypeLen: c.TypeLen, MaxDef: c.MaxDef}
		if repPQnestOK(c.MaxDef, c.MaxRep) {
			e.rec.Cols[i].MaxRep = c.MaxRep
		}
	}
	for _, s := range spans {
		if err := e.span(s); err != nil {
			return nil, repPQSizes{}, st, err
		}
	}
	if st.LogicalChunks == 0 {
		return nil, repPQSizes{}, st, repPQunsupported("no column chunk is logically decodable")
	}
	for ci := range e.rec.Cols {
		c := &e.rec.Cols[ci]
		if e.vs[ci] == nil {
			continue
		}
		if c.HasL {
			if err := e.an.Runs(ci).finish(e.ls[ci].addRun); err != nil {
				return nil, repPQSizes{}, st, err
			}
		}
		for _, sw := range []struct {
			w  *repPQstreamWriter
			to *[]repPQnodeMember
		}{{e.vs[ci], &c.Vm}, {e.ls[ci], &c.Lm}} {
			if sw.w == nil {
				continue
			}
			if err := sw.w.finish(); err != nil {
				return nil, repPQSizes{}, st, err
			}
			for _, n := range sw.w.nodes {
				*sw.to = append(*sw.to, repPQnodeMember{e.member(n.id), n.items})
			}
			st.Nodes += len(sw.w.nodes)
		}
		st.ValueGroups += e.vs[ci].Groups
		st.ValueRecords += e.vs[ci].Records
		st.ValueBytes += e.vs[ci].GroupBytes
		if e.ls[ci] != nil {
			st.LevelGroups += e.ls[ci].Groups
			st.LevelRecords += e.ls[ci].Records
			st.LevelBytes += e.ls[ci].GroupBytes
		}
	}
	e.rec.Digests = e.digests
	st.Members = len(e.digests)
	b, sz := e.rec.Marshal()
	return b, sz, st, nil
}
