from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
for gen in ('ma2370','ma2369'):
 subprocess.run([sys.executable,str(Path(__file__).resolve().parents[1]/gen/'generate.py'),str(p)],check=True)
s=p.read_text()
a=s.index('func (st *packState) readNativeDict(');z=s.index('// nativeDictRecord',a);q=s[a:z]
x='b.readIndex(path)'
assert q.count(x)==1
p.write_text(s[:a]+'var ma2372Mode atomic.Uint32\n\n'+q.replace(x,'b.ma2369ReadIndex(path,ma2372Mode.Load()!=1)')+s[z:])
