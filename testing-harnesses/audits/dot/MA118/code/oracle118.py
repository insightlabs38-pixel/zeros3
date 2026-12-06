"""Extract frozen stock String methods as an independent native test oracle."""
from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]); s=a.read_text(); out=[]
for old in ("prepareStringBounds", "strAt"):
    i=s.index("func (c *repCLCtx) "+old+"(")
    j=s.index("\n}\n",i)+3
    out.append(s[i:j].replace(old+"(","legacy118_"+old+"(",1))
b.write_text('package main\n\nimport "sort"\n\n'+"\n".join(out))
