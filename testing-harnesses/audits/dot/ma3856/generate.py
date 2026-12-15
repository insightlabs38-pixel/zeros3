from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,"ma3826/generate.py",str(a),str(b)],check=True)
s=b.read_text().replace("ma3826Mode&1!=0 && ","")
x="if ma3826Mode&2!=0 {"
assert s.count(x)==1
s=s.replace(x,"{")
assert "ma3826Mode" not in s
b.write_text(s)
