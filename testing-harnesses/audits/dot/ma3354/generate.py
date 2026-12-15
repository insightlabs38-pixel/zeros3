from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/"ma3347/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('func (s *Store) PlanHistoryPrune(')
j=s.index('\n// buildPruneFrames',i)
stock=s[i:j].replace('PlanHistoryPrune(','ma3354GuardOnly(',1)
q='selected[i] = selectPruneVersions(snap[key], opt.KeepLast, cutoff)'
assert stock.count(q)==1
stock=stock.replace(q,'''if opt.KeepLast == nil || *opt.KeepLast < len(snap[key]){
            selected[i] = selectPruneVersions(snap[key], opt.KeepLast, cutoff)
        }''')
b.write_text(s+'\n'+stock)
