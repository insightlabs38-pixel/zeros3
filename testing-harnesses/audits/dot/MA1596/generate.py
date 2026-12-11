from pathlib import Path
r=Path(__file__).resolve().parent
p=r/'src'/'zeros3.go'
s=p.read_text()
a=s.index('type pipeTask struct {')
b=s.index('// manifestReader yields',a)
t=s[a:b]
t=t.replace('type pipeTask struct {','type pipeTask struct {\n\tfreeNext *pipeTask')
x='\tqueue    []*pipeTask'
assert t.count(x)==1
t=t.replace(x,x+'\n\tfree *pipeTask\n\tfreeN int')
start=t.index('// planOnly is planRun')
end=t.index('// fill plans and launches',start)
t=t[:start]+t[end:]
x='''		t := &pipeTask{first: i, n: 1, done: make(chan struct{})}
		if sums, locs, ok := pl.planOnly(i, p.m.sum(i), start); ok {
			pl.prefetchRemote(i)
			t.sums, t.locs, t.n = sums, locs, len(sums)
		} else {
			t.sums = [][32]byte{p.m.sum(i)}
		}'''
y='''		t := p.free
		if t == nil {
			t = new(pipeTask)
		} else {
			p.free, t.freeNext = t.freeNext, nil
			p.freeN--
		}
		t.first, t.n, t.done = i, 1, make(chan struct{})
		sum := p.m.sum(i)
		if pl.planRun(i, sum, start) {
			pl.prefetchRemote(i)
			t.sums = append(t.sums[:0], pl.sums...)
			t.locs = append(t.locs[:0], pl.locs...)
			t.n = len(t.sums)
		} else {
			t.sums = append(t.sums[:0], sum)
			t.locs = nil
		}'''
assert t.count(x)==1
t=t.replace(x,y)
x='''	p.inflight -= t.bytes
}'''
y='''	p.inflight -= t.bytes
	// The ordered consumer has consumed the bytes and observed the task's
	// completion. Only the planning slices survive to the next task.
	if !p.closed && p.freeN < pipeMaxTasks && p.plan.idx < p.m.chunkCount() && p.plan.offset <= p.rng.end {
		t.sums, t.locs = t.sums[:0], t.locs[:0]
		t.bytes, t.data, t.errs, t.done = 0, nil, nil, nil
		t.freeNext, p.free = p.free, t
		p.freeN++
	}
}'''
assert t.count(x)==1
t=t.replace(x,y)
x='''	p.queue = nil
	p.plan.close()'''
assert t.count(x)==1
t=t.replace(x,'''	p.queue, p.free, p.freeN = nil, nil, 0
	p.plan.close()''')
assert 'planOnly(' not in s[:a]+t+s[b:]
p.write_text(s[:a]+t+s[b:])
