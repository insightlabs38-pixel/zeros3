from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
x='s.Kind==repPQSpanFooter&&(mode==-32||mode==-40||mode==-48)'
assert s.count(x)==1
s=s.replace(x,'s.Kind==repPQSpanFooter&&(mode==-32||mode==-40||mode==-48||mode==-64)')
x='if mode!=-32 {step=8<<10}'
assert s.count(x)==1
s=s.replace(x,'if mode==-64{step=64<<10}else if mode!=-32{step=8<<10}')
b.write_text(s)
