from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
i=s.index('func lzrcDecode(')
j=s.index('// ---- range encoder',i)
x=s[i:j]
def inject(a,b):
    global x
    assert x.count(a)==1,a
    x=x.replace(a,b+a)
inject('\t\t\t\tprev = uint32(win[pos-1])\n','\t\t\t\tif lr327Trace != nil && pos-1<start {lr327Trace(pos-1,pos)}\n')
inject('\t\t\t\tmb := uint32(win[pos-int(reps[0])])\n','\t\t\t\tif lr327Trace != nil && pos-int(reps[0])<start {lr327Trace(pos-int(reps[0]),pos-int(reps[0])+1)}\n')
inject('\t\t\t\t\twin[pos] = win[pos-int(reps[0])]\n','\t\t\t\t\tif lr327Trace != nil && pos-int(reps[0])<start {lr327Trace(pos-int(reps[0]),pos-int(reps[0])+1)}\n')
inject('\t\tif dist >= int(n) {\n','\t\tif lr327Trace != nil && pos-dist<start {lr327Trace(pos-dist,min(start,pos-dist+int(n)))}\n')
Path(argv[2]).write_text(s[:i]+"var lr327Trace func(int,int)\n\n"+x+s[j:])
