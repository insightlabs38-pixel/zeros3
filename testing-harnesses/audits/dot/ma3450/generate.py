from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3449/generate.py'),str(a),str(b)],check=True)
s=b.read_text();i=s.index('func (m *authMigrator) candidates(');j=s.index('func (m *authMigrator) canUseDeltaBase(',i)
v=s[i:j]
p='''hint:=len(sameKey)
    for _,f:=range sk{hint=max(hint,len(m.index[f]))}
    hint=min(hint,1024)'''
assert v.count(p)==1
v=v.replace(p,'''hint:=len(sameKey)
    var live [16][]int
    cache:=ma3450CachePostings.Load()&&len(sk)<=len(live)
    for i,f:=range sk{
        current:=m.index[f]
        hint=max(hint,len(current))
        if cache{live[i]=current}
    }
    hint=min(hint,1024)''')
p='''for _, f := range sk {
		for _, j := range m.index[f] {'''
assert v.count(p)==1
v=v.replace(p,'''for i,f:=range sk{
        var current []int
        if cache {current=live[i]}else{current=m.index[f]}
        for _,j:=range current{''')
b.write_text(s[:i]+'var ma3450CachePostings atomic.Bool\n\n'+v+s[j:])
