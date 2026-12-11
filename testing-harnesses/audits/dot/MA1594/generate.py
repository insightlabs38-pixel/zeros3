from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('type pipeReader struct {')
b=s.index('// manifestReader yields',a)
f=s[a:b]
f='var ma1592Reuse bool\nvar ma1592Reused atomic.Int64\n'+f
x='\tqueue    []*pipeTask'
assert f.count(x)==1
f=f.replace(x,x+'\n\tfree []*pipeTask')
x='''		t := &pipeTask{first: i, n: 1, done: make(chan struct{})}
		if sums, locs, ok := pl.planOnly(i, p.m.sum(i), start); ok {
			pl.prefetchRemote(i)
			t.sums, t.locs, t.n = sums, locs, len(sums)
		} else {
			t.sums = [][32]byte{p.m.sum(i)}
		}'''
assert f.count(x)==1
f=f.replace(x,'''		var t *pipeTask
		if ma1592Reuse && len(p.free)>0 {
			n:=len(p.free)-1
			t=p.free[n]
			p.free=p.free[:n]
			ma1592Reused.Add(1)
		} else {
			t=new(pipeTask)
		}
		t.first,t.n,t.done=i,1,make(chan struct{})
		if ma1592Reuse {
			if pl.planRun(i,p.m.sum(i),start) {
				pl.prefetchRemote(i)
				t.sums=append(t.sums[:0],pl.sums...)
				t.locs=append(t.locs[:0],pl.locs...)
				t.n=len(t.sums)
			} else {
				t.sums=append(t.sums[:0],p.m.sum(i))
				t.locs=nil
			}
		} else if sums,locs,ok:=pl.planOnly(i,p.m.sum(i),start);ok{
			pl.prefetchRemote(i)
			t.sums,t.locs,t.n=sums,locs,len(sums)
		} else {
			t.sums=[][32]byte{p.m.sum(i)}
		}''')
x='''	p.inflight -= t.bytes
}'''
assert f.count(x)==1
f=f.replace(x,'''	p.inflight -= t.bytes
	if ma1592Reuse && !p.closed && len(p.free)<pipeMaxTasks {
		t.sums,t.locs=t.sums[:0],t.locs[:0]
		t.bytes,t.data,t.errs,t.done=0,nil,nil,nil
		p.free=append(p.free,t)
	}
}''')
x='''	p.queue = nil
	p.plan.close()'''
assert f.count(x)==1
f=f.replace(x,'''	p.queue,p.free=nil,nil
	p.plan.close()''')
p.write_text(s[:a]+f+s[b:])
