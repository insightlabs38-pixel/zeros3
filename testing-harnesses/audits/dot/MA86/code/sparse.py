from pathlib import Path
src=Path('tmp/control/zeros3.go').read_text()

def scope(s,a,b,fn):
    i=s.index(a);j=s.index(b,i+len(a))
    return s[:i]+fn(s[i:j])+s[j:]

# No window, table geometry, frame bound or acceptance changes. This is
# an allocation hint supplied only by exact SST blocks with known plaintext size.
a=src.index('type repZSLimits struct {')
b=src.index('\n}',a)
src=src[:b]+'''\n\tshortFrameHint int64 // allocation hint only; not a syntax, byte or window limit'''+src[b:]

def history(s):
    s=s.replace('total  int64 // bytes of the frame decoded before the current block','total  int64 // bytes of the frame decoded before the current block\n\thint int64')
    old='''	nb := make([]byte, keep, need+min(h.window, 16<<20)+4*repZSmaxBlock)'''
    new='''	capacity := need + min(h.window, 16<<20) + 4*repZSmaxBlock
	if h.hint > 0 {
		if need <= h.hint+repZSmaxBlock {
			capacity = max(need, h.hint)
		} else {
			h.hint = 0 // a wrong hint restores the ordinary growth policy
		}
	}
	nb := make([]byte, keep, capacity)'''
    assert old in s
    return s.replace(old,new,1)
src=scope(src,'type repZShistory struct {','func (h *repZShistory) exec(',history)

def model(s):
    s=s.replace('head   []uint32 // hash -> position+1 (frame-relative, wraps at 2^32)','head   []uint32 // hash -> position+1 (frame-relative, wraps at 2^32)\n\tsmallHeads map[uint32]uint32')
    s=s.replace('''	if window <= 0 || window > repZSmodelMaxWindow {''','''	return repZSnewMatchModelHint(window, 0)
}

func repZSshortFrameHint(window, hint int64) int64 {
	if hint > 0 && hint <= 64<<10 && window >= 256<<10 && window >= 4*hint {
		return hint
	}
	return 0
}

func repZSnewMatchModelHint(window, hint int64) *repZSmatchModel {
	if window <= 0 || window > repZSmodelMaxWindow {''',1)
    s=s.replace('''	return &repZSmatchModel{window: window, hbits: hb, head: make([]uint32, 1<<hb), prev: make([]uint32, size), mask: size - 1, lo: math.MaxInt64}''','''	m := &repZSmatchModel{window: window, hbits: hb, mask: size - 1, lo: math.MaxInt64}
	if hint := repZSshortFrameHint(window, hint); hint > 0 {
		m.smallHeads = make(map[uint32]uint32, min(hint, 8192))
		m.prev = make([]uint32, hint)
	} else {
		m.head = make([]uint32, 1<<hb)
		m.prev = make([]uint32, size)
	}
	return m''',1)
    n=s.index('// Port source: zeros3-z3/zstdz3/model.go\nfunc (m *repZSmatchModel) hash')
    s=s[:n]+'''// materialize keeps the old bucket numbers and predecessor ring slots
// exactly. A short hint never limits a valid sequence of positions.
func (m *repZSmatchModel) materialize() {
	m.head = make([]uint32, 1<<m.hbits)
	for k,v := range m.smallHeads {
		m.head[k] = v
	}
	m.smallHeads = nil
	prev := make([]uint32, int(m.mask)+1)
	copy(prev,m.prev)
	m.prev = prev
}

'''+s[n:]
    old='''	for ; m.ins < limit; m.ins++ {
		i := m.ins - v.base'''
    new='''	for m.smallHeads != nil && m.ins < limit {
		slot := uint32(m.ins)&m.mask
		if slot >= uint32(len(m.prev)) {
			m.materialize()
			break
		}
		h := m.hash(v.buf[m.ins-v.base:])
		m.prev[slot] = m.smallHeads[h]
		m.smallHeads[h] = uint32(m.ins)+1
		m.ins++
	}
	for ; m.ins < limit; m.ins++ {
		i := m.ins - v.base'''
    assert old in s
    s=s.replace(old,new,1)
    s=s.replace('''	p := m.head[m.hash(cur)]''','''	h := m.hash(cur)
	var p uint32
	if m.smallHeads != nil {
		p = m.smallHeads[h]
	} else {
		p = m.head[h]
	}''',1)
    return s
src=scope(src,'type repZSmatchModel struct {','func repZSlce(',model)
def parse(f):
    f=f.replace('p.hist.window = fh.window','p.hist.window = fh.window\n\tp.hist.hint = repZSshortFrameHint(fh.window, p.lim.shortFrameHint)',1)
    return f
src=scope(src,'func (p *repZSparser) frame(', 'func (p *repZSparser) encodeUnit(',parse)
src=src.replace('p.model = repZSnewMatchModel(p.window)','p.model = repZSnewMatchModelHint(p.window, p.lim.shortFrameHint)',1)

def replay(f):
    f=f.replace('return repZSReplaySkeleton(w, s, units, plain)','return repZSReplayObservedHint(w, s, units, plain, nil, lim.shortFrameHint)',1)
    k=f.index('\tunits := bufio.NewReaderSize(unitStream, 1<<16)')
    f=f[:k]+'''	return repZSReplayObservedHint(w, s, unitStream, plain, after, 0)
}

func repZSReplayObservedHint(w io.Writer, s *repZSSkeleton, unitStream io.Reader, plain io.Reader, after func(rf *repZSreplayFrame, fi, bi int, start int64) error, hint int64) (int64, error) {
'''+f[k:]
    f=f.replace('hist: repZShistory{window: fh.window}}','hist: repZShistory{window: fh.window, hint:repZSshortFrameHint(fh.window,hint)}}',1)
    f=f.replace('rf.model = repZSnewMatchModel(fh.window)','rf.model = repZSnewMatchModelHint(fh.window, hint)',1)
    return f
src=scope(src,'func repZSReplay(', '// Port source: zeros3-z3/zstdz3/skeleton.go',replay)
def sst(f):
    f=f.replace('res, err := repZSParse(bytes.NewReader(payload), &plain, &units, repZSOptions{repZSLimits: repSSzstdLimits(lim)})','''bounds := repSSzstdLimits(lim)
	bounds.shortFrameHint = want
	res, err := repZSParse(bytes.NewReader(payload), &plain, &units, repZSOptions{repZSLimits: bounds})''',1)
    f=f.replace('_, err := repZSReplay(w, skel, bytes.NewReader(units), bytes.NewReader(body), repSSzstdLimits(lim))','''bounds := repSSzstdLimits(lim)
	bounds.shortFrameHint = int64(len(body))
	_, err := repZSReplay(w, skel, bytes.NewReader(units), bytes.NewReader(body), bounds)''',1)
    return f
src=scope(src,'func repSSanalyzeZstdFrame(', 'func repSSanalyzeZstdBlock(',sst)
q=Path('tmp/sparse/zeros3.go');q.parent.mkdir(parents=True,exist_ok=True);q.write_text(src)
