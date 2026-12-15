from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,'ma3960/generate.py',str(a),str(b)],check=True)
s=b.read_text();x='ma3960Mode!=0'
assert s.count(x)==1
b.write_text(s.replace(x,'ma3960Mode.Load()!=0'))
