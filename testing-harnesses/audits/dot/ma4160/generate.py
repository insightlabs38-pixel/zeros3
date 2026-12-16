from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:])
s=a.read_text()
def edit(start,stop,old,new):
    global s
    i=s.index(start)
    j=s.index(stop,i+len(start))
    t=s[i:j]
    assert t.count(old)==1,old
    s=s[:i]+t.replace(old,new)+s[j:]

edit("type repZShistory struct","// exec runs the sequences",
     "total  int64 // bytes","shortFrame int64 // nonzero only for a complete replay with checked short span\n total  int64 // bytes")
edit("func (h *repZShistory) reserve(","// exec runs the sequences",
     "nb := make([]byte, keep, need+min(h.window, 16<<20)+4*repZSmaxBlock)",
     """reserve:=need+min(h.window,16<<20)+4*repZSmaxBlock
     if h.shortFrame>=need&&reserve>h.shortFrame{reserve=h.shortFrame}
     nb:=make([]byte,keep,reserve)""")
edit("func repZSnewMatchModelSpan(","func (m *repZSmatchModel) hash(",
     "if window <= 0 || window > repZSmodelMaxWindow {",
     """return repZSnewMatchModelBounded(window,span,0)
}

func repZSnewMatchModelBounded(window,span,complete int64)*repZSmatchModel{
    if window <= 0 || window > repZSmodelMaxWindow {""")
edit("func repZSnewMatchModelBounded(","func (m *repZSmatchModel) hash(",
     "for int64(size) < min(window, max(span, 0))+2*repZSmaxBlock {",
     """slots:=min(window,max(span,0))+2*repZSmaxBlock
     // Complete frame positions are in [0, complete); there is no need
     // for block slack to avoid aliasing if every index remains distinct.
     // A partial restart has an unknown absolute span and takes the
     // existing larger ring.
     if complete>0{slots=min(slots,complete)}
     for int64(size)<slots {""")
edit("func repZSReplayObserved(","// Port source: zeros3-z3/zstdz3/skeleton.go",
     "rf.model = repZSnewMatchModel(fh.window)",
     """const shortLimit int64=1<<20
     var complete int64
     for _,blk:=range f.Blocks{
        complete+=int64(blk.DecLen)
        if complete>shortLimit{complete=0;break}
     }
     rf.model=repZSnewMatchModelBounded(fh.window,fh.window,complete)
     if rf.model!=nil{rf.hist.shortFrame=complete}""")
b.write_text(s)
