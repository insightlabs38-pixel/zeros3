from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3676/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('var ma3676PrefetchRoster bool')
j=s.index('func (d *authDeltaBody) prefetchFrames(',i)
s=s[:i]+s[j:]
i=s.index('	if ma3676PrefetchRoster {',i)
j=s.index('	}else{',i)
k=s.index('	var next atomic.Int32',j)
body=s[i+len('	if ma3676PrefetchRoster {\n'):j]
assert 'picked [8]int' in body
s=s[:i]+body+s[k:]
assert 'ma3676' not in s
b.write_text(s)
