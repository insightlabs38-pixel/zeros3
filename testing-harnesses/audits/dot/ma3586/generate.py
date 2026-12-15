from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory() as d:
    m=Path(d)/'raw.go'
    subprocess.run([sys.executable,str(r/'ma3584/generate.py'),str(a),str(m)],check=True)
    subprocess.run([sys.executable,str(r/'ma3580/generate.py'),str(m),str(b)],check=True)
s=b.read_text()
old='h.scratch = next.size >= 2<<20 && len(next.chunks) > 8'
raw='reuseRaw := total >= 8<<20'
assert s.count(old)==s.count(raw)==1
s=s.replace('func (s *Store) runPrefix(', 'var ma3586Mode atomic.Uint32\n\nfunc (s *Store) runPrefix(',1)
s=s.replace(old,'h.scratch = ma3586Mode.Load()&1 != 0 && next.size >= 2<<20 && len(next.chunks) > 8')
b.write_text(s.replace(raw,'reuseRaw := ma3586Mode.Load()&2 != 0 && total >= 8<<20'))
