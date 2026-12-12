from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='func (b *remoteBody) readIndex(path string) *remoteReadIndex {'
assert s.count(a)==1
s=s.replace(a,'var ma2004IndexDemand atomic.Int64\n\n'+a+'\n\tma2004IndexDemand.Add(1)',1)
p.write_text(s)
