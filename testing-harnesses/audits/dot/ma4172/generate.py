from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("ma4156IO","ma4172IO")
def part(start,stop,edit):
    global s
    i=s.index(start)
    j=s.index(stop,i+len(start))
    s=s[:i]+edit(s[i:j])+s[j:]
def once(p,x,y):
    assert p.count(x)==1,(x,p.count(x))
    return p.replace(x,y)
part('func (w *authPieceWriter) Write(', '// authAlignFill',lambda p:p.replace("xdPieceSize","cap(w.buf)"))
part('func (g *rgGraph) zn7OptOver(', '// pcGet',lambda p:once(p,
    'ncNumcoreEncOpts{Workers: pol.workers()}','ncNumcoreEncOpts{Workers:pol.workers(),Window:int64(ma4172Window.Load())}'))
part('func (g *rgGraph) zn7Encode(', '// ---- partitions',lambda p:once(once(p,
    'defer pw.abort()','''defer pw.abort()
    if n:=int(ma4172Piece.Load());n>0{pw.buf=make([]byte,0,n)}'''),
    'ncNumcoreEncOpts{Workers: g.pol.workers()}','ncNumcoreEncOpts{Workers:g.pol.workers(),Window:int64(ma4172Window.Load())}'))
part('func (st *packState) readPackedRecordP(', '// decodePackPayload turns', lambda p:once(p,'return data, buf[rh:], nil','''
if x:=ma4172IO.Load();x!=nil{
    if x.container[sum]{x.containerPacked.Add(int64(loc.stored));x.containerCalls.Add(1)
    }else{x.otherPacked.Add(int64(loc.stored))}
}
return data, buf[rh:], nil'''))
b.write_text(s)
