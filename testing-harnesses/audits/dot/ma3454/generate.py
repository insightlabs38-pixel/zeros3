from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3450/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
x='var ma3450CachePostings atomic.Bool\n\n'
y='cache:=ma3450CachePostings.Load()&&len(sk)<=len(live)'
assert s.count(x)==s.count(y)==1
b.write_text(s.replace(x,'').replace(y,'cache:=len(sk)<=len(live)'))
