from pathlib import Path
p=Path(__file__).parent
s=Path('/tmp/zs-resume/studies/2059/final/zeros3.go').read_text()
a='''func gitPhysicalRangePlan(c *repCall, off, n int64) ([]gitPhysicalReadSpan, bool, error) {
	if off < 0 || n < 0 || off > c.Rep.Size || n > c.Rep.Size-off {'''
b='''type gitLayoutBudget struct { limit,end,cost int64 }
var gitSpanCapacityBytes=int64(reflect.TypeOf(gitPhysicalReadSpan{}).Size())
func gitPhysicalRangePlan(c *repCall, off,n int64)([]gitPhysicalReadSpan,bool,error){
    return gitPhysicalRangePlanBound(c,off,n,nil)
}
func gitPhysicalRangePlanBound(c *repCall, off,n int64, all *gitLayoutBudget)([]gitPhysicalReadSpan,bool,error){
    if all==nil && (off<0||n<0||off>c.Rep.Size||n>c.Rep.Size-off){'''
assert s.count(a)==1;s=s.replace(a,b)
a='''if off > end || n > end-off {
		return nil, false, nil
	}'''
b='''if all!=nil {off,n=0,end;all.end=end}
    if off>end||n>end-off{return nil,false,nil}'''
assert s.count(a)==1;s=s.replace(a,b)
a='''var spans []gitPhysicalReadSpan
	add := func(pos, sz int64, id [32]byte, literal []byte) {'''
b='''var spans []gitPhysicalReadSpan
    if all!=nil {
        // One fixed header, at most one entry header per object, and
        // one physical descriptor per declared stream piece. The table
        // is already bounded by gitTable; avoid growing retained geometry
        // when its request cache cannot afford even this upper bound.
        maxSpans:=1+int(count)+len(pieces)
        spanCost:=int64(maxSpans)*gitSpanCapacityBytes
        // Each generated entry header fits within the local 48-byte
        // scratch below; conservatively allow 64 bytes of literal capacity.
        if spanCost+16+int64(count)*64>all.limit{return nil,false,nil}
        spans=make([]gitPhysicalReadSpan,0,maxSpans)
        all.cost=spanCost
    }
    add:=func(pos,sz int64,id [32]byte,literal []byte){'''
assert s.count(a)==1;s=s.replace(a,b)
a='''literal = append([]byte(nil), literal...)
		}
		spans = append(spans, gitPhysicalReadSpan{pos, sz, id, literal})'''
b='''literal = append([]byte(nil), literal...)
            if all!=nil {all.cost+=int64(cap(literal))}
        }
        spans=append(spans,gitPhysicalReadSpan{pos,sz,id,literal})'''
assert s.count(a)==1;s=s.replace(a,b)
a='''return spans, true, nil
}

func gitPhysicalReadRange'''
b='''if all!=nil&&all.cost>all.limit{return nil,false,nil}
    return spans,true,nil
}

func gitPhysicalReadRange'''
assert s.count(a)==1;s=s.replace(a,b)
a='''pieceCap   int64
	// sparse lets'''
b='''pieceCap int64
    gitLayoutBytes int64 // optional request-owned Git geometry class, guarded by pmu
    // sparse lets'''
assert s.count(a)==1;s=s.replace(a,b)
a='''depth  int

	isSource atomic.Int32 // source():'''
b='''depth int

    gitMu sync.Mutex // protects lazy request-owned physical geometry
    gitSeen,gitTried bool
    gitLayout []gitPhysicalReadSpan
    gitLayoutEnd int64

    isSource atomic.Int32 // source():'''
assert s.count(a)==1;s=s.replace(a,b)
anchor='func (b *authRepBody) readSeek(p []byte, off int64)'
assert s.count(anchor)==1
helper='''// buildGitLayout reserves only the existing per-request geometry class
// capacity. A refused optional cache never refuses a read. Reservation
// prevents simultaneous body initializations oversubscribing this class.
func (b *authRepBody) buildGitLayout(call *repCall)([]gitPhysicalReadSpan,int64,error){
    c:=b.c
    c.pmu.Lock()
    available:=c.pieceCap-c.gitLayoutBytes
    if available>0{c.gitLayoutBytes+=available}
    c.pmu.Unlock()
    if available<=0{return nil,0,nil}
    req:=&gitLayoutBudget{limit:available}
    kept:=int64(0)
    defer func(){c.pmu.Lock();c.gitLayoutBytes-=available;c.gitLayoutBytes+=kept;c.pmu.Unlock()}()
    spans,ok,err:=gitPhysicalRangePlanBound(call,0,0,req)
    if err!=nil||!ok{return nil,0,err}
    kept=req.cost
    return spans,req.end,nil
}

// gitSparseRange reuses verified geometry only after a second read of this
// same immutable body. All selected physical chunks still use getExact.
func (b *authRepBody) gitSparseRange(call *repCall,off,want int64,w io.Writer)(bool,error){
    b.gitMu.Lock()
    // A trailer intersection falls back to whole proof. The conservative
    // maximum trailer width here only avoids an unnecessary layout build.
    if b.gitSeen&&!b.gitTried&&want>0&&off+want<=b.rec.Size-32{
        b.gitTried=true
        layout,end,err:=b.buildGitLayout(call)
        if err!=nil{b.gitMu.Unlock();return true,err}
        b.gitLayout,b.gitLayoutEnd=layout,end
    }
    b.gitSeen=true
    layout,end:=b.gitLayout,b.gitLayoutEnd
    b.gitMu.Unlock()
    if layout!=nil&&off<=end&&want<=end-off{
        first:=sort.Search(len(layout),func(i int)bool{return layout[i].off+layout[i].n>off})
        last:=sort.Search(len(layout),func(i int)bool{return layout[i].off>=off+want})
        if first>last{return true,repGTcorrupt("cached physical range order")}
        return true,gitPhysicalReadRange(call,layout[first:last],off,want,w)
    }
    read,err:=repRangeCached(call,off,want)
    if err!=nil{return true,err}
    if read==nil{return false,nil}
    return true,read(w)
}

'''
s=s.replace(anchor,helper+anchor)
a='''case repKindModel:
		// DF110 (F32 M2c): a model base serves the sparse requests of a served range read;'''
b='''case repKindGit:
        if !b.c.sparse{b.noSeek=true;return 0,false,nil}
        ok,err:=b.gitSparseRange(call,off,want,repAppendWriter{&buf})
        if err!=nil{return 0,true,err}
        if !ok{return 0,false,nil}
    '''+a
assert s.count(a)==1;s=s.replace(a,b)
(p/'working.go').write_text(s)
