from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'lr741/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('type wholePrefetch struct {');b=s.index('\n// runWhole executes',a)
f=s[a:b]
f=f.replace('type wholePrefetch struct {','var ma2492Ordered bool\nvar ma2492Flushed atomic.Uint64\n\ntype wholePrefetch struct {\n\torder []*remoteBody',1)
x='f.plan.add(b, lo, hi)'
assert f.count(x)==1
f=f.replace(x,'''if ma2492Ordered {
				if _,ok:=f.plan.ranges[b];!ok{ f.order=append(f.order,b) }
			}
			'''+x)
x='for b, rs := range f.plan.ranges {'
assert f.count(x)==1
f=f.replace(x,'emit:=func(b *remoteBody,rs [][2]int64){',1)
x='''st, err := remoteStoreFor(b.root)
		if err != nil {
			continue
		}'''
assert f.count(x)==1
f=f.replace(x,x.replace('continue','return'))
end=f.rfind('\n}')
f=f[:end]+'''
	if ma2492Ordered {
		if len(f.order)>1{ma2492Flushed.Add(1)}
		for _,b:=range f.order{emit(b,f.plan.ranges[b])}
		clear(f.order)
		f.order=f.order[:0]
	}else{
		for b,rs:=range f.plan.ranges{emit(b,rs)}
	}'''+f[end:]
p.write_text(s[:a]+f+s[b:])
