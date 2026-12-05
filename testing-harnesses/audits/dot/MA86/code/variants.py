from pathlib import Path
s=Path('tmp/control/zeros3.go').read_text()
def patch(src,a,b,change):
    i=src.index(a)
    j=src.index(b,i+len(a))
    return src[:i]+change(src[i:j])+src[j:]

def range_walk(f):
    a=f.index('\t// physical offsets')
    b=f.index('\tcur := ',a)
    f=f[:a]+'''	// Keep only the current physical offset and logical record prefix. A
	// tail-only request never visits the block descriptors again.
	first := 0
	var pos, r0 int64
	if off >= dataEnd {
		first, pos = len(rec.Blocks), dataEnd
	} else {
		for first < len(rec.Blocks) {
			b := &rec.Blocks[first]
			next := pos + int64(b.CSize) + repSStrailerLen
			if next > off {
				break
			}
			pos = next
			if rec.Form != repSSFormBlocks {
				r0 += int64(b.Entries)
			}
			first++
		}
	}
'''+f[b:]
    a=f.index('\t\tvar r0 int64')
    b=f.index('\t\t// locate the group',a)
    f=f[:a]+f[b:]
    f=f.replace('\tpos := starts[first]\n','')
    return f
ranges=patch(s,'func repSSDecodeRange(', '// Port source: zeros3-z3/sstz3/doc.go',range_walk)

def avoid_plain_copy(f):
    f=f.replace('''		case repSSCompNone:
			payload.Write(raw)''','''		case repSSCompNone:
			rawEnd := int64(len(raw))
			if uint64(rawEnd) != bl.CSize {
				return st, repSScorrupt("block %d rebuilt to %d bytes, recipe says %d", bi, rawEnd, bl.CSize)
			}
			span := rawEnd + repSStrailerLen
			lo, hi := max(off, pos)-pos, min(end, pos+span)-pos
			if a, b := lo, min(hi, rawEnd); a < b {
				if err := repSSWriteExact(w, raw[a:b]); err != nil {
					return st, err
				}
			}
			if a, b := max(lo, rawEnd)-rawEnd, hi-rawEnd; a < b {
				if err := repSSWriteExact(w, bl.Trailer[a:b]); err != nil {
					return st, err
				}
			}
			written += max(0, hi-lo)
			pos += span
			lastBlock = bi
			continue''')
    f=f.replace('if _, err := w.Write(b[lo:hi]); err != nil {','if err := repSSWriteExact(w, b[lo:hi]); err != nil {')
    f=f.replace('if _, err := w.Write(t[lo : end-dataEnd]); err != nil {','if err := repSSWriteExact(w, t[lo:end-dataEnd]); err != nil {')
    return f+'''func repSSWriteExact(w io.Writer, p []byte) error {
	n, err := w.Write(p)
	if err == nil && n != len(p) {
		return io.ErrShortWrite
	}
	return err
}

'''
direct=patch(ranges,'func repSSDecodeRange(', '// Port source: zeros3-z3/sstz3/doc.go',avoid_plain_copy)

def restart_walk(f):
    a=f.index('\trestarts := ')
    b=f.index('\tvar key []byte',a)
    f=f[:a]+'''	restartCount := int(nr)
	var prevRestart uint32
	for i := 0; i < restartCount; i++ {
		offset := binary.LittleEndian.Uint32(b[payload+4*i:])
		if int64(offset) > int64(payload) || (i > 0 && offset <= prevRestart) || (i == 0 && offset != 0) {
			return nil, repSScorrupt("restart %d offset %d (payload %d)", i, offset, payload)
		}
		prevRestart = offset
	}
'''+f[b:]
    f=f.replace('pos, ri := 0, 0','pos, ri, nextRestart := 0, 0, 0',1)
    f=f.replace('ri < len(restarts) && int(restarts[ri]) == pos','ri < restartCount && nextRestart == pos')
    f=f.replace('ri < len(restarts) && int(restarts[ri]) < pos','ri < restartCount && nextRestart < pos')
    f=f.replace('''			ri++
''','''			ri++
			if ri < restartCount {
				nextRestart = int(binary.LittleEndian.Uint32(b[payload+4*ri:]))
			}
''',1)
    return f.replace('len(restarts)','restartCount')
walker=patch(s,'func repSSWalkBlock(', 'func (l *repSSLayout) derivesFrom(',restart_walk)
def prefix(f):
    return '''func repSScommonPrefix(a, b []byte) int {
	n := min(len(a), len(b))
	i := 0
	for ; i+8 <= n; i += 8 {
		diff := binary.LittleEndian.Uint64(a[i:]) ^ binary.LittleEndian.Uint64(b[i:])
		if diff != 0 {
			return i + bits.TrailingZeros64(diff)/8
		}
	}
	for i < n && a[i] == b[i] {
		i++
	}
	return i
}

'''
walker=patch(walker,'func repSScommonPrefix(', '// Port source: zeros3-z3/sstz3/block.go',prefix)

def zstd_once(f):
    old='''		} else {
			dec, cmds, err = repSSDecodeBlock(rb, lim)
		}'''
    new='''		} else if rb.Comp() == repSSCompZstd {
			// The analysis already returns the verified decoded block and its
			// exact recipe; do not independently analyze the same bytes again.
			dec, bl.Zstd, err = repSSanalyzeZstdBlock(rb.Payload, lim)
		} else {
			dec, cmds, err = repSSDecodeBlock(rb, lim)
		}'''
    assert old in f
    f=f.replace(old,new,1)
    a=f.index('\t\tif rb.Comp() == repSSCompZstd')
    b=f.index('\t\tif rb.Comp() == repSSCompSnappy',a)
    return f[:a]+f[b:]
zstd=patch(s,'func repSSEncode(', 'func repSSrestartInterval(',zstd_once)
for v,x in [('seek',ranges),('range',direct),('walker',walker),('zstd',zstd)]:
    p=Path('tmp',v,'zeros3.go');p.parent.mkdir(parents=True,exist_ok=True);p.write_text(x)

def cache_geometry(f):
    f=f.replace('''	logical := opt.Form != repSSFormBlocks
	if logical {
		ri, err := repSSrestartInterval(r, size, t, lim)''','''	logical := opt.Form != repSSFormBlocks
	var pre []repSSRestartCached
	if logical {
		var ri int
		ri, pre, err = repSSprepareRestart(r, size, t, lim)''',1)
    a=f.index('\tfor _, h := range t.Blocks {')
    b=f.index('\t\tif err != nil {\n\t\t\treturn nil, repSSSizes{}, st, err\n\t\t}\n\t\tst.Blocks++',a)
    f=f[:a]+'''	for i, h := range t.Blocks {
		var old repSSRestartCached
		if i < len(pre) {
			old, pre[i] = pre[i], repSSRestartCached{}
		}
		rb := old.block
		if rb == nil {
			rb, err = repSSReadBlock(r, size, h, t.Footer.Checksum, true, lim)
			if err != nil {
				return nil, repSSSizes{}, st, err
			}
		}
		var dec []byte
		var cmds []repSNCmd
		bl := repSSBlockRec{CSize: h.Size, Trailer: rb.Trailer}
		if rb.Comp() == repSSCompLZ4 || rb.Comp() == repSSCompLZ4HC {
			// Producer profiling still runs in table order on every LZ4 block.
			dec, bl.LZ4, err = repSSanalyzeLZ4Block(rb.Payload, lim, lz4an)
			if err == nil {
				st.LZ4Kinds[repSSlz4Kind(bl.LZ4)]++
			}
		} else if old.block != nil {
			dec, cmds, bl.Zstd = old.plain, old.cmds, old.zstd
		} else if rb.Comp() == repSSCompZstd {
			dec, bl.Zstd, err = repSSanalyzeZstdBlock(rb.Payload, lim)
		} else {
			dec, cmds, err = repSSDecodeBlock(rb, lim)
		}
'''+f[b:]
    return f
cached=patch(zstd,'func repSSEncode(', 'func repSSrestartInterval(',cache_geometry)
k=cached.index('func repSSrestartInterval(')
cached=cached[:k]+'''// A short-lived, explicitly bounded prefix reuses the exact, already checked
// bytes within this encoder invocation. No cache crosses a source, proof or
// publication boundary.
type repSSRestartCached struct {
	block *repSSRawBlock
	plain, zstd []byte
	cmds []repSNCmd
}

func repSSprepareRestart(r io.ReaderAt, size int64, t *repSSTable, lim repSSLimits) (int, []repSSRestartCached, error) {
	const limit = 4 << 20
	var out []repSSRestartCached
	var bytes int64
	save := true
	for _, h := range t.Blocks {
		// This replaces the format probe plus its immediate reread when
		// cached. CRC verification is performed on the retained bytes.
		rb, err := repSSReadBlock(r, size, h, t.Footer.Checksum, save, lim)
		if err != nil {
			return 0, nil, err
		}
		item := repSSRestartCached{block:rb}
		if rb.Comp() == repSSCompZstd && save {
			item.plain, item.zstd, err = repSSanalyzeZstdBlock(rb.Payload, lim)
		} else {
			item.plain, item.cmds, err = repSSDecodeBlock(rb, lim)
		}
		if err != nil {
			return 0, nil, err
		}
		lay, err := repSSWalkBlock(item.plain, lim, nil)
		if err != nil {
			return 0, nil, err
		}
		// Zstd/DEFLATE command state does not escape; Snappy command
		// records are conservatively charged at 64 bytes each.
		cost := int64(cap(rb.Payload)) + int64(cap(item.plain)) +
			int64(cap(item.zstd)) + int64(cap(item.cmds))*64 + 256
		save = save && cost <= limit-bytes
		if save {
			out = append(out, item)
			bytes += cost
		}
		if len(lay.RestartIdx) >= 2 {
			return lay.RestartIdx[1]-lay.RestartIdx[0], out, nil
		}
	}
	return 16, out, nil
}

'''+cached[k:]
p=Path('tmp/cache/zeros3.go');p.parent.mkdir(parents=True,exist_ok=True);p.write_text(cached)

def parse_once(f):
    a=f.index('\tvar st repSSRangeStats')
    b=f.index('\tif off < 0',a)
    return f[:a]+'''	rec, err := repSSParseRecipe(recipe, lim)
	if err != nil {
		return repSSRangeStats{}, err
	}
	return repSSDecodeParsed(w, rec, get, off, n, lim)
}

func repSSDecodeParsed(w io.Writer, rec *repSSRecipe, get repSSGetter, off, n int64, lim repSSLimits) (repSSRangeStats, error) {
	var st repSSRangeStats
	lim = lim.norm()
'''+f[b:]
parse=patch(s,'func repSSDecodeRange(', '// Port source: zeros3-z3/sstz3/doc.go',parse_once)

def bridge(f):
    f=f.replace('func repSCsstRecipe(c *repCall) ([]byte, error)', 'func repSCsstRecipe(c *repCall) (*repSSRecipe, error)',1)
    f=f.replace('''	rec := append([]byte(nil), c.Rep.Recipe...)''','''	rec := make([]byte, 0, len(c.Rep.Recipe)+32*len(c.Rep.Members))
	rec = append(rec, c.Rep.Recipe...)''',1)
    f=f.replace('return rec, nil','return parsed, nil',1)
    f=f.replace('return repSSDecode(c.W, rec, func(id repSSID) ([]byte, error) { return c.structuredGet(id) }, repStructuredSSTLimits())','''	_, err = repSSDecodeParsed(c.W, rec, func(id repSSID) ([]byte, error) { return c.structuredGet(id) }, 0, -1, repStructuredSSTLimits())
	return err''',1)
    f=f.replace('repSSDecodeRange(&out, rec,','repSSDecodeParsed(&out, rec,',1)
    return f
parse=patch(parse,'func repSCsstRecipe(', '// Structured policy bounds',bridge)
p=Path('tmp/parse/zeros3.go');p.parent.mkdir(parents=True,exist_ok=True);p.write_text(parse)

# Read-only feature report experiment: bounded facts from the same freshly
# digest-verified reachability walk; never share these with publication proof.
src=s.replace('''	scoped map[[32]byte]bool
}''','''	scoped map[[32]byte]bool
	observeVerified func([32]byte, *repObject)
}''',1)
a=src.index('func (e *repEnv) walk(')
b=src.index('// ---- native catalog',a)
x=src[a:b]
x=x.replace('''	r.Height[id] = height
	return nil''','''	r.Height[id] = height
	if r.observeVerified != nil {
		r.observeVerified(id, rep)
	}
	return nil''',1)
src=src[:a]+x+src[b:]
a=src.index('func (e *repEnv) walkSplice(')
b=src.index('// ---- construction',a)
x=src[a:b].replace('Height: map[[32]byte]int{}}','Height: map[[32]byte]int{}, observeVerified: r.observeVerified}',1)
src=src[:a]+x+src[b:]
a=src.index('func (s *Store) repRootReplay(')
b=src.index('// repFloorOf ',a)
mid=src[a:b]
body0=mid.index('\t\tif len(obj.Recipe)')
body1=mid.rindex('\n\t}\n\treturn need, nil')
body=mid[body0:body1].replace('id == r.Rep','id == root')
for ln in body.splitlines():
    if ln.startswith('\t'):pass
body='\n'.join(l[1:] if l.startswith('\t') else l for l in body.splitlines())
report=mid[:mid.index('\treach, err :=')]
report+='''	return env.replayNeeds(r.Rep)
}

func (env *repEnv) replayNeeds(root [32]byte) (need repReplayNeeds, err error) {
	type replayFact struct {
		need repReplayNeeds
		err error
	}
	facts := make(map[[32]byte]replayFact)
	reach := &repReach{Role: map[[32]byte]repDepRole{}, Height: map[[32]byte]int{}}
	reach.observeVerified = func(id [32]byte, obj *repObject) {
		if len(facts) >= 16384 {
			return
		}
		if _, exists := facts[id]; !exists {
			n, err := env.replayFactsFor(root, id, obj)
			facts[id] = replayFact{n, err}
		}
	}
	if err := env.reachInto(reach, [][32]byte{root}); err != nil {
		return need, err
	}
	need.canon = len(reach.Bodies) > 0
	for id, role := range reach.Role {
		if role != repDepRep {
			continue
		}
		f, hit := facts[id]
		if !hit {
			obj, err := env.loadRep(id)
			if err != nil {
				return need, err
			}
			f.need, f.err = env.replayFactsFor(root, id, obj)
		}
		if f.err != nil {
			return need, f.err
		}
		n := f.need
		need.hard = need.hard || n.hard
		need.stream = need.stream || n.stream
		need.codec = need.codec || n.codec
		need.seek = need.seek || n.seek
		need.reach = need.reach || n.reach
		need.canon = need.canon || n.canon
		need.exe = need.exe || n.exe
		need.splice = need.splice || n.splice
		need.bitPatch = need.bitPatch || n.bitPatch
		need.translate = need.translate || n.translate
		need.translateRelative = need.translateRelative || n.translateRelative
	}
	return need, nil
}

func (env *repEnv) replayFactsFor(root, id [32]byte, obj *repObject) (need repReplayNeeds, err error) {
'''+body+'''
	return need, nil
}

'''
src=src[:a]+report+src[b:]
p=Path('tmp/facts/zeros3.go');p.parent.mkdir(parents=True,exist_ok=True);p.write_text(src)
