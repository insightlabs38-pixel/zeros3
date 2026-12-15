from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3634/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('func ma3616EmitPruneFrames(')
j=s.index('// ma3626ReusePruneFrames',i)
s=s[:i]+s[j:]
s=s.replace('var ma3634ReuseFrames atomic.Bool\n\n','',1)
s=s.replace('reuse:=ma3634ReuseFrames.Load()','reuse:=len(res.Versions)>=8192',1)
s=s.replace('ma3626ReusePruneFrames(res.Versions,frameTarget,true,consume)','emitBoundedPruneFrames(res.Versions,frameTarget,consume)',1)
s=s.replace('ma3626ReusePruneFrames','emitBoundedPruneFrames')
s=s.replace(',reuseRows bool,emit func([]byte)error)',',emit func([]byte)error)',1)
s=s.replace('if reuseRows&&cap(cur.Entries)<=1<<14','if cap(cur.Entries)<=1<<14',1)
s=s.replace('if reuseRows&&n<cap(cur.Entries)','if n<cap(cur.Entries)',1)
assert 'ma3634' not in s and 'ma3616' not in s and 'ma3626' not in s and 'reuseRows' not in s
b.write_text(s)
