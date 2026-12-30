"""0 BJ, 1 DI with late price observed only, 2 DT. Include early
offers and late suffix offers to ordinary keepSpan. Cache counters
show actual admits and evictions separately. No response buffering."""
from pathlib import Path
import sys
out,src,lab=map(Path,sys.argv[1:])
s=src.read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
names='covers probes edges copied eligible possible replaced waiting crossed late early suffix offered wire materialized'.split()
a='func (a *servedOutput) blocks(e authLongExt, lo, hi int64) bool {'
edit(a,'var tileMode atomic.Int32\nvar tiles struct{'+','.join(names)+' atomic.Int64}\n'+a+'''
    start:=lo
    var checks,partial int64
    defer func(){tiles.probes.Add(checks); tiles.edges.Add(partial);tiles.copied.Add(start-lo)}()''')
a='p, _ := a.c.checkedSpan(spanKey(a.tag, base/spanSize), false)'
edit(a,'checks++;'+a)
a='copy(e.p[at-e.off:end-e.off], p)\n\t\t}\n\t\tat = end'
edit(a,'partial++;'+a.replace('at = end','start=end; at=end'))
a='for off := max(f.tpos, lo-lo%servedPart); off < hi; {'
edit(a,'mixed:=false;'+a)
a='''} else if !a.lookupOnly || !a.blocks(e, start, end) {
			return false
		}'''
edit(a,'''}else{
    if !a.lookupOnly{return false}
    if !mixed{tiles.eligible.Add(hi-lo);mixed=true}
    if tileMode.Load()==0 || !a.blocks(e,start,end){return false}
    }''')
a='if a.lookupOnly {\n\t\ta.mu.Lock()'
edit(a,'''if mixed{
    tiles.possible.Add(hi-lo)
    tiles.replaced.Add(hi-lo)
    }
    '''+a)
a='if hit := c.covered(sm.sha, rng); hit != nil {'
edit(a,a+'\ntiles.covers.Add(1)')
a='p, err := xdLowerFrame(&d.hdr, i, buf, func(segs []xdDictSeg) ([]byte, error) { return x.dict(d, segs) })'
edit(a,a+'''
    if err==nil&&f.mode==xdModeDeflate&&f.span>2<<20{
        tiles.wire.Add(f.plen)
        tiles.materialized.Add(int64(len(p.data)))
    }''')
a='r.tryInterior(seen)'
edit(a,a+';if r.again{tiles.early.Add(1)}')
a='r.reconsider = lo == rng.start && hi > lo && r.waited < r.interiorCost()'
edit(a,a+';if r.reconsider{tiles.waiting.Add(1)}')
a='r.startSuffix()'
edit(a,'''if r.waited>=r.interiorCost(){
    tiles.crossed.Add(1)
    if tileMode.Load()==2{
        r.startSuffix()
        if r.again{tiles.late.Add(1); r.labLate=true}
    }else{r.reconsider=false}
}''')
a='type longReader struct {'
edit(a,a+' labLate bool')
a='r.c.keepSpan(spanKey(r.sm.sha, i), b, false)'
edit(a,'''tiles.offered.Add(int64(len(b)))
    if r.labLate{tiles.suffix.Add(int64(len(b)))}
    '''+a)
(out/'zeros3.go').write_text(s)
s=lab.read_text()
edit('"net/http/httptest"', '"net/http"\n"net/http/httptest"')
edit('ts := httptest.NewServer(srv)', '''var handling sync.WaitGroup
ts:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    handling.Add(1);defer handling.Done()
    srv.ServeHTTP(w,r)
}))''')
edit('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for turn,mode:=range "012012120201210102021"{
    tileMode.Store(int32(mode-'0'))
    l.s.SetWindowCache(l.s.win.Load().budget)
    l.s.ccache.purge()
    l.s.xdprogs.purge()
    for _,spec:=range strings.Fields(os.Getenv("CASES")){
        fmt.Printf("turn=%d mode=%c spec=%s\\n",turn,mode,spec)
        '''+'\n'.join('tiles.'+n+'.Store(0)' for n in names))
edit('bg.Wait()', '''bg.Wait()
    handling.Wait()
    if authLongHeld.Load()!=0 || l.s.pipeStreams.Load()!=0 || authLongBusy.Load()!=0 {t.Fatal("unsettled reservations")}
    if l.s.win.Load().collecting.Load()!=0 {t.Fatal("collector not closed")}
    fmt.Printf("work '''+' '.join(n+'=%d' for n in names)+'''\\n",'''+','.join('tiles.'+n+'.Load()' for n in names)+')')
(out/'zeros3_astra_lab_test.go').write_text(s.rstrip()+'\n}\n')
