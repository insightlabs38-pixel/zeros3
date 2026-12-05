import pathlib,sys
base,dst=map(pathlib.Path,sys.argv[1:3]); mode=set(sys.argv[3:]); s=base.read_text()
def edit(fn,a,b):
 global s
 off=s.index('func '+fn+'(')
 end=s.find('\n// Port source:',off)
 assert end>off
 part=s[off:end]
 assert part.count(a)==1,fn
 s=s[:off]+part.replace(a,b)+s[end:]
if 'direct' in mode:
 edit('repPQComponents','''	for ci := range rec.Cols {''','''	return repPQcomponents(rec, get, emit)
}

func repPQcomponents(rec *repPQRecipe, get repPQGetter, emit func(repPQID)) error {
	for ci := range rec.Cols {''')
 edit('repSCparquetRecipe','''([]byte, error) {''','''(*repPQRecipe, error) {''')
 edit('repSCparquetRecipe','''	rec := append([]byte(nil), c.Rep.Recipe...)''','''	rec := make([]byte, len(c.Rep.Recipe), len(c.Rep.Recipe)+32*len(c.Rep.Members))
	copy(rec, c.Rep.Recipe)''')
 edit('repSCparquetRecipe','''	return rec, nil''','''	return parsed, nil''')
 edit('(repSCparquetDecoder) Decode','''	return repPQDecode(c.W, rec, func(id repPQID) ([]byte, error) { return c.structuredGet(id) }, repStructuredParquetLimits())''','''	_, err = repPQdecodeRange(c.W, rec, c.structuredGet, 0, rec.Size, repStructuredParquetLimits())
	return err''')
 edit('(repSCparquetDecoder) Expand','''	return repPQComponents(rec, func(id repPQID) ([]byte, error) { return c.structuredGet(id) }, repStructuredParquetLimits(), func(id repPQID) { emit(id) })''','''	return repPQcomponents(rec, c.structuredGet, emit)''')
 edit('repSCParquetRangeTo','''	return repPQDecodeRange(w, rec, func(id repPQID) ([]byte, error) { return c.structuredGet(id) }, off, n, repStructuredParquetLimits())''','''	return repPQdecodeRange(w, rec, c.structuredGet, off, n, repStructuredParquetLimits())''')
if 'capacity' in mode:
 edit('repPQappendExplicit','''	var w repPQbitWriter''','''	w := repPQbitWriter{out: slices.Grow(b, (len(pad)*bw+7)/8)}''')
 edit('repPQappendExplicit','''	return append(b, w.out...)''','''	return w.out''')
 edit('(r *repPQRecipe) Marshal','''	b := []byte{ver}''','''	// Inline frames and page headers dominate many heads. A lower bound from
	// this familiar structure avoids repeated copies without a full dry-run.
	capHint := 16 + 32*len(r.Digests) + 3*len(r.Cols) + 2*len(r.Segs)
	for i := range r.Segs {
		s := &r.Segs[i]
		capHint += len(s.Frame) + len(s.Hdr) + len(s.Lay.Delta)
	}
	b := make([]byte, 1, capHint)
	b[0] = ver''')
 edit('(r *repPQrrd) explicit','''	for i := uint64(0); i < np && r.err == nil; i++ {
		pad = append(pad, repPQunpack(p, int(i), bw))
	}''','''	if np != 0 && r.err == nil {
		pad = make([]uint32, int(np))
		for i := range pad {
			pad[i] = repPQunpack(p, i, bw)
		}
	}''')
if 'parts' in mode:
 assert 'direct' in mode
 edit('repSCparquetRecipe','''	rec := make([]byte, len(c.Rep.Recipe), len(c.Rep.Recipe)+32*len(c.Rep.Members))
	copy(rec, c.Rep.Recipe)
''','')
 edit('repSCparquetRecipe','''		rec = append(rec, c.Rep.Members[i].SHA[:]...)
''','')
 edit('repSCparquetRecipe','''	repPQParseRecipe(rec, repStructuredParquetLimits())''','''	repPQparseRecipeParts(c.Rep.Recipe, c.Rep.Members, true, repStructuredParquetLimits())''') if False else None
 edit('repSCparquetRecipe','''parsed, err := repPQParseRecipe(rec, repStructuredParquetLimits())''','''parsed, err := repPQparseRecipeParts(c.Rep.Recipe, c.Rep.Members, true, repStructuredParquetLimits())''')
 edit('repPQParseRecipe','''	lim = lim.norm()''','''	return repPQparseRecipeParts(b, nil, false, lim)
}

// repPQparseRecipeParts also accepts the authenticated split-recipe form: the wrapper
// checks every member role, and each digest is copied from its original member entry.
func repPQparseRecipeParts(b []byte, members []repMember, split bool, lim repPQLimits) (*repPQRecipe, error) {
	lim = lim.norm()''')
 edit('repPQparseRecipeParts','''	if ndig*32 > uint64(len(b)) {
		return nil, repPQrecipeErr("%d members do not fit", ndig)
	}''','''	var packedDigests []byte
	if split {
		if ndig != uint64(len(members)) {
			return nil, repPQrecipeErr("%d members declared, %d supplied", ndig, len(members))
		}
	} else {
		if ndig*32 > uint64(len(b)-r.pos) {
			return nil, repPQrecipeErr("%d members do not fit after the header", ndig)
		}
		headEnd := len(b) - int(ndig)*32
		r.b, packedDigests = b[:headEnd], b[headEnd:]
	}
	if ncols > uint64(len(r.b)-r.pos)/3 {
		return nil, repPQrecipeErr("%d columns do not fit", ncols)
	}''')
 edit('repPQparseRecipeParts','''if n > uint64(len(b)-r.pos) {
			r.fail("%d stream nodes in %d bytes", n, len(b)-r.pos)''','''if n > uint64(len(r.b)-r.pos)/2 {
			r.fail("%d stream nodes in %d bytes", n, len(r.b)-r.pos)''')
 edit('repPQparseRecipeParts','''if nsegs > uint64(len(b)) {
		r.fail("%d segments in %d bytes", nsegs, len(b))
	}''','''if nsegs > uint64(len(r.b)-r.pos)/2 {
		r.fail("%d segments in %d bytes", nsegs, len(r.b)-r.pos)
	}
	if r.err != nil {
		return nil, r.err
	}''')
 edit('repPQparseRecipeParts','''	rest := b[r.pos:]
	if uint64(len(rest)) != 32*ndig {
		return nil, repPQrecipeErr("%d bytes after the head, %d members declared", len(rest), ndig)
	}
	out.Digests = make([]repPQID, ndig)
	for i := range out.Digests {
		copy(out.Digests[i][:], rest[32*i:])
	}''','''	if r.pos != len(r.b) {
		return nil, repPQrecipeErr("%d bytes after the head, %d members declared", len(r.b)-r.pos, ndig)
	}
	out.Digests = make([]repPQID, ndig)
	for i := range out.Digests {
		if split {
			out.Digests[i] = members[i].SHA
		} else {
			copy(out.Digests[i][:], packedDigests[32*i:])
		}
	}''')
if 'headers' in mode:
 assert 'parts' in mode
 edit('repPQParsePageHeader','''	lim = lim.norm()
	r := repTCNewReader(b, lim.Thrift)
	p := &repPQPage{IsComp: true}''','''	return repPQparsePageHeaderInto(b, lim.norm(), new(repPQPage))
}

// repPQparsePageHeaderInto writes into fresh caller-owned storage. The scanner
// retains the same independently owned public result as before.
func repPQparsePageHeaderInto(b []byte, lim repPQLimits, p *repPQPage) (*repPQPage, error) {
	r := repTCNewReader(b, lim.Thrift)
	*p = repPQPage{IsComp: true}''')
 edit('repPQparseRecipeParts','''	var vtot, ltot []uint64''','''	// Size once after checking the minimum bytes for each column in the head.
	type colState struct { vtot, ltot, vpos, lpos uint64; lastDict int }
	states := make([]colState, ncols)
	if ncols != 0 {
		out.Cols = make([]repPQColRec, 0, ncols)
	}''')
 edit('repPQparseRecipeParts','''		var vt, lt uint64
		c.Vm = node(c.HasV, &vt)
		c.Lm = node(c.HasL, &lt)
		vtot, ltot = append(vtot, vt), append(ltot, lt)''','''		st := &states[i]
		st.lastDict = -1
		c.Vm = node(c.HasV, &st.vtot)
		c.Lm = node(c.HasL, &st.ltot)''')
 edit('repPQparseRecipeParts','''	vpos := make([]uint64, len(out.Cols))
	lpos := make([]uint64, len(out.Cols))
	lastDict := make([]int, len(out.Cols))
	for i := range lastDict {
		lastDict[i] = -1
	}''','''	var pageSlab []repPQPage''')
 edit('repPQparseRecipeParts','''			pg, err := repPQParsePageHeader(s.Hdr, lim)''','''			if len(pageSlab) == 0 {
				pageSlab = make([]repPQPage, min(nsegs-i, 128))
			}
			pg, err := repPQparsePageHeaderInto(s.Hdr, lim, &pageSlab[0])
			pageSlab = pageSlab[1:]''')
 edit('repPQparseRecipeParts','''			col := &out.Cols[s.Col]''','''			col, st := &out.Cols[s.Col], &states[s.Col]''')
 edit('repPQparseRecipeParts','''				s.VPos = vpos[s.Col]
				lastDict[s.Col] = int(i)''','''				s.VPos = st.vpos
				st.lastDict = int(i)''')
 edit('repPQparseRecipeParts','''			s.VPos, s.LPos, s.DictSeg = vpos[s.Col], lpos[s.Col], lastDict[s.Col]
			vpos[s.Col] += uint64(s.Present)
			if col.MaxDef > 0 {
				lpos[s.Col] += n
			}''','''			s.VPos, s.LPos, s.DictSeg = st.vpos, st.lpos, st.lastDict
			st.vpos += uint64(s.Present)
			if col.MaxDef > 0 {
				st.lpos += n
			}''')
 edit('repPQparseRecipeParts','''		if out.Cols[i].HasV && vpos[i] != vtot[i] {
			return nil, repPQrecipeErr("column %d: pages consume %d values, the stream holds %d", i, vpos[i], vtot[i])
		}
		if out.Cols[i].HasL && lpos[i] != ltot[i] {
			return nil, repPQrecipeErr("column %d: pages consume %d levels, the stream holds %d", i, lpos[i], ltot[i])
		}
		out.Cols[i].V.total, out.Cols[i].L.total = vtot[i], ltot[i]''','''		st := &states[i]
		if out.Cols[i].HasV && st.vpos != st.vtot {
			return nil, repPQrecipeErr("column %d: pages consume %d values, the stream holds %d", i, st.vpos, st.vtot)
		}
		if out.Cols[i].HasL && st.lpos != st.ltot {
			return nil, repPQrecipeErr("column %d: pages consume %d levels, the stream holds %d", i, st.lpos, st.ltot)
		}
		out.Cols[i].V.total, out.Cols[i].L.total = st.vtot, st.ltot''')
 edit('repPQparseRecipeParts','''			for _, n := range st.m {
				st.to.nodes = append(st.to.nodes, repPQnodeRef{out.Digests[n.member], n.items})
			}''','''			if len(st.m) != 0 {
				st.to.nodes = make([]repPQnodeRef, len(st.m))
				for i, n := range st.m {
					st.to.nodes[i] = repPQnodeRef{out.Digests[n.member], n.items}
				}
			}''')
dst.write_text(s)
