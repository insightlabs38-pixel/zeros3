from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('type repIRwindow struct {')
j=s.index('// simulateWindow rebuilds',i)
p=s[i:j]
x='''	dense     *repIRdenseChain
}'''
assert p.count(x)==1
p=p.replace(x,'''	dense     *repIRdenseChain
	tinyHead bool
	dirtyHead []uint16
}''')
x='''func (w *repIRwindow) headSet(h uint32, v int32) { w.head[h] = v }'''
assert p.count(x)==1
p=p.replace(x,'''func (w *repIRwindow) headSet(h uint32,v int32){
	if w.tinyHead && w.head[h]==0 {w.dirtyHead=append(w.dirtyHead,uint16(h))}
	w.head[h]=v
}''')
x='''var repIRwindowPool = sync.Pool{New: func() any { return &repIRwindow{} }}'''
assert p.count(x)==1
p=p.replace(x,x+'''
var ma3692Tiny bool
var ma3692Used atomic.Int64
var ma3692Pool=sync.Pool{New:func()any{return &repIRwindow{tinyHead:true,dirtyHead:make([]uint16,0,4096)}}}''')
x='''	repIRwindowPool.Put(w)'''
assert p.count(x)==1
p=p.replace(x,'''	if w.tinyHead{
		for _,h:=range w.dirtyHead{w.head[h]=0}
		w.dirtyHead=w.dirtyHead[:0]
		ma3692Pool.Put(w)
		return
	}
	repIRwindowPool.Put(w)''')
x='''	w := repIRwindowPool.Get().(*repIRwindow)'''
assert p.count(x)==1
p=p.replace(x,'''	var w *repIRwindow
	if ma3692Tiny&&start==0&&plainLen<=4096&&!buckets&&prof.Emu==0&&prof.MaxInsert==0{
		w=ma3692Pool.Get().(*repIRwindow)
		ma3692Used.Add(1)
	}else{
		w=repIRwindowPool.Get().(*repIRwindow)
	}''')
x='''	clear(w.head[:])'''
assert p.count(x)==1
p=p.replace(x,'''	if !w.tinyHead{clear(w.head[:])}''')
b.write_text(s[:i]+p+s[j:])
