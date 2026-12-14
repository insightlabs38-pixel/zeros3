from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (e *rgEval) addComps(')
b=s.index('\n}\n',a)+3
f=s[a:b]
assert f.count('e.layoutValid = false')==1 and f.count('if e.ref[c] == 0 {')==2
f=f.replace('e.layoutValid = false','if !ma3139Selective { e.layoutValid = false }',1)
f=f.replace('if e.ref[c] == 0 {','if e.ref[c] == 0 {\n                e.layoutValid = false')
s=s[:a]+'''var ma3139Selective bool
var ma3139Scans atomic.Int64

'''+f+s[b:]
a=s.index('func (e *rgEval) projectedPackBytes(')
b=s.index('\n}\n',a)+3
f=s[a:b]
x='\tg := e.g'
assert f.count(x)==1
f=f.replace(x,'    ma3139Scans.Add(1)\n'+x,1)
Path(sys.argv[2]).write_text(s[:a]+f+s[b:])
