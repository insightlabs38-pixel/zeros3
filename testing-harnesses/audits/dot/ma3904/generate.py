from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,'ma3844/generate.py',str(a),str(b)],check=True)
s=b.read_text()
x=s.index('func (rep *carRep) prefetchBlocks(');y=s.index('func (rep *carRep) writeSection(',x)
p=s[x:y]
needle='\tc.prefetch(ids)'
assert p.count(needle)==1
p=p.replace(needle,'''    if ma3904Physical && len(ids)>=2 {c.prefetchSet(ids);return}
'''+needle)
b.write_text(s[:x]+p+s[y:])
