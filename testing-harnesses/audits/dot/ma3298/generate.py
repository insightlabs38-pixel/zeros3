from pathlib import Path
import subprocess
import sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/"ma3296"/"generate.py"),str(a),str(b)],check=True)
s=b.read_text()
a='if !ma3296Lazy.Load(){subject=fmt.Sprintf("multipart:%s/part%d", up.uploadID, p.partNumber)}'
assert s.count(a)==1 and s.count('obs==nil && ma3296OnePass.Load()')==1
s=s.replace(a,'').replace('obs==nil && ma3296OnePass.Load()','obs==nil')
s=s.replace("\nvar ma3296Lazy, ma3296OnePass atomic.Bool\n","")
assert 'ma3296' not in s
b.write_text(s)
