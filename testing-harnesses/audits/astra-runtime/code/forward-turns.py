"""Measure real checked transfers and terminal program references.
A reference can share storage. Never interpret its size as live RSS.
Mode 0 preserves the ordinary top tail list, mode 1 uses CQ."""
from pathlib import Path
import sys
out,src,lab=map(Path,sys.argv[1:])
s=src.read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
names='offered charged passed returned skipped fallback finalRefs finalB'.split()
a='type literalView struct {'
edit(a,'var viewEnabled atomic.Bool\nvar views struct{'+','.join(names)+' atomic.Int64}\n'+a)
a='if x.responseEnd == 0 || x.top != d {'
edit(a,'if !viewEnabled.Load(){return false};'+a)
a='if hi >= x.responseEnd {'
edit(a,a+'\nviews.skipped.Add(p.size())')
a='cost := p.size()'
i=s.index('func (x *authLong) forwardLiteral')
j=s.index(a,i)
s=s[:j]+'views.offered.Add(1)\n'+s[j:]
a='if x.forward.held != 0 || !reserveBudget(&authLongHeld, cost, authLongBudget-pair) {'
edit(a,a+'\n views.fallback.Add(1)')
a='x.forward = literalView{off:'
edit(a,'views.charged.Add(cost)\n'+a)
a='r.viewHeld = view.held'
edit(a,a+'\n views.passed.Add(1); views.returned.Add(int64(len(view.data)))')
a='x.tails = nil'
edit(a,'for _,t:=range x.tails {if t.k.b==x.top {views.finalRefs.Add(1);views.finalB.Add(t.pr.size())}}\n'+a)
(out/'zeros3.go').write_text(s)
s=lab.read_text()
edit('"net/http/httptest"', '"net/http"\n"net/http/httptest"')
edit('ts := httptest.NewServer(srv)', '''var handling sync.WaitGroup
ts:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    handling.Add(1);defer handling.Done()
    srv.ServeHTTP(w,r)
}))''')
edit('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for _,spec:=range strings.Fields(os.Getenv("CASES")){
    for turn,mode:=range "01011010010110"{
        viewEnabled.Store(mode=='1')
        fmt.Printf("turn=%d mode=%c spec=%s\\n",turn,mode,spec)
        '''+'\n'.join('views.'+n+'.Store(0)' for n in names))
edit('bg.Wait()', '''bg.Wait()
    handling.Wait()
    if authLongHeld.Load()!=0 || l.s.pipeStreams.Load()!=0 || authLongBusy.Load()!=0 {t.Fatal("unsettled reservations")}
    fmt.Printf("work '''+' '.join(n+'=%d' for n in names)+'''\\n",'''+','.join('views.'+n+'.Load()' for n in names)+')')
(out/'zeros3_astra_lab_test.go').write_text(s.rstrip()+'\n}\n')
