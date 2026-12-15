"""Lab: avoid probing every fully-selected row once dense plan work is observed."""
from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/"ma3373/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
i=s.index("func (s *Store) walkHistoryPruneRows(")
j=s.index("\n// buildPruneFrames",i)
v=s[i:j]
q='''    var raw [36]byte
    scratch:=raw[:0]'''
assert v.count(q)==1
v=v.replace(q,'''    var raw [36]byte
    scratch:=raw[:0]
    densityGuard:=ma3374Density.Load()
    denseRun,skip,probes,paused:=0,0,0,0
    if ma3372Selective.Load(){defer func(){
        ma3374Probed.Store(int64(probes))
        ma3374Paused.Store(int64(paused))
    }()}''')
q='''        if ma3372Selective.Load()&&v.from<0&&cutoff!=nil{
            if entries,n,ok:=ma3372SelectStoredHistory(v.payload,v.base.t.g.strs,keep,*cutoff);ok{
                add(key,entries,n,true)
                continue
            }
        }'''
assert v.count(q)==1
v=v.replace(q,'''        if ma3372Selective.Load()&&v.from<0&&cutoff!=nil{
            if densityGuard&&skip>0{
                skip--
                paused++
            }else{
                probes++
                if entries,n,ok:=ma3372SelectStoredHistory(v.payload,v.base.t.g.strs,keep,*cutoff);ok{
                    if densityGuard&&len(entries)==n{
                        denseRun++
                        if denseRun>=3{skip=16}
                    }else{denseRun=0}
                    add(key,entries,n,true)
                    continue
                }
                denseRun=0
            }
        }''')
s=s[:i]+v+s[j:]
s+="\nvar ma3374Density atomic.Bool\nvar ma3374Probed,ma3374Paused atomic.Int64\n"
b.write_text(s)
