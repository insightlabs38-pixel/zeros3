from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
flags=set(sys.argv[3].split(','))
def sub(a,b):
    global s
    if s.count(a)!=1: raise ValueError((s.count(a),a))
    s=s.replace(a,b,1)
if 'pop' in flags:
    sub('\t\t\tp.cur, p.queue, p.curK = p.queue[0], p.queue[1:], 0','''			p.cur, p.curK = p.queue[0], 0
			p.queue[0] = nil // the backing array may outlive this dequeued task
			p.queue = p.queue[1:]''')
if 'length' in flags:
    sub('''		for k := 0; k < t.n; k++ {
			t.bytes += p.m.length(i + k)
		}
		pl.idx += t.n
		pl.offset = p.m.start(pl.idx)''','''		pl.idx += t.n
		pl.offset = p.m.start(pl.idx)
		t.bytes = pl.offset - start''')
if {'split','defer','fit','hybrid'} & flags:
    a=s.index('// planOnly is planRun without the I/O:')
    b=s.index('// fill plans and launches runs',a)
    s=s[:a]+s[b:]
    a='''		i, start := pl.idx, pl.offset
		t := &pipeTask{first: i, n: 1, done: make(chan struct{})}
		if sums, locs, ok := pl.planOnly(i, p.m.sum(i), start); ok {
			pl.prefetchRemote(i)
			t.sums, t.locs, t.n = sums, locs, len(sums)
		} else {
			t.sums = [][32]byte{p.m.sum(i)}
		}'''
    b='''		i, start := pl.idx, pl.offset
		remaining := pipeInflightBytes - p.inflight
		if p.inflight != 0 && p.m.length(i) > remaining {
			break
		}
		sum := p.m.sum(i)
		packed := pl.planRun(i, sum, start)
		n := 1
		if packed {
			n = len(pl.sums)
		}
		logical := p.m.start(i+n) - start
		if p.inflight != 0 && logical > remaining {
			break // wait rather than changing run boundaries
		}
		t := &pipeTask{first: i, n: n, done: make(chan struct{}), bytes: logical}
		if packed {
			pl.prefetchRemote(i)
			t.sums = append([][32]byte(nil), pl.sums...)
			t.locs = append([]packLoc(nil), pl.locs...)
		} else {
			t.sums = [][32]byte{sum}
		}'''
    if 'split' in flags or 'fit' in flags or 'hybrid' in flags:
        allowance = 'remaining' if 'split' in flags else 'pipeInflightBytes'
        b=b.replace('\t\tpacked :=','\t\tpl.maxLogical = int(min(int64(packRunMaxLogical), '+allowance+'))\n\t\tpacked :=')
    if 'split' in flags:
        b=b.replace('''		if p.inflight != 0 && logical > remaining {
			break // wait rather than changing run boundaries
		}
''','')
    if 'hybrid' in flags:
        b=b.replace('''\t\tif p.inflight != 0 && logical > remaining {
\t\t\tbreak // wait rather than changing run boundaries
\t\t}''','''\t\tif p.inflight != 0 && logical > remaining {
\t\t\tif !packed || remaining < logical/2 {
\t\t\t\tbreak
\t\t\t}
\t\t\t// When most of the run does fit, keep workers occupied without
\t\t\t// exceeding the budget. The next plan starts at the suffix.
\t\t\tfor n > 1 && p.m.start(i+n)-start > remaining {
\t\t\t\tn--
\t\t\t}
\t\t\tlogical = p.m.start(i+n)-start
\t\t}''')
        b=b.replace('pl.sums...)','pl.sums[:n]...)').replace('pl.locs...)','pl.locs[:n]...)')
    if 'split' in flags or 'fit' in flags or 'hybrid' in flags:
        sub('\tmaxStored int', '\tmaxStored int\n\tmaxLogical int // optional prospective run budget (0: packRunMaxLogical)')
        lo=s.index('func (m *manifestReader) planRun('); hi=s.index('// fetchRun reads',lo)
        z=s[lo:hi]
        assert z.count('logical+int(l.logical) > packRunMaxLogical {')==1
        s=s[:lo]+z.replace('logical+int(l.logical) > packRunMaxLogical {','logical+int(l.logical) > cmp.Or(m.maxLogical, packRunMaxLogical) {')+s[hi:]
    sub(a,b)
    a='''		pl.idx += t.n
		pl.offset = p.m.start(pl.idx)
		t.bytes = pl.offset - start'''
    b='''		pl.idx += n
		pl.offset += logical'''
    if 'length' not in flags:
        a='''		for k := 0; k < t.n; k++ {
			t.bytes += p.m.length(i + k)
		}
		pl.idx += t.n
		pl.offset = p.m.start(pl.idx)'''
    sub(a,b)
if 'single' in flags:
    a='\terrs     []error\n}\n\ntype pipeReader struct'
    b='\terrs     []error\n\tone []byte // single CAS task result, no one-element slices\n\toneErr error\n\toneReady bool\n}\n\ntype pipeReader struct'
    sub(a,b)
    a='''		} else {
			t.sums = [][32]byte{'''
    start=s.index(a,s.index('func (p *pipeReader) fill()'))
    end=s.index('\n\t\t}',start)+4
    s=s[:start]+'\t\t}'+s[end:]
    sub('''		data, err := p.s.casRead(t.sums[0])
		t.data, t.errs = [][]byte{data}, []error{err}''','''		t.one, t.oneErr = p.s.casRead(p.m.sum(t.first))
		t.oneReady = true''')
    sub('''		sum := p.cur.sums[k]
		var data []byte
		var err error
		if k < len(p.cur.data) {''','''		var sum [32]byte
		var data []byte
		var err error
		if p.cur.locs == nil {
			sum = p.m.sum(idx)
		} else {
			sum = p.cur.sums[k]
		}
		if p.cur.oneReady {
			data, err = p.cur.one, p.cur.oneErr
		} else if k < len(p.cur.data) {''')
Path(sys.argv[2]).write_text(s)
