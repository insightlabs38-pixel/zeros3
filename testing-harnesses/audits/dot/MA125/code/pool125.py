from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def sub(a,b):
    global s
    if s.count(a)!=1: raise ValueError((s.count(a),a))
    s=s.replace(a,b,1)
sub('// ---- the pack descriptor cache (section 4c, F3-FS-01) ---------------------','''// Pipeline tasks each own one run. Unlike a serial reader, their buffers
// don't grow across runs, so don't round a 2 MiB arena up to the maximum
// 8 MiB decode size or pin a previously pooled large arena for a small run.
// Store/read scheduling still prices logical bytes separately from capacity.
type pipeRunPools [24]sync.Pool

var pipeReadBuffers, pipeDecodeArenas pipeRunPools

func pipeRunClass(size int) (int, int) {
	if size <= 0 || size > 8<<20 {
		return size, -1
	}
	if size <= 1<<20 {
		shift := max(12,bits.Len(uint(size-1)))
		return 1<<shift, shift-12
	}
	n := (size+(512<<10)-1)/(512<<10)
	return n*(512<<10), 6+n // first large class is 9
}

func (p *pipeRunPools) get(size int) []byte {
	c, slot := pipeRunClass(size)
	if slot >= 0 {
		if b, _ := p[slot].Get().(*[]byte); b != nil {
			return (*b)[:size]
		}
	}
	return make([]byte,size,c)
}

func (p *pipeRunPools) put(b []byte) {
	if _,slot:=pipeRunClass(cap(b));slot>=0 {
		p[slot].Put(&b)
	}
}

// ---- the pack descriptor cache (section 4c, F3-FS-01) ---------------------''')
sub('\tfPack int32\n\tbuf   []byte','\tfPack int32\n\ttight bool // one run; size-classed pipeline buffers\n\tbuf   []byte')
sub('''	putRunBuf(&packRunBufs, r.buf)
	putRunBuf(&packRunArenas, r.arena)
	r.buf, r.arena = nil, nil''','''	if r.tight {
		pipeReadBuffers.put(r.buf)
		pipeDecodeArenas.put(r.arena)
	} else {
		putRunBuf(&packRunBufs, r.buf)
		putRunBuf(&packRunArenas, r.arena)
	}
	r.buf, r.arena = nil, nil''')
sub('''		putRunBuf(&packRunBufs, r.buf)
		r.buf = getRunBuf(&packRunBufs, int(size), packRunMaxStored)''','''		if r.tight {
			pipeReadBuffers.put(r.buf)
			r.buf = pipeReadBuffers.get(int(size))
		} else {
			putRunBuf(&packRunBufs, r.buf)
			r.buf = getRunBuf(&packRunBufs, int(size), packRunMaxStored)
		}''')
sub('''		putRunBuf(&packRunArenas, r.arena)
		r.arena = getRunBuf(&packRunArenas, inflate, packRunMaxLogical)''','''		if r.tight {
			pipeDecodeArenas.put(r.arena)
			r.arena = pipeDecodeArenas.get(inflate)
		} else {
			putRunBuf(&packRunArenas, r.arena)
			r.arena = getRunBuf(&packRunArenas, inflate, packRunMaxLogical)
		}''')
sub('''	pr := newPackRunReader(p.plan.pr.st, p.s.packTrace, &p.s.fds)
	t.pr = pr''','''	pr := newPackRunReader(p.plan.pr.st, p.s.packTrace, &p.s.fds)
	pr.tight = true
	t.pr = pr''')
Path(sys.argv[2]).write_text(s)
