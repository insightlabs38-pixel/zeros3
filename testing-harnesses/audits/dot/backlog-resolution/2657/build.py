from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='func (g *rgGraph) apply(ctx context.Context, e *rgEval, rep *OptimizeReport) error {'
assert s.count(a)==1
s=s.replace(a,'''// retainSelectedIndexes narrows the planning-phase accelerator to the only
// immutable bases a changed selected delta may re-encode. Every lookup can
// still rebuild an index; no selected program or authority depends on it.
func (g *rgGraph) retainSelectedIndexes(e *rgEval) {
 c:=g.xidx
 if c==nil{return}
 c.mu.Lock()
 defer c.mu.Unlock()
 if len(c.order)==0{return}
 needed:=make(map[[32]byte]bool,len(c.order))
 for i,nd:=range g.nodes{
  if e.sel[i]==nd.curOpt||e.req[i]==0&&!nd.live{continue}
  o:=e.opt(int32(i))
  if o.kind!=rgDelta{continue}
  for _,b:=range o.bases{sha:=g.nodes[b].sha;if c.m[sha]!=nil{needed[sha]=true}}
  for _,b:=range o.enc{sha:=g.nodes[b].sha;if c.m[sha]!=nil{needed[sha]=true}}
 }
 c.order=slices.DeleteFunc(c.order,func(sha [32]byte)bool{
  if needed[sha]{return false}
  c.used-=c.m[sha].cost
  delete(c.m,sha)
  return true
 })
}

'''+a+'\n g.retainSelectedIndexes(e)')
p.write_text(s)
