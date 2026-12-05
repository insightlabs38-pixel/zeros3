from pathlib import Path
import sys

s=Path(sys.argv[1]).read_text()
def r(old,new):
 global s
 assert s.count(old)==1,(s.count(old),old)
 s=s.replace(old,new)

modes=sys.argv[3].split(',')
if 'ring' in modes:
 r('\tghostQ      []winKey\n','\tghostQ      []winKey\n\tghostHead   int\n')
 r('''\tif len(sh.ghostQ) >= winGhost {
		delete(sh.ghost, sh.ghostQ[0])
		sh.ghostQ = sh.ghostQ[1:]
	}
	sh.ghost[k] = struct{}{}
	sh.ghostQ = append(sh.ghostQ, k)''','''	if len(sh.ghostQ) == winGhost {
		delete(sh.ghost, sh.ghostQ[sh.ghostHead])
		sh.ghostQ[sh.ghostHead] = k
		sh.ghostHead = (sh.ghostHead + 1) % winGhost
	} else {
		sh.ghostQ = append(sh.ghostQ, k)
	}
	sh.ghost[k] = struct{}{}''')

if 'fuse' in modes:
 r('''	if len(sh.ghostQ)''','''	return c.rememberGhost(sh, k)
}

func (c *winCache) rememberGhost(sh *winShard, k winKey) bool {
	if len(sh.ghostQ)''')
 r('''func (c *winCache) get(k winKey, fill func() ([]byte, error)) ([]byte, error) {
	sh := c.shard(k)
	sh.mu.Lock()
	if el, ok := sh.ents[k]; ok {''','''func (c *winCache) get(k winKey, fill func() ([]byte, error)) ([]byte, error) {
	b, err, _ := c.getIf(k, false, fill)
	return b, err
}

// getIf combines the ghost check and entry lookup when no earlier direct
// output remains to be flushed. A bad resident entry always triggers repair.
func (c *winCache) getIf(k winKey, probation bool, fill func() ([]byte, error)) ([]byte, error, bool) {
	sh := c.shard(k)
	sh.mu.Lock()
	if el, ok := sh.ents[k]; ok {''')
 a=s.index('func (c *winCache) getIf');b=s.index('// insert adds a window',a)
 old=s[a:b]
 modified=(old.replace('sh.remove(el)','sh.remove(el)\n\t\t\tprobation = false',1)
   .replace('return e.data, nil','return e.data, nil, true')
   .replace('return f.data, f.err','return f.data, f.err, true')
   .replace('\tf := &winFlight{done:', '''	if probation {
		if _, ok := sh.ghost[k]; !ok {
			c.rememberGhost(sh, k)
			sh.mu.Unlock()
			return nil, nil, false
		}
	}
	f := &winFlight{done:'''))
 s=s[:a]+modified+s[b:]
 a=s.index('\t\t\tif !c.want(winKey{call.ID, k})');b=s.index('\n\t\t\t\tproduce, err := repRangeReader(call, lo, hi-lo)',a)
 s=s[:a]+'''			key := winKey{call.ID, k}
			if direct >= 0 {
				if !c.want(key) {
					continue
				}
				if err := flush(lo); err != nil {
					return err
				}
				data, err, _ := c.getIf(key, false, fillWin(call, lo, hi, k))
				if err != nil {
					return err
				}
				a, b := max(off, lo)-lo, min(end, hi)-lo
				if _, err := w.Write(data[a:b]); err != nil {
					return err
				}
				continue
			}
			data, err, served := c.getIf(key, true, fillWin(call, lo, hi, k))
			if !served {
				direct = max(off, lo)
				continue
			}
			if err != nil {
				return err
			}
			a, b := max(off, lo)-lo, min(end, hi)-lo
			if _, err := w.Write(data[a:b]); err != nil {
				return err
			}
		}
		return flush(end)
	}
}

func fillWin(call *repCall, lo, hi, k int64) func() ([]byte, error) {
	return func() ([]byte, error) {'''+s[b:]
 # End the extracted filler before the next representation declaration.
 r('''				return b.Bytes(), nil
			})
			if err != nil {
				return err
			}
			a, b := max(off, lo)-lo, min(end, hi)-lo
			if _, err := w.Write(data[a:b]); err != nil {
				return err
			}
		}
		return flush(end)
	}
}''','''				return b.Bytes(), nil
	}
}''')

if 'crc' in modes:
 a=s.index('func (c *winCache) getIf' if 'fuse' in modes else 'func (c *winCache) get(')
 b=s.index('// insert adds a window',a)
 frag=s[a:b]
 i=frag.index('\tif el, ok := sh.ents[k]; ok {');j=frag.index('\tif f, ok := sh.flights[k]; ok {',i)
 good='return e.data, nil, true' if 'fuse' in modes else 'return e.data, nil'
 force='\t\t\tprobation = false\n' if 'fuse' in modes else ''
 frag=frag[:i]+'''	// The bytes were handed off as immutable by fill. A removed entry
	// remains alive while this reader holds the pointer, and is checked.
	for {
		el := sh.ents[k]
		if el == nil {
			break
		}
		e := el.Value.(*winEnt)
		sh.touch(el)
		snapshot := sh.ents[k] // promotion can replace the original list node
		sh.mu.Unlock()
		if crc32.Checksum(e.data, castagnoliTable) == e.crc {
			c.st.hits.Add(1)
			'''+good+'''
		}
		sh.mu.Lock()
		if sh.ents[k] == snapshot {
			c.st.corrupt.Add(1)
			sh.remove(snapshot)
'''+force+'''			break
		}
	}
'''+frag[j:]
 s=s[:a]+frag+s[b:]

if 'crcvalidate' in modes:
 a=s.index('func (c *winCache) getIf' if 'fuse' in modes else 'func (c *winCache) get(')
 b=s.index('// insert adds a window',a)
 frag=s[a:b]
 i=frag.index('\tif el, ok := sh.ents[k]; ok {');j=frag.index('\tif f, ok := sh.flights[k]; ok {',i)
 good='return e.data, nil, true' if 'fuse' in modes else 'return e.data, nil'
 force='\t\t\tprobation = false\n' if 'fuse' in modes else ''
 frag=frag[:i]+"""	// Integrity is checked even if the entry was evicted in the meantime.
	// Do not touch recency based on an unverified snapshot.
	for {
		el := sh.ents[k]
		if el == nil { break }
		e := el.Value.(*winEnt)
		front := e.protected && sh.prot.Front() == el
		sh.mu.Unlock()
		if crc32.Checksum(e.data, castagnoliTable) == e.crc {
			if !front {
				sh.mu.Lock()
				if cur := sh.ents[k]; cur != nil && cur.Value.(*winEnt) == e {
					sh.touch(cur)
				}
				sh.mu.Unlock()
			}
			c.st.hits.Add(1)
			"""+good+"""
		}
		sh.mu.Lock()
		if cur := sh.ents[k]; cur != nil && cur.Value.(*winEnt) == e {
			c.st.corrupt.Add(1)
			sh.remove(cur)
"""+force+"""			break
		}
	}
"""+frag[j:]
 s=s[:a]+frag+s[b:]

if 'fillcrc' in modes:
 r('''	sh.mu.Lock()
	delete(sh.flights, k)
	if f.err == nil {
		c.st.evict.Add(sh.insert(k, f.data, c.budget/winShards))
	}''','''	shardBudget := c.budget / winShards
	retain := f.err == nil && int64(len(f.data)) <= shardBudget/2
	var crc uint32
	if retain {
		crc = crc32.Checksum(f.data, castagnoliTable)
	}
	sh.mu.Lock()
	delete(sh.flights, k)
	if retain {
		c.st.evict.Add(sh.insert(k, f.data, shardBudget, crc))
	}''')
 r('''func (sh *winShard) insert(k winKey, data []byte, budget int64) (evicted int64) {
	if int64(len(data)) > budget/2 {
		return 0
	}
	e := &winEnt{key: k, data: data, crc: crc32.Checksum(data, castagnoliTable)}''','''func (sh *winShard) insert(k winKey, data []byte, budget int64, crc uint32) (evicted int64) {
	e := &winEnt{key: k, data: data, crc: crc}''')

if 'match' in modes:
 r('''	for at+8 <= n && gf2Word(base, bit+8*at) == binary.LittleEndian.Uint64(target[at:]) {
		at += 8
	}''','''	for at+8 <= n {
		xor := gf2Word(base, bit+8*at) ^ binary.LittleEndian.Uint64(target[at:])
		if xor != 0 {
			return at + bits.TrailingZeros64(xor)/8
		}
		at += 8
	}''')
if 'seed' in modes:
 r('''		for shift := 0; shift < cfg.alignments; shift++ {
			bit := start*8 + shift
			key := gf2Word(base, bit)''','''		word := binary.LittleEndian.Uint64(base[start:])
		next := uint64(base[start+8])
		for shift := 0; shift < cfg.alignments; shift++ {
			bit := start*8 + shift
			key := word>>shift | next<<(64-shift)''')
if 'hint' in modes:
 r('''	slots := len(base) * cfg.alignments / cfg.stride
	index := make(gf2Index, slots)
	gf2IndexSourceRange(index, base, 0, len(base), cfg)''','''	slots := len(base) * cfg.alignments / cfg.stride
	// Sample stripes rather than assuming that repetitive input is unique.
	// The estimate only sizes the map; every position is still indexed.
	if slots > 32768 {
		const probe = 128
		n := len(base)-9
		keys := make(map[uint64]struct{}, probe*cfg.alignments)
		stripes := 8
		for j:=0; j<stripes; j++ {
			off := (j*n/(stripes-1))/cfg.stride*cfg.stride
			for i:=0; i<probe/stripes; i++ {
				pos := off+i*cfg.stride
				if pos>n { pos=off-i*cfg.stride }
				if pos<0 { continue }
				for shift:=0;shift<cfg.alignments;shift++ {
					keys[gf2Word(base,pos*8+shift)]=struct{}{}
				}
			}
		}
		if len(keys)*2 < probe*cfg.alignments {
			slots = max(32768, int(int64(slots)*int64(len(keys))*2/int64(probe*cfg.alignments)))
		}
	}
	index := make(gf2Index, slots)
	gf2IndexSourceRange(index, base, 0, len(base), cfg)''')
if 'cardinal' in modes:
 r("""	slots := len(base) * cfg.alignments / cfg.stride
	index := make(gf2Index, slots)""","""	slots := len(base) * cfg.alignments / cfg.stride
	if slots >= 128<<10 {
		slots = gf2CardinalityHint(base, cfg, slots)
	}
	index := make(gf2Index, slots)""")
 r("""func gf2IndexSourceRange(index gf2Index, base []byte, lo, hi int, cfg gf2MatchConfig) {""","""// Estimate pending distinct seeds by hashing every seed before sizing the
// large map. A sampled key contributes once, no matter how often it occurs.
// This only affects the capacity hint; the real index evaluates all seeds.
func gf2CardinalityHint(base []byte, cfg gf2MatchConfig, slots int) int {
	const scale = 1024
	sample := make(map[uint64]struct{}, slots/scale)
	for start:=0; start+8<len(base); start+=cfg.stride {
		word := binary.LittleEndian.Uint64(base[start:])
		next := uint64(base[start+8])
		for phase:=0; phase<cfg.alignments; phase++ {
			key := word>>phase | next<<(64-phase)
			mixed := (key ^ (key>>30)) * 0xbf58476d1ce4e5b9
			mixed = (mixed ^ (mixed>>27)) * 0x94d049bb133111eb
			if (mixed ^ (mixed>>31)) >> (64-10) == 0 {
				sample[key]=struct{}{}
			}
		}
	}
	seen:=len(sample)
	return min(slots,max(32768,(seen+max(16,seen/8))*scale))
}

func gf2IndexSourceRange(index gf2Index, base []byte, lo, hi int, cfg gf2MatchConfig) {""")
if 'shift' in modes:
 r('''		for i := range length {
			out = append(out, source[i]>>shift|source[i+1]<<(8-shift))
		}''','''		for length >= 8 {
			x := binary.LittleEndian.Uint64(source) >> shift
			x |= uint64(source[8]) << (64-shift)
			out = binary.LittleEndian.AppendUint64(out, x)
			source = source[8:]
			length -= 8
		}
		for i := range length {
			out = append(out, source[i]>>shift|source[i+1]<<(8-shift))
		}''')

if 'range' in modes:
 r("""	sourceSize := p.sourceEnd[sourceCount-1]
	cache := make([][]byte, sourceCount)
	load := func(at, need int) ([]byte, error) {
		i := sort.SearchInts(p.sourceEnd, at+1)
		var joined []byte""","""	sourceSize := p.sourceEnd[sourceCount-1]
	var cache [][]byte
	var sparse map[int][]byte
	if sourceCount >= 128 && n <= 2*bitPatchFrameSize {
		sparse = make(map[int][]byte)
	} else {
		cache = make([][]byte, sourceCount)
	}
	// Only the current COPY owns the assembled source span. Reuse across
	// COPY commands, never across independent reads or retained outputs.
	var joined []byte
	load := func(at, need int) ([]byte, error) {
		i := sort.SearchInts(p.sourceEnd, at+1)
		joined = joined[:0]""")
 r("""			data := cache[i]
			if data == nil {""","""			var data []byte
			if cache == nil {
				data = sparse[i]
			} else {
				data = cache[i]
			}
			if data == nil {""")
 r("""				cache[i] = loaded
				data = loaded""","""				if cache == nil {
					sparse[i] = loaded
					if len(sparse) >= sourceCount/8 {
						cache = make([][]byte, sourceCount)
						for j, b := range sparse { cache[j] = b }
						sparse = nil
					}
				} else {
					cache[i] = loaded
				}
				data = loaded""")
 r("""	if off < 0 || n < 0 || off > c.Rep.Size || n > c.Rep.Size-off {
		return errBitPatch
	}
	sourceCount""","""	if off < 0 || n < 0 || off > c.Rep.Size || n > c.Rep.Size-off {
		return errBitPatch
	}
	if n == 0 { return nil }
	sourceCount""")
 r("""	hashes := c.Rep.Recipe[len(c.Rep.Recipe)-p.frames*sha256.Size:]
	for position""","""	hashes := c.Rep.Recipe[len(c.Rep.Recipe)-p.frames*sha256.Size:]
	var frameScratch []byte
	for position""")
 r("""		raw, err := bitPatchApplyFrame(program, full, sourceSize, load)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(raw)""","""		raw, err := bitPatchApplyFrameInto(program, full, sourceSize, load, frameScratch)
		if err != nil {
			return err
		}
		if program[0] != 0 { frameScratch = raw[:0] }
		sum := sha256.Sum256(raw)""")
 r("""func bitPatchApplyFrame(program []byte, size, baseSize int, load func(int, int) ([]byte, error)) ([]byte, error) {
	if len(program)""","""func bitPatchApplyFrame(program []byte, size, baseSize int, load func(int, int) ([]byte, error)) ([]byte, error) {
	return bitPatchApplyFrameInto(program, size, baseSize, load, nil)
}

func bitPatchApplyFrameInto(program []byte, size, baseSize int, load func(int, int) ([]byte, error), out []byte) ([]byte, error) {
	if len(program)""")
 r("""	out := make([]byte, 0, size)
	program = program[1:]""","""	if cap(out) < size {
		out = make([]byte, 0, size)
	} else {
		out = out[:0]
	}
	program = program[1:]""")

Path(sys.argv[2]).write_text(s)
