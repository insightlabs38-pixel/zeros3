import pathlib,sys
base,dst=map(pathlib.Path,sys.argv[1:3]);mode=set(sys.argv[3:]); s=base.read_text()
def edit(fn,a,b):
 global s
 off=s.index('func '+fn+'(')
 end=s.find('\n// Port source:',off)
 assert end>off
 p=s[off:end]
 assert p.count(a)==1,(fn,a)
 s=s[:off]+p.replace(a,b)+s[end:]
if 'seek' in mode or 'bulk' in mode:
 marker='''	parse repPQparseRec
	stats *repPQRangeStats'''
 assert s.count(marker)==1
 s=s.replace(marker,'''	parse repPQparseRec
	stats *repPQRangeStats
	fixed int // >0 only when the value parser accepts exactly fixed bytes''')
 edit('repPQnewCursor','''	return &repPQcursor{get: get, ref: ref, parse: parse, stats: st}
}''','''	return &repPQcursor{get: get, ref: ref, parse: parse, stats: st}
}

func repPQnewValueCursor(get repPQGetter, ref *repPQstreamRef, spec repPQcolSpec, st *repPQRangeStats) *repPQcursor {
	c := repPQnewCursor(get, ref, spec.valueParser(), st)
	c.fixed = spec.width()
	return c
}''')
 edit('(d *repPQdecoder) position','''repPQnewCursor(d.get, &col.V, cs.spec.valueParser(), &d.stats)''','''repPQnewValueCursor(d.get, &col.V, cs.spec, &d.stats)''')
 edit('(d *repPQdecoder) dictOf','''repPQnewCursor(d.get, &d.rec.Cols[s.Col].V, cs.spec.valueParser(), &d.stats)''','''repPQnewValueCursor(d.get, &d.rec.Cols[s.Col].V, cs.spec, &d.stats)''')
if 'seek' in mode:
 edit('(c *repPQcursor) seek','''			for c.gp < len(c.grp) {''','''			// A fixed-width parser accepts a record after checking precisely
			// its bounds. If the destination is physically present, none of
			// the preceding fixed records can be short. Keep the ordered
			// fallback for partial groups and stateful record parsers.
			if w := c.fixed; w > 0 && item >= base {
				skip := item - base
				if skip < uint64(len(c.grp)/w) {
					c.gp = int(skip) * w
					return 0, nil
				}
			}
			for c.gp < len(c.grp) {''')
if 'bulk' in mode:
 edit('(d *repPQdecoder) readValues','''	for i := 0; i < k; i++ {''','''	if w := r.fixed; w > 0 && cs.spec.Phys != repPQTBoolean && k <= math.MaxInt/w && int64(k) <= d.lim.MaxPage/int64(w) {
		for r.n < k {
			c := cs.v
			if take := min(k-r.n, (len(c.grp)-c.gp)/w); take > 0 {
				if r.buf == nil {
					r.buf = make([]byte, 0, min(k*w, 256<<10))
				}
				end := c.gp + take*w
				r.buf = append(r.buf, c.grp[c.gp:end]...)
				r.n += take
				c.gp = end
				continue
			}
			rec, _, err := c.next()
			if errors.Is(err, io.EOF) {
				return r, repPQrecipeErr("the value stream ends before the page does")
			}
			if err != nil {
				return r, err
			}
			if r.buf == nil {
				r.buf = make([]byte, 0, min(k*w, 256<<10))
			}
			r.add(rec)
		}
		cs.vnext += uint64(k)
		return r, nil
	}
	for i := 0; i < k; i++ {''')
if 'node' in mode:
 edit('(s *repPQstreamWriter) closeNode','''	b := binary.AppendUvarint(nil, uint64(len(s.ents)))
	var total uint64
	for _, e := range s.ents {
		b = append(b, e.id[:]...)
		b = binary.AppendUvarint(b, e.items)
		total += e.items
	}''','''	n := uint64(len(s.ents))
	capacity := repPQuvLen(n) + 32*len(s.ents)
	var total uint64
	for i := range s.ents {
		e := &s.ents[i]
		capacity += repPQuvLen(e.items)
		total += e.items
	}
	b := binary.AppendUvarint(make([]byte, 0, capacity), n)
	for i := range s.ents {
		e := &s.ents[i]
		b = append(b, e.id[:]...)
		b = binary.AppendUvarint(b, e.items)
	}''')
 edit('repPQparseNode','''	n, k := repPQreadUv(b)''','''	ents, _, err := repPQparseNodeItems(b, maxEnt, false)
	return ents, err
}

// repPQparseNodeItems sums authenticated entry counts once for cursor positioning.
func repPQparseNodeItems(b []byte, maxEnt int, sumItems bool) ([]repPQentry, uint64, error) {
	n, k := repPQreadUv(b)''')
 edit('repPQparseNodeItems','''n > uint64(len(b)) {
		return nil, repPQrecipeErr("node entry count")''','''n > uint64(len(b)-k)/33 {
		return nil, 0, repPQrecipeErr("node entry count")''')
 edit('repPQparseNodeItems','''	out := make([]repPQentry, 0, n)''','''	out := make([]repPQentry, n)
	var total uint64''')
 edit('repPQparseNodeItems','''return nil, repPQrecipeErr("node entry %d is cut short", i)''','''return nil, 0, repPQrecipeErr("node entry %d is cut short", i)''')
 edit('repPQparseNodeItems','''return nil, repPQrecipeErr("node entry %d item count", i)''','''return nil, 0, repPQrecipeErr("node entry %d item count", i)''')
 edit('repPQparseNodeItems','''		e.items = it
		out = append(out, e)''','''		e.items = it
		if sumItems {
			if it > math.MaxUint64-total {
				return nil, 0, repPQrecipeErr("node item total")
			}
			total += it
		}
		out[i] = e''')
 edit('repPQparseNodeItems','''return nil, repPQrecipeErr("%d bytes after the node entries", len(b)-pos)''','''return nil, 0, repPQrecipeErr("%d bytes after the node entries", len(b)-pos)''')
 edit('repPQparseNodeItems','''	return out, nil''','''	return out, total, nil''')
 edit('(c *repPQcursor) loadNode','''	ents, err := repPQparseNode(b, repPQnodeMax*4)
	if err != nil {
		return err
	}
	var sum uint64
	for _, e := range ents {
		sum += e.items
	}''','''	ents, sum, err := repPQparseNodeItems(b, repPQnodeMax*4, true)
	if err != nil {
		return err
	}''')
if 'fanout' in mode:
 a=s.index('type repPQstreamWriter struct')
 off=s.rfind('\n// Port source:',0,a)
 s=s[:off]+'''
// ma95LabFanout is assigned only by the serial research harness, never deployed.
var ma95LabFanout = [3]int{repPQnodeMin, repPQnodeAvg, repPQnodeMax}
'''+s[off:]
 edit('(s *repPQstreamWriter) closeGroup','''len(s.ents) >= repPQnodeMax || len(s.ents) >= repPQnodeMin && id[0]&(repPQnodeAvg-1) == 0''','''len(s.ents) >= ma95LabFanout[2] || len(s.ents) >= ma95LabFanout[0] && id[0]&byte(ma95LabFanout[1]-1) == 0''')
dst.write_text(s)
