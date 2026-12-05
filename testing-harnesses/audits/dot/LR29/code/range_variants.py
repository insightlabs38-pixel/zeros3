import pathlib,sys
def change(s,a,b):
 if s.count(a)!=1: raise ValueError((s.count(a),a))
 return s.replace(a,b)
def requested(s):
 a=s.index('func (z *zsSeek) enter('); b=s.index('// windowStart',a)
 p=s[a:b]
 p=change(p,'''for j := sg.block; j < len(f.Blocks); j++ {
		if f.Blocks[j].Model {''','''for i := at; i < min(last, len(z.segs)) && z.segs[i].frame == sg.frame; i++ {
		b := z.segs[i].block
		if b >= 0 && f.Blocks[b].Model {''')
 return s[:a]+p+s[b:]
def ring(s):
 a='func repZSnewMatchModel(window int64) *repZSmatchModel {'
 s=change(s,a,a+'''
	return repZSnewMatchModelSpan(window, 0)
}

// span covers every plaintext byte the caller can feed this specific model.
// The exact hash domain and window checks are independent of the ring size.
func repZSnewMatchModelSpan(window, span int64) *repZSmatchModel {''')
 s=change(s,'''size := uint32(1)
	for int64(size) < window+2*repZSmaxBlock {''','''need := window+2*repZSmaxBlock
	if span > 0 {
		need = min(need, span)
	}
	size := uint32(1)
	for int64(size) < need {''')
 a=s.index('func (z *zsSeek) enter('); b=s.index('// windowStart',a)
 p=s[a:b]
 p=change(p,'''for i := at; i < min(last, len(z.segs)) && z.segs[i].frame == sg.frame; i++ {
		b := z.segs[i].block
		if b >= 0 && f.Blocks[b].Model {
			rf.model = repZSnewMatchModel(fh.window)
			break
		}
	}
	rf.hist.total = sg.plain - fplain
	if rf.model != nil && sg.plain > fplain {
		wb, err := pw.at(z.windowStart(f, fh, sg, at, last, fplain), sg.plain)''','''needModel := false
	end := sg.plain
	for i := at; i < min(last, len(z.segs)) && z.segs[i].frame == sg.frame; i++ {
		g := z.segs[i]
		if g.block >= 0 {
			k := &f.Blocks[g.block]
			end = g.plain+int64(k.DecLen)
			needModel = needModel || k.Model
		}
	}
	lo := sg.plain
	if needModel {
		lo = z.windowStart(f, fh, sg, at, last, fplain)
		rf.model = repZSnewMatchModelSpan(fh.window, end-lo)
	}
	rf.hist.total = sg.plain - fplain
	if rf.model != nil && sg.plain > fplain {
		wb, err := pw.at(lo, sg.plain)''')
 return s[:a]+p+s[b:]
def sparse(s):
 s=change(s,'prev   []uint32 // ring:','headsSparse map[uint32]uint32 // exact hash IDs, alternative to head\n\tprev   []uint32 // ring:')
 a='return &repZSmatchModel{window: window, hbits: hb, head: make([]uint32, 1<<hb), prev: make([]uint32, size), mask: size - 1, lo: math.MaxInt64}'
 s=change(s,a,'''m := &repZSmatchModel{window: window, hbits: hb, prev: make([]uint32, size), mask: size - 1, lo: math.MaxInt64}
	if span > 0 && span < int64(1)<<hb/4 {
		m.headsSparse = make(map[uint32]uint32, min(64<<10, span/4))
	} else {
		m.head = make([]uint32, 1<<hb)
	}
	return m''')
 s=change(s,'''m.prev[uint32(m.ins)&m.mask] = m.head[h]
		m.head[h] = uint32(m.ins) + 1''','''if m.headsSparse != nil {
			m.prev[uint32(m.ins)&m.mask] = m.headsSparse[h]
			m.headsSparse[h] = uint32(m.ins) + 1
		} else {
			m.prev[uint32(m.ins)&m.mask] = m.head[h]
			m.head[h] = uint32(m.ins) + 1
		}''')
 s=change(s,'p := m.head[m.hash(cur)]','''bucket := m.hash(cur)
	var p uint32
	if m.headsSparse != nil {
		p = m.headsSparse[bucket]
	} else {
		p = m.head[bucket]
	}''')
 return s
if __name__=='__main__':
 s=pathlib.Path(sys.argv[1]).read_text()
 which=sys.argv[2]
 s=requested(s)
 if which in ('ring','sparse'):s=ring(s)
 if which=='sparse':s=sparse(s)
 pathlib.Path(sys.argv[3]).write_text(s)
