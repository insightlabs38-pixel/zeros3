"""Independent plan-known apply-only cache admissions. No authority or encoder changes."""
from pathlib import Path
import sys
source,out,mode=sys.argv[1:]
s=Path(source).read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b,1)
if mode not in ("dead","future","guarded","stock"):raise ValueError(mode)
if mode!="stock":
    edit("budget int64\n\tused   int64\n\tm      map[[32]byte]*authIdxEnt",
      "budget int64\n\tused   int64\n\tapplyAdvice *rgApplyIndexAdvice\n\tm      map[[32]byte]*authIdxEnt")
    edit("e := c.m[sha]\n\tif e == nil {", """if a:=c.applyAdvice;a!=nil {a.observe(sha)}
 e := c.m[sha]
 if e == nil {""")
    edit('''		if e.cost > c.budget {
			delete(c.m, sha)
			return
		}
		for c.used+e.cost > c.budget {
			old := c.order[0]
			c.order = c.order[1:]
''','''		if e.cost > c.budget {
			delete(c.m, sha)
			return
		}
 a:=c.applyAdvice
 if a!=nil && a.valid && !a.admit(sha,e.cost,c) {
  delete(c.m,sha)
  return
 }
		for c.used+e.cost > c.budget {
   at:=0
   if a!=nil && a.valid {at=a.victim(c.order)}
			old := c.order[at]
   if at==0 {c.order=c.order[1:]} else {c.order=slices.Delete(c.order,at,at+1)}
''')
    edit('''	slices.SortFunc(changed, func(a, b int32) int {
		return cmp.Or(cmp.Compare(e.depth(a), e.depth(b)), bytes.Compare(g.nodes[a].sha[:], g.nodes[b].sha[:]))
	})
	state := map[int32]string{}''','''	slices.SortFunc(changed, func(a, b int32) int {
		return cmp.Or(cmp.Compare(e.depth(a), e.depth(b)), bytes.Compare(g.nodes[a].sha[:], g.nodes[b].sha[:]))
	})
 if g.xidx!=nil && !g.pol.RetainDeltaPlans && !g.pol.FastReencode && len(changed)>=32 {
  g.xidx.applyAdvice=g.applyIndexAdvice(e,changed)
  defer func(){g.xidx.applyAdvice=nil}()
 }
	state := map[int32]string{}''')
    edit("func (g *rgGraph) writeBlob(ctx context.Context, blob []byte, ends []int) ([]authPiece, error) {", '''
// rgApplyIndexAdvice is local to serial publication and its joined preparation
// workers. Cache lock serializes advisory reads and progress. Unexpected
// index requests shut advice off, not encoding or validation.
type rgApplyIndexAdvice struct {
 nextUse map[[32]byte][]int
 at int
 valid bool
}

func (g *rgGraph) applyIndexAdvice(e *rgEval, changed []int32) *rgApplyIndexAdvice {
 const limit=1<<16
 if len(changed)>limit {return nil}
 q:=make(map[[32]byte][]int,min(len(changed),limit/2))
 next:=0
 for _,v:=range changed {
  o:=e.opt(v)
  if o.kind!=rgDelta||o.win||o.sparse {continue}
  order:=o.enc
  if order==nil {order=o.bases}
  if len(order)>1 && o.union {continue}
  for _,u:=range order {
   next++
   if next>limit {return nil}
   sha:=g.nodes[u].sha
   q[sha]=append(q[sha],next)
  }
 }
 if next<32{return nil}
 return &rgApplyIndexAdvice{nextUse:q,valid:true}
}
func(a *rgApplyIndexAdvice)observe(sha [32]byte){
 if !a.valid{return}
 q:=a.nextUse[sha]
 if len(q)==0 {a.valid=false;return}
 if rgApplyLagLimit!=0 && (q[0]-a.at-1>rgApplyLagLimit || q[0]-a.at-1 < -rgApplyLagLimit) {
  a.valid=false
  return
 }
 a.nextUse[sha]=q[1:]
 a.at++
}
const rgApplyFuture=MODE
const rgApplyLagLimit=LAG
func(a *rgApplyIndexAdvice)next(sha [32]byte) int {
 q:=a.nextUse[sha]
 if len(q)==0 || rgApplyFuture && q[0]>a.at+128 {return 0}
 return max(q[0],a.at+1)
}
func(a *rgApplyIndexAdvice)admit(sha [32]byte,n int64,c *authIdxCache)bool{
 next:=a.next(sha)
 if next==0 {return false}
 if !rgApplyFuture {return true}
 free:=c.budget-c.used
 for _,old:=range c.order{
  if free>=n{return true}
  t:=a.next(old)
  if t==0||t>=next{free+=c.m[old].cost}
 }
 return free>=n
}
func(a *rgApplyIndexAdvice)victim(order [][32]byte)int{
 at,future:=0,-1
 for i,old:=range order{
  t:=a.next(old)
  if t==0{return i}
  if rgApplyFuture && t>future {at,future=i,t}
 }
 return at
}

func (g *rgGraph) writeBlob(ctx context.Context, blob []byte, ends []int) ([]authPiece, error) {'''.replace("MODE",str(mode in ("future","guarded")).lower()).replace("LAG",str(64 if mode=="guarded" else 0)))
Path(out).write_text(s)
