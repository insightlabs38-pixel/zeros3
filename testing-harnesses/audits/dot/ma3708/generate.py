from pathlib import Path
import re,subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3692/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
def one(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new,1)
one('	tinyHead bool\n','	tinyHead bool\n	headClean bool\n')
one('var ma3692Pool=sync.Pool{New:func()any{return &repIRwindow{tinyHead:true,dirtyHead:make([]uint16,0,4096)}}}','var ma3708ClearElided atomic.Int64')
one('''		ma3692Pool.Put(w)''','''		w.tinyHead=false
		w.headClean=true
		repIRwindowPool.Put(w)''')
x='''	var w *repIRwindow
	if ma3692Tiny&&start==0&&plainLen<=4096&&!buckets&&prof.Emu==0&&prof.MaxInsert==0{
		w=ma3692Pool.Get().(*repIRwindow)
		ma3692Used.Add(1)
	}else{
		w=repIRwindowPool.Get().(*repIRwindow)
	}'''
one(x,'''	w:=repIRwindowPool.Get().(*repIRwindow)
	wantTiny:=ma3692Tiny&&start==0&&plainLen<=4096&&!buckets&&prof.Emu==0&&prof.MaxInsert==0
	w.tinyHead=false''')
i=s.index('func repIRnewWindowMode(')
j=s.index('// simulateWindow rebuilds',i)
p=s[i:j]
x='''		w.dense = repIRdensePool.Get().(*repIRdenseChain)'''
assert p.count(x)==1
p=p.replace(x,'''		w.headClean=false
'''+x,1)
x='''	if !w.tinyHead{clear(w.head[:])}'''
assert p.count(x)==1
p=p.replace(x,'''	if !ma3692Tiny||!w.headClean{clear(w.head[:])}else{ma3708ClearElided.Add(1)}
	w.headClean=false
	if wantTiny{
		w.tinyHead=true
		ma3692Used.Add(1)
		if w.dirtyHead==nil{w.dirtyHead=make([]uint16,0,4096)}
	}''')
s=s[:i]+p+s[j:]
b.write_text(s)
