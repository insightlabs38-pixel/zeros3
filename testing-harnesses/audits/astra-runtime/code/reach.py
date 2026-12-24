"""Diagnostic only. Overlay a candidate engine and the serving lab in a private directory.
Measure eligible whole base units without changing production or using its timings."""
import pathlib,sys
p=pathlib.Path(sys.argv[1])
d=pathlib.Path("testing-harnesses/audits/astra-runtime/code")
s=pathlib.Path("zeros3.go").read_text()
a="// scatter executes n copies, each base unit fetched once."
s=s.replace(a,'''var reach struct {
    parts, dense, bytes, kept, eligible, runs, partial, res, reordered, small, blocks, exact atomic.Int64
    output, window, demand, covered, refused, cleared, fresh, base, reserve, used, denied, evicted, grows, pieces, over, unused, loans, readers, overlap, overlapBytes, replacement, sparseSize atomic.Int64
    copies, mergeable, capacity, groups, grouped, direct, simpleCopy atomic.Int64
}

func (x *authLong) classify(b authBody, id int, size int64, part *authLongPart, cs []authLongCopy) {
    reach.blocks.Add(1)
    reach.bytes.Add(size)
    x.mu.Lock()
    cached:=x.kept[authLongKey{b,int32(id),0}]!=nil
    x.mu.Unlock()
    if cached {reach.kept.Add(size);return}
    if part!=nil{reach.sparseSize.Add(size);reach.parts.Add(part.size);return}
    reach.dense.Add(size)
    if size<64<<10{reach.small.Add(size)}
    var prev authLongCopy
    var pos int64
    nr:=0
    for i,c:=range cs{
        if c.n&authLongRes!=0 {reach.res.Add(size);return}
        if int64(c.src)<pos {reach.reordered.Add(size);return}
        if int64(c.src)>pos {reach.partial.Add(size);return}
        if i==0 || prev.ext!=c.ext || prev.dst+prev.n!=c.dst {nr++}
        pos+=int64(c.n)
        prev=c
    }
    if pos!=size{reach.partial.Add(size);return}
    reach.eligible.Add(size)
    reach.runs.Add(int64(nr))
    if nr==1 {reach.exact.Add(size)}
}

'''+a)
a='us, err := x.produce(b, at, need[:k], parts)'
assert s.count(a)==1
s=s.replace(a,'''if own {
                for j,idx:=range need[:k] {x.classify(b, idx,at[idx+1]-at[idx],parts[j],of(first+idx))}
            }
            '''+a)
def inject(fn, old, new):
    global s
    a=s.index('func '+fn)
    b=s.index('\n}',a)
    assert s[a:b].count(old)==1, fn
    s=s[:a]+s[a:b].replace(old,new)+s[b:]
inject('(p *authScratch) borrow(', 'clear(b)', 'reach.cleared.Add(int64(len(b)))\nclear(b)')
inject('(p *authScratch) borrow(', 'return make([]byte, n)', 'reach.fresh.Add(n)\nreturn make([]byte, n)')
inject('(p *authScratch) output(', 'p.put(b)', 'reach.refused.Add(size)\nreach.replacement.Add(n)\np.put(b)')
inject('(r *authObjReader) piece(', '*buf = r.x.pool.output(r, n)', """
*buf = r.x.pool.output(r, n)
reach.grows.Add(1)
reach.output.Add(int64(len(*buf)))
reach.demand.Add(n)
reach.loans.Add(int64(len(*buf))-n)""")
inject('(r *authObjReader) piece(', '\n\treturn int(n)', """
if r.x!=nil{
    held:=max(int64(0),int64(len(r.buf))-authLongFree)+max(int64(0),int64(len(r.spare))-authLongFree)
reach.over.Add(max(int64(0),held-r.held))
reach.window.Add(int64(len(*buf)))
    reach.used.Add(n)
    reach.pieces.Add(1)
}
return int(n)""")
inject('(r *authObjReader) coverWindows(', 'return false','reach.denied.Add(k)\nreturn false')
inject('(r *authObjReader) close(', 'r.held = 0', """
reach.readers.Add(1)
used:=max(int64(0),int64(len(r.buf))-authLongFree)+max(int64(0),int64(len(r.spare))-authLongFree)
reach.unused.Add(max(int64(0),r.held-used))
reach.reserve.Add(r.held)
reach.covered.Add(max(int64(0),int64(len(r.buf))-authLongFree)+max(int64(0),int64(len(r.spare))-authLongFree))
r.held = 0""")
inject('(x *authLong) produce(', 'p = x.pool.get(n)', 'reach.base.Add(n)\np = x.pool.get(n)')
inject('(x *authLong) produce(', 'x.bytes -=', 'reach.evicted.Add(int64(len(x.kept[x.order[0]])))\nx.bytes -=')
inject('(r *authObjReader) nextOverlapped(', 'next := r.spare[:r.aheadN]', 'next := r.spare[:r.aheadN]\nif r.x!=nil{reach.overlap.Add(1);reach.overlapBytes.Add(int64(len(next)))}')
inject('(x *authLong) pieceSteps(', 'var copies []authLongCopy', """
reach.groups.Add(1)
reach.grouped.Add(int64(j.hi-j.lo))
var copies []authLongCopy""")
inject('(x *authLong) pieceSteps(', 'd.noteFrame(run.first + i)', """
reach.direct.Add(1)
if b[at]==1{reach.simpleCopy.Add(1)}
d.noteFrame(run.first+i)""")
inject('(x *authLong) scatter(', 'end := make([]uint32, in.first[len(in.bases)]+1)', """
for _,cs:=range held {
    reach.copies.Add(int64(len(cs)))
    reach.capacity.Add(int64(cap(cs)))
    for i:=1;i<len(cs);i++ {
        a,b:=cs[i-1],cs[i]
        if a.n&authLongRes==0 && b.n&authLongRes==0 && a.unit==b.unit && a.ext==b.ext &&
           a.dst+a.n==b.dst && a.src+a.n==b.src {reach.mergeable.Add(1)}
    }
}
end:=make([]uint32,in.first[len(in.bases)]+1)""")
(p/'zeros3.go').write_text(s)
t=(d/'serve.go.txt').read_text()
a='report(spec)'
assert t.count(a)==1
fields="parts dense bytes kept eligible runs partial res reordered small blocks exact output window demand covered refused cleared fresh base reserve used denied evicted grows pieces over unused loans readers overlap overlapBytes replacement sparseSize copies mergeable capacity groups grouped direct simpleCopy".split()
t=t.replace('report("setup")','report("setup")'+'\n'+'\n'.join('reach.'+v+'.Store(0)' for v in fields))
t=t.replace(a,a+'''
deadline:=time.Now().Add(2*time.Second)
for l.s.fg.n.Load()!=0 && time.Now().Before(deadline){time.Sleep(time.Millisecond)}
if l.s.fg.n.Load()!=0{t.Fatal("foreground not drained")}
'''+'\nfmt.Printf("units '+' '.join(v+'=%d' for v in fields)+'\\n",'+','.join('reach.'+v+'.Swap(0)' for v in fields)+')')
(p/'reach.go.txt').write_text(t)
