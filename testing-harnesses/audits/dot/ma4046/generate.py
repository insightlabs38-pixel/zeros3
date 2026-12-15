from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (x *repDXrd) get(')
j=s.index('func repDXle16(',i)
p=s[i:j]
x='x.buf = make([]byte, repDXwinSize)'
assert p.count(x)==1
p=p.replace(x,'''capacity:=int64(repDXwinSize)
        if ma4046SmallWindow {capacity=min(capacity,x.size)}
        x.buf = make([]byte, capacity)''')
b.write_text(s[:i]+p+s[j:])
