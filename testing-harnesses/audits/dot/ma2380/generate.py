from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parents[1]/'ma2376'/'generate.py'),str(p)],check=True)
s=p.read_text()
for a,b in [
 ('var ma2376Mode atomic.Uint32\nvar ma2376Borrows atomic.Uint64\n\n',''),
 ('if ma2376Mode.Load()==1 && fds!=nil{','if fds!=nil{'),
 ('                ma2376Borrows.Add(1)\n',''),
]:
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
p.write_text(s)
