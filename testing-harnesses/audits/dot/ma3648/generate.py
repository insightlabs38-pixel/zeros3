from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3636/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
s=s.replace('var ma3636Mode atomic.Uint32\n\n','',1)
s=s.replace('ma3636RetiringDigests(kept []*historyVersionEntry,gone [][32]byte,cur *objectEntry,mode uint32)','historyRetiringDigests(kept []*historyVersionEntry,gone [][32]byte,cur *objectEntry)',1)
s=s.replace('if mode==2&&len(gone)<=4','if len(gone)==1',1)
s=s.replace('if mode!=0&&len(gone)<len(kept)','if len(gone)<len(kept)',1)
s=s.replace('ma3636RetiringDigests(c.kept,c.gone,cur,ma3636Mode.Load())','historyRetiringDigests(c.kept,c.gone,cur)',1)
assert 'ma3636' not in s
b.write_text(s)
