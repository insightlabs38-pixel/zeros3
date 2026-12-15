from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3580/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
old='h.scratch = next.size >= 2<<20 && len(next.chunks) > 8'
assert s.count(old)==1
s=s.replace('func (s *Store) runPrefix(', 'var ma3582Enable atomic.Bool\n\nfunc (s *Store) runPrefix(',1)
b.write_text(s.replace(old,'h.scratch = ma3582Enable.Load() && next.size >= 2<<20 && len(next.chunks) > 8'))
