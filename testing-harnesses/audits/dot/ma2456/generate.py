from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (f *wholePrefetch) at(')
b=s.index('// runWhole executes',a)
x=s[a:b]
f1='\tfor b, rs := range f.plan.ranges {'
assert x.count(f1)==1
x=x.replace(f1,'''	if ma2456Coalesce.Load() && len(f.plan.ranges)>1 {
		ma2456FlushObjectRuns(&f.plan)
		return
	}
'''+f1)
h='''var ma2456Coalesce atomic.Bool

func ma2456FlushObjectRuns(p *remotePlan) {
	type object struct{root,key,sha string;size int64}
	type plan struct{body *remoteBody;rs [][2]int64}
	m:=make(map[object]plan,len(p.ranges))
	for b,rs:=range p.ranges {
		delete(p.ranges,b)
		k:=object{b.root,b.side.Key,b.side.ObjectSHA256,b.side.ObjectSize}
		g:=m[k]
		if g.body==nil{g.body=b}
		g.rs=append(g.rs,rs...)
		m[k]=g
	}
	for _,g:=range m {
		s,e:=remoteStoreFor(g.body.root)
		if e!=nil{continue}
		s.noteObject(g.body.side)
		slices.SortFunc(g.rs,func(x,y [2]int64)int{return cmp.Compare(x[0],y[0])})
		run:=g.rs[0]
		for _,x:=range g.rs[1:] {
			if x[0]/remotePageBytes<=(run[1]-1)/remotePageBytes+1 {
				run[1]=max(run[1],x[1]);continue
			}
			s.prefetch(g.body.side.Key,g.body.side.ObjectSize,[][2]int64{run})
			run=x
		}
		s.prefetch(g.body.side.Key,g.body.side.ObjectSize,[][2]int64{run})
	}
}

'''
p.write_text(s[:a]+h+x+s[b:])
