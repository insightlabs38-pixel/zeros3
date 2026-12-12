from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func newRGEvalLive(');b=s.index('func (e *rgEval) opt(',a);q=s[a:b]
sig='func newRGEvalLive(g *rgGraph, sel []int32, live []bool) *rgEval {'
assert q.count(sig)==1
q=q.replace(sig,sig+'''
    return ma2173Eval(g,sel,live,false,false)
}

func ma2173Survivor(g *rgGraph,sel []int32,live []bool) *rgEval {
    mode:=ma2173Mode.Load()
    return ma2173Eval(g,sel,live,mode&1!=0,mode&2!=0)
}

func ma2173Eval(g *rgGraph,sel []int32,live []bool,omitReads,omitUsers bool) *rgEval {''')
old='''e := &rgEval{g: g, sel: make([]int32, n), req: make([]int32, n), ref: slices.Clone(g.ext), users: make([][]int32, n), live: live,
		metaOf: make([]int64, n), wrOf: make([]int64, n), rc: make([]float64, n), rcOK: make([]bool, n), wh: make([]float64, n), queued: make([]bool, n), dep: make([]int8, n), depOK: make([]bool, n), tmp: newRGTouch()}'''
assert q.count(old)==1
q=q.replace(old,'''e:=&rgEval{g:g,sel:make([]int32,n),req:make([]int32,n),ref:slices.Clone(g.ext),live:live,
        metaOf:make([]int64,n),wrOf:make([]int64,n)}
    if !omitUsers {e.users=make([][]int32,n)}
    if !omitReads {
       e.rc,e.rcOK,e.wh=make([]float64,n),make([]bool,n),make([]float64,n)
       e.queued,e.dep,e.depOK=make([]bool,n),make([]int8,n),make([]bool,n)
       e.tmp=newRGTouch()
    }''')
old='''for i := range g.nodes {
		e.dirty, e.queued[i] = append(e.dirty, int32(i)), true
	}'''
assert q.count(old)==1
q=q.replace(old,'''if !omitReads {
       for i:=range g.nodes {e.dirty,e.queued[i]=append(e.dirty,int32(i)),true}
    }''')
s=s[:a]+q+s[b:]
old='e.surv = newRGEvalLive(g, sel, g.survivorMask())'
assert s.count(old)==1
s=s.replace(old,'e.surv = ma2173Survivor(g,sel,g.survivorMask())')
old='sv = newRGEvalLive(g, e.sel, mask)'
assert s.count(old)==1
s=s.replace(old,'sv = ma2173Survivor(g,e.sel,mask)')
old='e.users[b] = slices.DeleteFunc(e.users[b], func(u int32) bool { return u == v })'
assert s.count(old)==1
s=s.replace(old,'if e.users!=nil {'+old+'}')
old='e.users[b] = append(e.users[b], v)'
assert s.count(old)==1
s=s.replace(old,'if e.users!=nil {'+old+'}')
p.write_text(s+'\nvar ma2173Mode atomic.Int32\n')
