from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3439/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('func (m *authMigrator) candidates(');j=s.index('func (m *authMigrator) canUseDeltaBase(',i)
v=s[i:j]
x='score := map[int]int{}';y='for _, j := range m.byKey[m.order[i].bucket+"\\x00"+m.order[i].key] {'
assert v.count(x)==v.count(y)==1
v=v.replace(x,'''sameKey:=m.byKey[m.order[i].bucket+"\\x00"+m.order[i].key]
    mode:=ma3440ScoreReserve.Load()
    hint:=0
    if mode!=0{
        hint=len(sameKey)
        if mode==1&&len(sk)>0{
            hint=max(hint,len(m.index[sk[0]]))
        }else{
            for _,f:=range sk{hint=max(hint,len(m.index[f]))}
        }
        hint=min(hint,1024)
    }
    score:=make(map[int]int,hint)''')
v=v.replace(y,'for _, j := range sameKey {')
b.write_text(s[:i]+'var ma3440ScoreReserve atomic.Int32\n\n'+v+s[j:])
