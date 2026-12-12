from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func dwDcoreBuildIndexInto(');j=s.index('func (x *dwDcoreIndex) sampled',i)
v=s[i:j]
v=v.replace('func dwDcoreBuildIndexInto(', 'func ma2025BuildIndexInto(').replace('recycle *[]uint64)', 'recycle *[]uint64,stripe int)')
assert v.count('x.indexBase(bi, b)')==1
v=v.replace('x.indexBase(bi, b)','x.ma2025IndexBase(bi,b,stripe)')
Path(sys.argv[2]).write_text('package main\n'+v)
