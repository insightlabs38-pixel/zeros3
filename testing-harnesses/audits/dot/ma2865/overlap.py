from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (rs *locRunSet) bindFencedRuns(')
b=s.index('// build derives runs',a)
old=s[a:b]
old=old.replace(') bindFencedRuns(',') ma2865BindFencedRuns(',1)
old=old.replace('type acct struct {','''type probe struct{
		fi int
		key locPackKey
		expect *locRunPack
		value packIndexIdentity
		size int64
		err error
	}
	// Reject warm, mixed, or remote cases before staging results or dispatch.
	workers:=int(ma2865Workers.Load())
	if workers<2||len(rs.ident)>0||len(files)<2048{
		return rs.bindFencedRuns(files,runs,lookup)
	}
	for _,f:=range files{
		if f.t==tierCold||remoteBodyAt(f.path)!=nil{
			return rs.bindFencedRuns(files,runs,lookup)
		}
	}
	var probes []probe
	type acct struct {''',1)
x='''				v, size, err := rs.identity(key.t, key.id, files[fi].path)
				a.ok = err == nil && size == p.info.size && v.indexCRC == p.indexCRC && int(v.count) == p.info.records
'''
assert x in old
old=old.replace(x,'''				a.ok=true // coverage disagreement, independent of identity
				probes=append(probes,probe{fi:fi,key:key,expect:p})
''',1)
x='\tst := &packState{}'
assert old.count(x)==1
old=old.replace(x,'''	if len(probes)<2048 {return rs.bindFencedRuns(files,runs,lookup)}
	var wg sync.WaitGroup
	for w:=range workers{
		lo,hi:=len(probes)*w/workers,len(probes)*(w+1)/workers
		wg.Go(func(){
			for i:=lo;i<hi;i++{
				p:=&probes[i]
				p.value,p.size,p.err=ma2859Observe(p.key.t,p.key.id,files[p.fi].path,rs.ident)
			}
		})
	}
	wg.Wait()
	for i:=range probes{
		p:=&probes[i]
		if p.err==nil{rs.ident[p.key]=p.value}
		a:=&accts[p.fi]
		a.ok=a.ok&&p.err==nil&&p.size==p.expect.info.size&&p.value.indexCRC==p.expect.indexCRC&&int(p.value.count)==p.expect.info.records
	}
	ma2865ParallelCount.Add(1)
'''+x,1)
q='return rs.bindFencedRuns(files,runs,lookup)'
assert s.count(q)==1
s=s.replace(q,'return rs.ma2865BindFencedRuns(files,runs,lookup)',1)
i=s.index('// build derives runs')
decl='var ma2865Workers atomic.Int32\nvar ma2865ParallelCount atomic.Uint64\n\n'
Path(sys.argv[2]).write_text(s[:i]+decl+old+s[i:])
