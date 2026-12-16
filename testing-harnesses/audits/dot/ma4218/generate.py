from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
x='rep.Frontier = append(rep.Frontier, st)'
assert s.count(x)==1
b.write_text(s.replace(x,x+'\n ma4218Note(fe,w,st)'))
