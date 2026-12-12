from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='func (b *remoteBody) readIndex(path string) *remoteReadIndex {'
assert s.count(a)==1
s=s.replace(a,'''var ma2001IndexChoice atomic.Pointer[ma1997IndexCache]
var ma2001IndexDemand atomic.Int64

'''+a+'''
	ma2001IndexDemand.Add(1)
	if c:=ma2001IndexChoice.Load();c!=nil{
	 return b.ma1997ReadIndex(path,c)
	}
''',1)
p.write_text(s)
