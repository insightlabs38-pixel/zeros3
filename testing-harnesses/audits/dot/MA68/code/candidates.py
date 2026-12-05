from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def r(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a)
 s=s.replace(a,b)
for variant in sys.argv[3].split(','):
 if variant=='tail':
  r('''func agScan(b []byte, seq uint64, from int64) (ents []agEnt, end int64, sealed bool, damaged []string) {
	off := from
	for off < int64(len(b)) {
		kind, p, n, ok := agParse(b[off:])''','''func agScan(b []byte, seq uint64, from int64) ([]agEnt, int64, bool, []string) {
	return agScanSpan(b, seq, from, 0)
}

// agScanSpan uses the same on-disk locations even when b starts at a verified cursor.
func agScanSpan(b []byte, seq uint64, from, base int64) (ents []agEnt, end int64, sealed bool, damaged []string) {
	off := from
	limit := base + int64(len(b))
	for off < limit {
		kind, p, n, ok := agParse(b[off-base:])''')
  r('''			for i := off + 1; i < int64(len(b)); {
				j := bytes.Index(b[i:], []byte(agFrameMagic))''','''			for i := off + 1; i < limit; {
				j := bytes.Index(b[i-base:], []byte(agFrameMagic))''')
  r('''				if _, _, _, ok := agParse(b[i+int64(j):]); ok {''','''				if _, _, _, ok := agParse(b[i-base+int64(j):]); ok {''')
  r('''		if fi.Size() != g.size {
			b, err := io.ReadAll(io.NewSectionReader(g.f, 0, fi.Size()))
			if err != nil {
				return err
			}
			g.size = fi.Size()
			ents, end, sealed, dmg := agScan(b, g.seq, g.end)''','''		if fi.Size() != g.size {
			// The previously indexed prefix is immutable. Retain the exact old
			// frame cursor and retry a torn/unrecognized suffix from that cursor.
			base := min(g.end, fi.Size())
			b, err := io.ReadAll(io.NewSectionReader(g.f, base, fi.Size()-base))
			if err != nil {
				return err
			}
			g.size = fi.Size()
			ents, end, sealed, dmg := agScanSpan(b, g.seq, g.end, base)''')
 elif variant=='history':
  r('''older     map[[32]byte][]uint64 // groups holding superseded frames of a content (with multiplicity)''','''older     map[[32]byte][]uint64 // distinct groups holding superseded frames, in log order''')
  r('''			x.older[e.sha] = append(x.older[e.sha], prev.seq)''','''			qs := x.older[e.sha]
			if len(qs) == 0 || qs[len(qs)-1] != prev.seq {
				x.older[e.sha] = append(qs, prev.seq)
			}''')
 elif variant=='reuse':
  r('''func (x *agLog) apply(g *agGroup, ents []agEnt) {
	for _, e := range ents {''','''func (x *agLog) indexEntries(g *agGroup, ents []agEnt) {
	for _, e := range ents {''')
  r('''	if !g.sealed {
		g.ents = append(g.ents, ents...)
	}
}

// agHasGroups''','''}

func (x *agLog) apply(g *agGroup, ents []agEnt) {
	x.indexEntries(g, ents)
	if !g.sealed {
		g.ents = append(g.ents, ents...)
	}
}

func (x *agLog) indexOpened(g *agGroup) {
	x.indexEntries(g, g.ents)
	if g.sealed {
		g.ents = nil
	}
}

// agHasGroups''')
  a='''		fr := g.ents
		g.ents = nil
		x.apply(g, fr)
		if g.sealed {
			g.ents = nil
		}'''
  assert s.count(a)==2
  s=s.replace(a,'''		x.indexOpened(g)''')
 elif variant=='append':
  r('''		var buf []byte
		var ents []agEnt
		off := g.end
		for len(frames) > 0 && (len(ents) == 0 || off+int64(len(frames[0])) <= agTargetBytes) {
			fr := frames[0]
			kind, p, n, _ := agParse(fr)
			ents = append(ents, agEnt{agFrameSHA(kind, p), agLoc{g.seq, off, n, kind}})
			buf = append(buf, fr...)
			off += n
			frames = frames[1:]
		}
		if err := s.agWrite(g, buf, g.end, pub); err != nil {''','''		var ents []agEnt
		off := g.end
		batch, size := 0, 0
		for batch < len(frames) && (batch == 0 || off+int64(len(frames[batch])) <= agTargetBytes) {
			fr := frames[batch]
			kind, p, n, _ := agParse(fr)
			ents = append(ents, agEnt{agFrameSHA(kind, p), agLoc{g.seq, off, n, kind}})
			off += n
			size += len(fr)
			batch++
		}
		buf := frames[0] // the usual single-record commit needs no intermediate copy
		if batch > 1 {
			buf = make([]byte, 0, size)
			for _, fr := range frames[:batch] {
				buf = append(buf, fr...)
			}
		}
		frames = frames[batch:]
		if err := s.agWrite(g, buf, g.end, pub); err != nil {''')
 elif variant=='seal':
  r('''func agSealPayload(ents []agEnt) []byte {
	b := binary.AppendUvarint(nil, uint64(len(ents)))''','''func agSealPayloadSize(ents []agEnt) int {
	width := func(v uint64) int { return max(1, (bits.Len64(v)+6)/7) }
	n := width(uint64(len(ents)))
	for _, e := range ents {
		n += 33 + width(uint64(e.loc.off)) + width(uint64(e.loc.n))
	}
	return n
}

func agSealPayload(ents []agEnt) []byte {
	return agSealAppend(make([]byte, 0, agSealPayloadSize(ents)), ents)
}

func agSealAppend(b []byte, ents []agEnt) []byte {
	b = binary.AppendUvarint(b, uint64(len(ents)))''')
  r('''	p = p[k:]
	prev := int64(agHeaderLen)
	for i := uint64(0); i < cnt; i++ {''','''	p = p[k:]
	if cnt > uint64(len(p))/35 {
		return nil, 0, false
	}
	if cnt != 0 {
		ents = make([]agEnt, 0, cnt)
	}
	prev := int64(agHeaderLen)
	for i := uint64(0); i < cnt; i++ {''')
  r('''	x.mu.RLock()
	fr := agFrame(agSealFrame, agSealPayload(g.ents))
	x.mu.RUnlock()
	at := g.end
	if g.size > g.end && len(g.damaged) > 0 {
		at = g.size // never overwrite bytes after a damaged region: they may hold valid frames
	}
	b := binary.LittleEndian.AppendUint64(fr, uint64(at))
	b = append(b, agTrailMagic...)''','''	x.mu.RLock()
	at := g.end
	if g.size > g.end && len(g.damaged) > 0 {
		at = g.size // never overwrite bytes after a damaged region: they may hold valid frames
	}
	n := agSealPayloadSize(g.ents)
	b := make([]byte, 0, agFrameOver+n+agTrailerLen)
	b = append(b, agFrameMagic...)
	b = append(b, agSealFrame)
	b = binary.LittleEndian.AppendUint32(b, uint32(n))
	b = agSealAppend(b, g.ents)
	b = binary.LittleEndian.AppendUint32(b, crc32.Checksum(b[4:], castagnoliTable))
	x.mu.RUnlock()
	b = binary.LittleEndian.AppendUint64(b, uint64(at))
	b = append(b, agTrailMagic...)''')
 elif variant=='density':
  r('''	live    int64    // bytes of frames that decide their content
	ents    []agEnt''','''	live       int64 // bytes of frames that decide their content
	frameBytes int64 // bytes of all indexed record/tomb frames, live or dead
	sealAt     int64 // verified seal offset; zero without a valid trailer
	sawTomb    bool  // tomb reclamation has separate rules
	ents       []agEnt''')
  r('''func agReadSeal(f *os.File, seq uint64, size int64) (ents []agEnt, end int64, ok bool) {
	if size <''','''func agReadSeal(f *os.File, seq uint64, size int64) ([]agEnt, int64, bool) {
	return agReadSealAt(f, seq, size, nil)
}

func agReadSealAt(f *os.File, seq uint64, size int64, sealAt *int64) (ents []agEnt, end int64, ok bool) {
	if size <''')
  r('''	return ents, so + n + agTrailerLen, len(p) == 0
}''','''	if len(p) == 0 && sealAt != nil {
		*sealAt = so
	}
	return ents, so + n + agTrailerLen, len(p) == 0
}''')
  r('''	if ents, end, ok := agReadSeal(f, seq, g.size); ok {''','''	if ents, end, ok := agReadSealAt(f, seq, g.size, &g.sealAt); ok {''')
  r('''		x.win[e.sha] = e.loc
		g.live += e.loc.n''','''		x.win[e.sha] = e.loc
		g.live += e.loc.n
		g.frameBytes += e.loc.n
		g.sawTomb = g.sawTomb || e.loc.kind == agTombFrame''')
  r('''	g.sealed, g.end, g.size, g.ents, x.appending = true, at+int64(len(b)), at+int64(len(b)), nil, false
	x.mu.Unlock()''','''	g.sealed, g.end, g.size, g.ents, x.appending = true, at+int64(len(b)), at+int64(len(b)), nil, false
	g.sealAt = at
	x.mu.Unlock()''')
  r('''// agCompact regroups legacy record files (when grouping is on) and rewrites sealed groups whose live''','''// allLiveDense excludes groups which cannot reclaim a record, tomb, or gap.
func (g *agGroup) allLiveDense() bool {
	return g.sealed && !g.sawTomb && g.live == g.frameBytes && g.sealAt == agHeaderLen+g.frameBytes
}

// agCompact regroups legacy record files (when grouping is on) and rewrites sealed groups whose live''')
  r('''		if g.sealed && float64(g.live) < agCompactLive*float64(g.end-agHeaderLen) {''','''		if g.sealed && !g.allLiveDense() && float64(g.live) < agCompactLive*float64(g.end-agHeaderLen) {''')
 elif variant=='filter':
  r('''			w := x.win[e.sha]
			outside := slices.ContainsFunc(x.older[e.sha], func(q uint64) bool { return !in[q] })
			x.mu.RUnlock()''','''			w := x.win[e.sha]
			outside := w == e.loc && e.loc.kind == agTombFrame &&
				slices.ContainsFunc(x.older[e.sha], func(q uint64) bool { return !in[q] })
			x.mu.RUnlock()''')
 elif variant=='compact':
  r('''		if len(dmg) > 0 {
			return fmt.Errorf("%w: group %016x changed under compaction", errAG, g.seq)
		}
		for _, e := range ents {''','''		if len(dmg) > 0 {
			return fmt.Errorf("%w: group %016x changed under compaction", errAG, g.seq)
		}
		first := len(frames)
		var keep int64
		for _, e := range ents {''')
  r('''			frames = append(frames, b[e.loc.off:e.loc.off+e.loc.n])
			rep.BytesCopied += e.loc.n
		}
	}
	// A dropped tomb''','''			frames = append(frames, b[e.loc.off:e.loc.off+e.loc.n])
			keep += e.loc.n
			rep.BytesCopied += e.loc.n
		}
		// Holding a few spans from a dead group otherwise pins its entire scan
		// buffer until every victim is selected and the durable append finishes.
		if keep > 0 && keep <= int64(len(b))/2 {
			dense := make([]byte, 0, keep)
			for i := first; i < len(frames); i++ {
				at := len(dense)
				dense = append(dense, frames[i]...)
				frames[i] = dense[at:len(dense):len(dense)]
			}
		}
	}
	// A dropped tomb''')
 elif variant!='stock':
  raise AssertionError(variant)
Path(sys.argv[2]).write_text(s)
