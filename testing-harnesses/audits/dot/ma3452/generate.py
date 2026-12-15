from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3448/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
hint='chain=make([]byte,0,int(size))'
assert s.count(hint)==1
s=s.replace(hint,'ma3452ReserveCalls.Add(1)\n            '+hint)
p='var ma3448ChainReserve atomic.Bool'
assert s.count(p)==1
b.write_text(s.replace(p,p+'\nvar ma3452ReserveCalls atomic.Int64'))
