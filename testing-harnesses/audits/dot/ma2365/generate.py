from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parents[1]/'ma2358'/'generate.py'),str(p)],check=True)
s=p.read_text().replace('var ma2358Mode atomic.Uint32','var ma2358Mode atomic.Uint32\nvar ma2365SidecarReads [3]atomic.Uint64')
for i,(name,end) in enumerate((('remoteSpanRange','// readRemoteSpan'),('readNativeDict','// nativeDictRecord'),('readRemoteSpan','// remotePlan collects'))):
 a=s.index('func (st *packState) '+name);z=s.index(end,a);q=s[a:z]
 x=q.index('ri := b.readIndex(')
 if name=='readNativeDict':
  x=q.index('if ri := b.readIndex(')
 q=q[:x]+f'ma2365SidecarReads[{i}].Add(1)\n\t\t'+q[x:]
 s=s[:a]+q+s[z:]
p.write_text(s)
