from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func (c *authCtx) readPieceOwned(")
j=s.index("// keepPiece accounts",i)
r=s[i:j]
k="\t\tvar err error\n\t\tif data, err = c.s.casReadWin(p.SHA, c.win); err != nil {"
assert r.count(k)==1
r=r.replace(k,"""        if ma3264BeforePieceStorage!=nil{ma3264BeforePieceStorage(c,p)}
"""+k)
b.write_text(s[:i]+"var ma3264BeforePieceStorage func(*authCtx,authPiece)\n\n"+r+s[j:])
