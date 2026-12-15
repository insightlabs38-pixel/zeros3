from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3578/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
p='var ma3578EnableRawScratch atomic.Bool\n\n'
q='reuseRaw := ma3578EnableRawScratch.Load() && total >= 8<<20'
assert s.count(p)==s.count(q)==1
b.write_text(s.replace(p,'',1).replace(q,'reuseRaw := total >= 8<<20',1))
