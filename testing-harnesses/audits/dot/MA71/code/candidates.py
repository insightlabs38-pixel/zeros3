from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
m=sys.argv[3].split(',')
def r(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a)
 s=s.replace(a,b)

if 'geometry' in m:
 r('''type deflateTranslatePlan struct {
	index      translateIndex''','''type deflateTranslatePlan struct {
	geometryOK bool // only set after the full immutable frame walk in parse
	index      translateIndex''')
 r('''	return p, nil
}

func (p *deflateTranslatePlan) read(''','''	p.geometryOK = true
	return p, nil
}

func (p *deflateTranslatePlan) read(''')
 r('''	prior := 0
	for _, f := range m.Frames {
		if f.Start != prior || f.End <= f.Start || f.End > m.DeflateLen*8 {
			return nil, work, errDeflateTranslate
		}
		prior = f.End''','''	prior := 0
	frames := m.Frames
	if p.geometryOK {
		// Geometry and final padding were verified by parse, including
		// every frame outside the requested output interval.
		first := sort.Search(len(frames), func(i int) bool {
			return m.HeaderLen+(frames[i].End+7)/8 > start
		})
		last := first + sort.Search(len(frames)-first, func(i int) bool {
			return m.HeaderLen+frames[first+i].Start/8 >= start+length
		})
		prior = frames[len(frames)-1].End
		frames = frames[first:last]
	}
	for _, f := range frames {
		if !p.geometryOK {
			if f.Start != prior || f.End <= f.Start || f.End > m.DeflateLen*8 {
				return nil, work, errDeflateTranslate
			}
			prior = f.End
		}''')

if 'bind' in m or 'bindguard' in m:
 r('''type deflateTranslatePlan struct {
''','''type deflateTranslatePlan struct {
	declaredSizes map[[32]byte]int64 // validated for this immutable rep identity
''')
 a=s.index('\tif p == nil {',s.index('func deflateTranslateRead('))
 b=s.index('\tout, _, err := p.readContext(',a)
 s=s[:a]+'''	if p == nil {
		var err error
		p, err = parseDeflateTranslate(c.Rep.Recipe)
		if err != nil {
			return err
		}
		if int64(p.index.Size) != c.Rep.Size {
			return errDeflateTranslate
		}
		sizes := make(map[[32]byte]int64, len(c.Rep.Members))
		for _, m := range c.Rep.Members {
			if m.Role != repStored || m.Size < 1 || m.Size > repDirectMax {
				return errDeflateTranslate
			}
			if prior, ok := sizes[m.SHA]; ok && prior != m.Size {
				return errDeflateTranslate
			}
			sizes[m.SHA] = m.Size
		}
		p.declaredSizes = sizes
		if c.env.Cache != nil {
			// Cap cached metadata using a conservative per-member map price.
			price := 1024*len(p.index.Frames) + 512*len(p.index.SourceTables) + len(c.Rep.Recipe) + 96*len(c.Rep.Members)
			c.env.Cache.putDerived(c.ID, p, int64(price))
		}
	}
	sizes := p.declaredSizes
'''+s[b:]

if 'bindguard' in m:
 a=s.index('\tif p == nil {',s.index('func deflateTranslateRead('))
 b=s.index('\tout, _, err := p.readContext(',a)
 s=s[:a]+"""	fresh := p == nil
	if fresh {
		var err error
		p, err = parseDeflateTranslate(c.Rep.Recipe)
		if err != nil { return err }
	}
	if int64(p.index.Size) != c.Rep.Size { return errDeflateTranslate }
	sizes := p.declaredSizes
	if sizes == nil {
		sizes = make(map[[32]byte]int64, len(c.Rep.Members))
		for _, m := range c.Rep.Members {
			if m.Role != repStored || m.Size < 1 || m.Size > repDirectMax { return errDeflateTranslate }
			if prior, ok := sizes[m.SHA]; ok && prior != m.Size { return errDeflateTranslate }
			sizes[m.SHA] = m.Size
		}
	}
	if fresh && c.env.Cache != nil {
		price := int64(1024*len(p.index.Frames) + 512*len(p.index.SourceTables) + len(c.Rep.Recipe))
		withMap := price + int64(96*len(c.Rep.Members))
		if withMap <= c.env.Cache.max/4 {
			p.declaredSizes = sizes
			price = withMap
		}
		// A larger verified binding must not block caching the smaller
		// parsed plan under the previous admission limit.
		c.env.Cache.putDerived(c.ID, p, price)
	}
"""+s[b:]

if 'indexed' in m:
 assert 'bindguard' in m
 r("""	declaredSizes map[[32]byte]int64 // validated for this immutable rep identity""","""	declaredSizes map[[32]byte]int64 // validated for this immutable rep identity
	ordered       bool              // all ordered source/program bindings checked""")
 r("""func (p *deflateTranslatePlan) readContext(ctx context.Context, start, length, wireSize int, fetch func([32]byte) ([]byte, error)) ([]byte, int64, error) {
	m, baseOffset""","""func (p *deflateTranslatePlan) readContext(ctx context.Context, start, length, wireSize int, fetch func([32]byte) ([]byte, error)) ([]byte, int64, error) {
	return p.readBound(ctx, start, length, wireSize, func(_ int, _ bool, id [32]byte) ([]byte, error) { return fetch(id) })
}

func (p *deflateTranslatePlan) readBound(ctx context.Context, start, length, wireSize int, fetch func(int, bool, [32]byte) ([]byte, error)) ([]byte, int64, error) {
	m, baseOffset""")
 r("""			p, err := fetch(m.Sources[k])""","""			p, err := fetch(k, false, m.Sources[k])""")
 if 'geometry' in m:
  r("""	frames := m.Frames
	if p.geometryOK""","""	frames := m.Frames
	baseFrame := 0
	if p.geometryOK""")
  r("""		frames = frames[first:last]
	}
	for _, f := range frames""","""		baseFrame = first
		frames = frames[first:last]
	}
	for frame, f := range frames""")
  r("""		program, err := fetch(f.Program)""","""		program, err := fetch(baseFrame+frame, true, f.Program)""")
 else:
  r("""	prior := 0
	for _, f := range m.Frames""","""	prior := 0
	for frame, f := range m.Frames""")
  r("""		program, err := fetch(f.Program)""","""		program, err := fetch(frame, true, f.Program)""")
 r("""	sizes := p.declaredSizes
	if sizes == nil {
		sizes = make(map[[32]byte]int64, len(c.Rep.Members))
		for _, m := range c.Rep.Members {
			if m.Role != repStored || m.Size < 1 || m.Size > repDirectMax { return errDeflateTranslate }
			if prior, ok := sizes[m.SHA]; ok && prior != m.Size { return errDeflateTranslate }
			sizes[m.SHA] = m.Size
		}
	}""","""	sizes := p.declaredSizes
	if sizes == nil && !p.ordered {
		sizes = make(map[[32]byte]int64, len(c.Rep.Members))
		ns := len(p.index.Sources)
		ordered := fresh && len(c.Rep.Members) == ns+len(p.index.Frames)
		for i, m := range c.Rep.Members {
			if m.Role != repStored || m.Size < 1 || m.Size > repDirectMax { return errDeflateTranslate }
			if prior, ok := sizes[m.SHA]; ok && prior != m.Size { return errDeflateTranslate }
			sizes[m.SHA] = m.Size
			if ordered {
				if i < ns {
					ordered = m.SHA == p.index.Sources[i] && m.Size == int64(p.index.SourceSizes[i])
				} else {
					ordered = m.SHA == p.index.Frames[i-ns].Program
				}
			}
		}
		if fresh { p.ordered = ordered }
	}""")
 r("""		if withMap <= c.env.Cache.max/4 {
			p.declaredSizes = sizes""","""		if !p.ordered && withMap <= c.env.Cache.max/4 {
			p.declaredSizes = sizes""")
 r("""	out, _, err := p.readContext(c.env.replayCtx, int(off), int(n), len(c.Rep.Recipe), func(id [32]byte) ([]byte, error) {
		size, ok := sizes[id]
		if !ok {
			return nil, errDeflateTranslate
		}""","""	out, _, err := p.readBound(c.env.replayCtx, int(off), int(n), len(c.Rep.Recipe), func(index int, frame bool, id [32]byte) ([]byte, error) {
		var size int64
		if p.ordered {
			if frame { index += len(p.index.Sources) }
			size = c.Rep.Members[index].Size
		} else {
			var ok bool
			size, ok = sizes[id]
			if !ok { return nil, errDeflateTranslate }
		}""")

if 'stitch' in m:
 r('''		if combine {
			for i := lo; i < hi; i++ {
				out[i-start] |= bs[i-pos]
			}
		} else {
			copy(out[lo-start:hi-start], bs[lo-pos:hi-pos])
		}''','''		if combine {
			// Contiguous frame bit intervals can overlap the previous
			// frame in their first output byte only. The rest is new.
			out[lo-start] |= bs[lo-pos]
			lo++
		}
		copy(out[lo-start:hi-start], bs[lo-pos:hi-pos])''')

if 'scratch' in m:
 r('''	cache := map[int][]byte{}
	work := int64(wireSize)
	load := func(off, n int)''','''	cache := map[int][]byte{}
	work := int64(wireSize)
	var crossing []byte
	load := func(off, n int)''')
 r('''		result := make([]byte, 0, n)
		for k := first; k <= last; k++ {''','''		if cap(crossing) < n {
			crossing = make([]byte, 0, n)
		} else {
			crossing = crossing[:0]
		}
		for k := first; k <= last; k++ {''')
 r('''			result = append(result, p[x:y]...)
		}
		return result, nil''','''			crossing = append(crossing, p[x:y]...)
		}
		return crossing, nil''')

if 'tables' in m:
 r('''func translateReplayFrameMode(data []byte, f translateFrame, tables []translateSourceBlock, load func(int, int) ([]byte, error), mode byte) ([]byte, error) {
	if f.Start < 0''','''type translatedTablePair struct{ l, d *repDFdecoder }

func translateReplayFrameMode(data []byte, f translateFrame, tables []translateSourceBlock, load func(int, int) ([]byte, error), mode byte) ([]byte, error) {
	return translateReplayFrameTables(data, f, tables, load, mode, nil)
}

func translateReplayFrameTables(data []byte, f translateFrame, tables []translateSourceBlock, load func(int, int) ([]byte, error), mode byte,
	cached map[int]translatedTablePair) ([]byte, error) {
	if f.Start < 0''')
 r('''	type tablePair struct{ l, d *repDFdecoder }
	cached := map[int]tablePair{}
	emit := func(t repDFToken)''','''	if cached == nil {
		cached = map[int]translatedTablePair{}
	}
	emit := func(t repDFToken)''')
 r('''			pair = tablePair{l, d}
			cached[index] = pair''','''			pair = translatedTablePair{l, d}
			cached[index] = pair''')
 r('''	prior := 0
	frames := m.Frames''' if 'geometry' in m else '''	prior := 0
	for _, f := range m.Frames''','''	tables := map[int]translatedTablePair{}
	prior := 0
	frames := m.Frames''' if 'geometry' in m else '''	tables := map[int]translatedTablePair{}
	prior := 0
	for _, f := range m.Frames''')
 r('''		output, err := translateReplayFrameMode(program, f, m.SourceTables, load, p.mode)''','''		output, err := translateReplayFrameTables(program, f, m.SourceTables, load, p.mode, tables)''')

if 'positions' in m:
 r("""type translateCatalog struct {
	positions [][]int""","""type translateCatalog struct {
	// Translation inputs are bounded at 8 MiB compressed: every bit
	// position fits in uint32 and no larger machine word is needed.
	positions [][]uint32""")
 r("""result := translateCatalog{positions: make([][]int, len(s.Blocks))""","""result := translateCatalog{positions: make([][]uint32, len(s.Blocks))""")
 r("""		positions := make([]int, len(b.Tokens)+1)
		for i, token := range b.Tokens {
			positions[i] = pos""","""		positions := make([]uint32, len(b.Tokens)+1)
		for i, token := range b.Tokens {
			positions[i] = uint32(pos)""")
 r("""		positions[len(b.Tokens)] = pos
		result.positions[k] = positions""","""		positions[len(b.Tokens)] = uint32(pos)
		result.positions[k] = positions""")
 r("""		first, ok := slices.BinarySearch(offsets, bit)
		if r.err != nil || !ok || first+count >= len(offsets) || offsets[first+count]-bit != width""","""		first, ok := slices.BinarySearch(offsets, uint32(bit))
		if r.err != nil || !ok || first+count >= len(offsets) || offsets[first+count]-uint32(bit) != uint32(width)""")

if 'cells' in m:
 r("""func detachedDeflateCellKey(tokens []repDFToken) ([32]byte, int) {
	data := make([]byte, 1, 2*len(tokens)+1)
	data[0] = 1""","""func detachedDeflateCellKey(tokens []repDFToken) ([32]byte, int) {
	// Typical decision cells fit on the stack. Larger cells still fall
	// back to ordinary append growth; their byte encoding is unchanged.
	var scratch [1024]byte
	data := scratch[:1]
	if len(tokens) > (len(scratch)-1)/binary.MaxVarintLen32 {
		data = make([]byte, 1, 2*len(tokens)+1)
	}
	data[0] = 1""")

if 'cellwide' in m:
 assert 'cells' in m
 r("""	var scratch [1024]byte
	data := scratch[:1]""","""	var scratch [1 + detachedDeflateCellTokens*binary.MaxVarintLen32]byte
	data := scratch[:1]""")

if 'pair' in m:
 a=s.index('func translateCompileBlockMode(')
 b=s.index('func compileDeflateTranslation(',a)
 old=s[a:b]
 new=old.replace("""	l, d := translateTokenLengths(b)
	var result []byte""","""	dense, sparse, stats := translateCompileOutputs(b, c, source, mask, !relative, relative)
	if relative {
		return sparse, stats
	}
	return dense, stats
}

func translateCompileOutputs(b repDFBlock, c translateCatalog, source *repDFStream, mask uint32, denseMode, relative bool) ([]byte, []byte, translateCompileStats) {
	l, d := translateTokenLengths(b)
	var dense, sparse, correctionEvents []byte""")
 new=new.replace("""		result = binary.AppendUvarint(result, uint64(end-literal)<<1)
		for _, v := range b.Tokens[literal:end] {
			result = binary.AppendUvarint(result, uint64(v))
		}""","""		if denseMode {
			dense = binary.AppendUvarint(dense, uint64(end-literal)<<1)
		}
		if relative {
			sparse = binary.AppendUvarint(sparse, uint64(end-literal)<<1)
		}
		for _, v := range b.Tokens[literal:end] {
			if denseMode { dense = binary.AppendUvarint(dense, uint64(v)) }
			if relative { sparse = binary.AppendUvarint(sparse, uint64(v)) }
		}""")
 new=new.replace("""		result = binary.AppendUvarint(result, uint64(best)<<1|1)
		result = binary.AppendUvarint(result, uint64(at.block-1))
		sourcePos := c.positions[at.block-1]
		begin, end := sourcePos[at.token], sourcePos[at.token+best]
		result = binary.AppendUvarint(result, uint64(begin))
		result = binary.AppendUvarint(result, uint64(end-begin))
		matches.Matched += int64(best)
		var correctionEvents []byte""","""		var common [4*binary.MaxVarintLen64]byte
		h := binary.AppendUvarint(common[:0], uint64(best)<<1|1)
		h = binary.AppendUvarint(h, uint64(at.block-1))
		sourcePos := c.positions[at.block-1]
		begin, end := sourcePos[at.token], sourcePos[at.token+best]
		h = binary.AppendUvarint(h, uint64(begin))
		h = binary.AppendUvarint(h, uint64(end-begin))
		if denseMode { dense = append(dense, h...) }
		if relative { sparse = append(sparse, h...) }
		matches.Matched += int64(best)
		correctionEvents = correctionEvents[:0]""")
 new=new.replace("""				if !relative {
					result = binary.AppendUvarint(result, uint64(diff))
				} else if diff == 0 {
					gap++
				} else {
					tgt, src := b.Tokens[i+j], source.Blocks[at.block-1].Tokens[at.token+j]
					delta := tgt.Distance() - src.Distance()
					correctionEvents = binary.AppendUvarint(correctionEvents, uint64(gap))
					correctionEvents = binary.AppendVarint(correctionEvents, int64(delta-prior))
					gap, prior = 0, delta
					events++
				}""","""				if denseMode { dense = binary.AppendUvarint(dense, uint64(diff)) }
				if relative {
					if diff == 0 {
						gap++
					} else {
						tgt, src := b.Tokens[i+j], source.Blocks[at.block-1].Tokens[at.token+j]
						delta := tgt.Distance() - src.Distance()
						correctionEvents = binary.AppendUvarint(correctionEvents, uint64(gap))
						correctionEvents = binary.AppendVarint(correctionEvents, int64(delta-prior))
						gap, prior = 0, delta
						events++
					}
				}""")
 new=new.replace("""			result = binary.AppendUvarint(result, uint64(events))
			result = append(result, correctionEvents...)""","""			sparse = binary.AppendUvarint(sparse, uint64(events))
			sparse = append(sparse, correctionEvents...)""")
 new=new.replace("return result, matches","return dense, sparse, matches")
 assert old != new and 'result' not in new
 s=s[:a]+new+s[b:]
 r("""			r, work := translateCompileBlock(block, c, source, mask)
			if encoding == translateRelativeMode {
				sparse, _ := translateCompileBlockMode(block, c, source, mask, true)
				sparse = append([]byte{1}, sparse...)""","""			var r []byte
			var work translateCompileStats
			if encoding == translateRelativeMode {
				var sparse []byte
				r, sparse, work = translateCompileOutputs(block, c, source, mask, true, true)
				sparse = append([]byte{1}, sparse...)""")
 r("""					r = sparse
				}
			}
			stats.Tokens += work.Tokens""","""					r = sparse
				}
			} else {
				r, work = translateCompileBlock(block, c, source, mask)
			}
			stats.Tokens += work.Tokens""")

Path(sys.argv[2]).write_text(s)
