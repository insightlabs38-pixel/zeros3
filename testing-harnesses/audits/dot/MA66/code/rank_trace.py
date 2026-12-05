"""Additional native data-shape probe; not used during timings."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index("func (x *rsIndex) rank(");b=s.index("func (c *rsCand) weight",a)
r=s[a:b]
text='\ttype sc struct {'
assert r.count(text)==1
r=r.replace(text,'''if ma66RankObs!=nil {ma66RankObs(len(tf),len(rare),len(common),share)}
 type sc struct {''')
s=s[:a]+'var ma66RankObs func(features,rare,common int,share []int32)\n'+r+s[b:]
a=s.index('func (g *rgGraph) rsShare(');b=s.index('func rsMinCover(',a)
r=s[a:b];text='\tends := make([]int64, 0, len(nd.obj.man.Chunks))'
assert r.count(text)==1
r=r.replace(text,'''if ma66ChunkObs!=nil{ma66ChunkObs(len(nd.obj.man.Chunks))}
 ends := make([]int64, 0, len(nd.obj.man.Chunks))''')
s=s[:a]+'var ma66ChunkObs func(int)\n'+r+s[b:]
p.write_text(s)
