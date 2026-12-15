from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3686/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
x='if cutoff==nil && !reserved && res.KeepLast!=nil {'
assert s.count(x)==1
s=s.replace(x,x.replace('if cutoff','if ma3688Reserve && cutoff'))
x='func (s *Store) planPruneHistoryView('
assert s.count(x)==1
b.write_text(s.replace(x,'var ma3688Reserve bool\n\n'+x,1))
