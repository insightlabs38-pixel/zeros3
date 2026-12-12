from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index("func (c *authCtx) prefetchPieces(");b=s.index("func (c *authCtx) record(",a)
q=s[a:b]
needle="\tif c.pf == nil {\n\t\tc.pf = make(chan struct{}, authPrefetchWorkers)\n\t}\n"
assert q.count(needle)==1
q=q.replace(needle,"")
idx="\t\tbudget += hi - lo\n"
assert q.count(idx)==1
q=q.replace(idx,idx+"\t\tif c.pf == nil {\n\t\t\t// The warm-cache path never launches a worker.\n\t\t\tc.pf = make(chan struct{}, authPrefetchWorkers)\n\t\t}\n")
p.write_text(s[:a]+q+s[b:])
