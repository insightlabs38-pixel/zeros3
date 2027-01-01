"""Measure what the native loan actually replaces on a shared executable.
0 and 3 use ordinary output, 1 lends only on demand,
2 also checks before scheduling the fill. Keep primed-reader lifetime identical."""
from pathlib import Path
import sys
out,src,lab=map(Path,sys.argv[1:])
s=src.read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
names='tries busy fits missing denied lent backing sent copied replaced filled ahead wire inflated staged peers'.split()
edit('type literalLoan struct {','var loanMode atomic.Int32\nvar tally struct{'+','.join(names)+' atomic.Int64}\ntype literalLoan struct {')
edit('r.lendLiteral(false)','(loanMode.Load()==1||loanMode.Load()==2) && r.lendLiteral(false)')
edit('r.lendLiteral(true)','loanMode.Load()==2 && r.lendLiteral(true)')
a='if r.ahead != nil || !ahead && r.hashed != nil || r.failed != nil || !ahead && r.spare != nil || r.solo {'
edit(a,'tally.tries.Add(1);'+a+'tally.busy.Add(1)')
edit('var loan literalLoan','tally.fits.Add(1);var loan literalLoan')
a='if len(b) != servedPart || cap(b) != servedPart {'
edit(a,a+'tally.missing.Add(1)')
a='if !r.coverWindows(hi-lo, peer) {'
edit(a,a+'tally.denied.Add(1)')
edit('*r.loan = loan','*r.loan=loan;tally.lent.Add(stop-r.off);tally.backing.Add(hi-lo);if ahead{tally.staged.Add(stop-r.off);tally.peers.Add(peer)}')
edit('l.pieces[l.at] = nil','l.pieces[l.at]=nil;tally.sent.Add(int64(len(b)))')
a='copy(e.p[start-e.off:min(hi, off+n)-e.off], p[start-off:])'
edit(a,'tally.copied.Add(int64('+a+'))')
a='if a.lookupOnly {\n\t\ta.mu.Lock()'
i=s.index(a,s.index('func (a *servedOutput) hit('))
s=s[:i]+'tally.replaced.Add(hi-lo);'+s[i:]
a='func (r *authObjReader) fill(buf []byte, off int64) error {'
edit(a,a+'tally.filled.Add(int64(len(buf)))')
edit('next := r.spare[:n]', 'tally.ahead.Add(int64(n));next:=r.spare[:n]')
a='p, err := xdLowerFrame(&d.hdr, i, buf, func(segs []xdDictSeg) ([]byte, error) { return x.dict(d, segs) })'
edit(a,a+'''
    if err==nil&&f.mode==xdModeDeflate&&f.span>2<<20{
        tally.wire.Add(f.plen)
        tally.inflated.Add(int64(len(p.data)))
    }''')
(out/'zeros3.go').write_text(s)
s=lab.read_text()
edit('"net/http/httptest"', '"net/http"\n"net/http/httptest"')
edit('ts := httptest.NewServer(srv)', '''var handling sync.WaitGroup
ts:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    handling.Add(1);defer handling.Done()
    srv.ServeHTTP(w,r)
}))''')
edit('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''
    for order,perm:=range []string{"0132","1203","2310","3021","2310","3021","0132","1203"}{
        for turn,mode:=range perm{
            loanMode.Store(int32(mode-'0'))
            l.s.SetWindowCache(l.s.win.Load().budget)
            l.s.ccache.purge()
            l.s.xdprogs.purge()
            for step,spec:=range strings.Fields(os.Getenv("CASES")){
                fmt.Printf("order=%d turn=%d mode=%c step=%d spec=%s\\n",order,turn,mode,step,spec)
                '''+'\n'.join('tally.'+n+'.Store(0)' for n in names))
edit('bg.Wait()', '''bg.Wait()
    handling.Wait()
    if authLongHeld.Load()!=0 || l.s.pipeStreams.Load()!=0 || authLongBusy.Load()!=0 {t.Fatal("unsettled reservations")}
    if l.s.win.Load().collecting.Load()!=0 {t.Fatal("collector not closed")}
    fmt.Printf("work '''+' '.join(n+'=%d' for n in names)+'''\\n",'''+','.join('tally.'+n+'.Load()' for n in names)+')')
(out/'zeros3_astra_lab_test.go').write_text(s.rstrip()+'\n}\n}\n')
