from pathlib import Path
import difflib
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func authRefine(');b=s.index('// bestDelta',a)
origin=s[a:b]
replacement='''func authRefine(ops []dwDcoreOp, x *dwDcoreIndex, newBase int) ([]dwDcoreOp, int64) {
 if len(ops)==0 {return []dwDcoreOp{},0}
 var out []dwDcoreOp
 var inline [8]dwDcoreOp
 buf:=inline[:0]
 var saved int64
 for i, op:=range ops {
  if op.Base >=0 || op.N<int64(x.p.Window+x.p.MinCopy) {
   if out!=nil {out=append(out,op)}
   continue
  }
  buf=x.matchLocalInto(op.Lit,0,buf[:0])
  // A single literal is unchanged only for the canonical input shape.
  if len(buf)==1 && buf[0].Base<0 && op.Base==-1 && op.Off==0 && op.N==buf[0].N {
   if out!=nil {out=append(out,op)}
   continue
  }
  if out==nil {out=append(make([]dwDcoreOp,0,len(ops)),ops[:i]...)}
  for _,r:=range buf {
   if r.Base>=0 {
    out=append(out,dwDcoreOp{TPos:op.TPos+r.TPos,N:r.N,Base:newBase,Off:r.Off})
    saved+=r.N
   } else {
    out=append(out,dwDcoreOp{TPos:op.TPos+r.TPos,N:r.N,Base:-1,Lit:r.Lit})
   }
  }
 }
 if out==nil {return ops,saved}
 return out,saved
}

'''
m=s[:a]+replacement+s[b:]
old='''func (x *dwDcoreIndex) MatchLocal(t []byte, loc int) []dwDcoreOp {
	w := x.p.Window
	var ops []dwDcoreOp'''
new='''func (x *dwDcoreIndex) MatchLocal(t []byte, loc int) []dwDcoreOp {
 return x.matchLocalInto(t,loc,nil)
}

func (x *dwDcoreIndex) matchLocalInto(t []byte, loc int, ops []dwDcoreOp) []dwDcoreOp {
	w := x.p.Window'''
assert m.count(old)==1
m=m.replace(old,new)
a=m.index('func (g *rgGraph) memOpts(');b=m.index('// wparams',a)
g=m[a:b]
for old,new in [
 ('est int64','est, lit int64'),
 ('est  int64','est, lit int64'),
]:
 if old in g:
  assert g.count(old)==1;g=g.replace(old,new);break
else:raise AssertionError("single fields")
old='singles = append(singles, single{u, xdSrc{un.sha, b}, x, best, dwDcoreEstimateProgram(best, dwDcoreEstimateOpts{}).Est})'
new='e:=dwDcoreEstimateProgram(best,dwDcoreEstimateOpts{})\n\t\t\t\tsingles = append(singles, single{u, xdSrc{un.sha, b}, x, best, e.Est,e.Stats.LitBytes})'
assert g.count(old)==1
g=g.replace(old,new)
old='lit := dwDcoreEstimateProgram(ops, dwDcoreEstimateOpts{}).Stats.LitBytes'
assert g.count(old)==1
g=g.replace(old,'lit := singles[0].lit')
m=m[:a]+g+m[b:]
(p/'clean.go.txt').write_text(m)
m=m.replace('lit := singles[0].lit','''lit:=singles[0].lit
 ma1033Graph.Add(1)
 if ma1033Mode.Load()&1==0 {lit=dwDcoreEstimateProgram(ops,dwDcoreEstimateOpts{}).Stats.LitBytes}
''',1)
old='func authRefine(ops []dwDcoreOp, x *dwDcoreIndex, newBase int) ([]dwDcoreOp, int64) {'
assert m.count(old)==1
m=m.replace(old,old+'''
 ma1033Refines.Add(1)
 if ma1033Mode.Load()&2==0 {return ma1033OldRefine(ops,x,newBase)}
''',1)
a=m.index('buf=x.matchLocalInto')
m=m[:a]+m[a:].replace('buf=x.matchLocalInto(op.Lit,0,buf[:0])','if ma1033Mode.Load()&4!=0 {buf=x.matchLocalInto(op.Lit,0,buf[:0])} else {buf=x.Match(op.Lit)}',1)
(p/'src'/'zeros3.go').write_text(m)
(p/'src'/'ma1033_old_test.go').write_text('package main\n\n'+origin.replace('authRefine(','ma1033OldRefine(',1))
