from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,'ma2215/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('func (s *Store) reachabilityScanOpts(')
z=s.index('want := func(scope rootScope',a)
q=s[a:z]
assert q.count('if obs != nil {')==3
q=q.replace('if obs != nil {','if obs != nil || o.ma2215Observer != nil {')
p.write_text(s[:a]+q+s[z:])
