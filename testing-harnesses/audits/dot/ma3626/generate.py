from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3616/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
p='// ApplyHistoryPrune durably retires'
assert s.count(p)==1
b.write_text(s.replace(p,Path(__file__).with_name('helpers.inc').read_text()+'\n'+p,1))
