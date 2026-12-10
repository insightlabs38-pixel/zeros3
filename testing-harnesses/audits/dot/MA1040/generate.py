from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func dwDcoreWEncode(');b=s.index('// writeTable',a);r=s[a:b]
o='''	inflight := wp.Workers * 2
	jobs := make(chan *job, inflight)
	order := make(chan *job, inflight)
	pool := sync.Pool{New: func() any { return make([]byte, wp.Window) }}'''
n='''    mode:=ma1040Mode.Load()
	inflight := wp.Workers * 2
    if mode&2!=0 {inflight=wp.Workers}
	jobs := make(chan *job, inflight)
	order := make(chan *job, inflight)
	pool := sync.Pool{New: func() any {ma1040NewBuffers.Add(1);return make([]byte, wp.Window) }}
    release:=func(j *job){
     pool.Put(j.buf);j.buf=nil
     ma1040Live.Add(-1)
    }
    finish:=func(j *job){
     if mode&1!=0 {release(j)}
     close(j.done)
    }'''
assert r.count(o)==1
r=r.replace(o,n,1)
m=r.index('\n\tvar wg sync.WaitGroup'); n=r.index('\n\tvar wrErr',m)
q=r[m:n];assert q.count('close(j.done)')==3
r=r[:m]+q.replace('close(j.done)','finish(j)')+r[n:]
o='''			pool.Put(j.buf)
		}
	}()
	var readErr'''
assert r.count(o)==1
r=r.replace(o,'''			if mode&1==0 {release(j)}
		}
	}()
	var readErr''',1)
o='''		j.buf = pool.Get().([]byte)
		j.n, j.at'''
assert r.count(o)==1
r=r.replace(o,'''		j.buf = pool.Get().([]byte)
        live:=ma1040Live.Add(1)
        for max:=ma1040Peak.Load();live>max&&!ma1040Peak.CompareAndSwap(max,live);max=ma1040Peak.Load() {}
		j.n, j.at''',1)
o='''			readErr = err
			pool.Put(j.buf)'''
assert r.count(o)==1
r=r.replace(o,'''			readErr = err
			release(j)''',1)
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
