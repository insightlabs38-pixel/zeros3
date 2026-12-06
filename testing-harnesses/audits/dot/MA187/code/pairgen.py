#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='if width := p.m.length(i); width > 0 {'
assert s.count(a)==1
s=s.replace(a,'if width:=p.m.length(i);width>0&&ma187PairMode.Load()!=0{',1)
a='t.bytes = pl.offset - start\n\t\tif t.repeat {'
assert s.count(a)==1
s=s.replace(a,a.replace('if t.repeat {','if t.repeat && ma187PairMode.Load() == 2 {'),1)
i=s.index('type pipeTask struct')
print(s[:i]+'var ma187PairMode atomic.Int32\n\n'+s[i:])
