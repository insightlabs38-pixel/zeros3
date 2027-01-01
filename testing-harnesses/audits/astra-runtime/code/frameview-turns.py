"""0 and 3 ordinary. 1 uses EO, 2 uses EQ. Charged bytes are cumulative.
Count actual handoffs to different readers separately from self hits.
Check that the directory empties before resetting the store."""
from pathlib import Path
import sys
out,src,lab=map(Path,sys.argv[1:])
s=src.read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
names='offers lookups reused self usedSpan filled ahead wire inflated ownB peerB stagedB deliveryB chargedB refused'.split()
edit('type liveXD struct {','var loanMode atomic.Int32\nvar tally struct{'+','.join(names)+' atomic.Int64}\ntype liveXD struct {')
a='if f.mode == xdModeDeflate && f.span >= x.c.pc.budget/8'
edit(a,'if (loanMode.Load()==1||loanMode.Load()==2)&&f.mode==xdModeDeflate&&f.span >= x.c.pc.budget/8')
edit('tail.ticket = x.presentLive(ticketKey, pr)','''tail.ticket=x.presentLive(ticketKey,pr)
 if tail.ticket!=nil{tally.offers.Add(1)}''')
edit('pr = x.borrowLive(ticketKey)','''if loanMode.Load()==1||loanMode.Load()==2{
    tally.lookups.Add(1)
    pr=x.borrowLive(ticketKey)
    if pr!=nil{
       x.mu.Lock()
       local:=slices.ContainsFunc(x.tails,func(t authLongTail)bool{return t.k== (authLongKey{d,u.frame,u.seg})})
       x.mu.Unlock()
       if local{tally.self.Add(1)}else{tally.reused.Add(1);tally.usedSpan.Add(pr.span)}
    }
 }''')
a='func (r *authObjReader) relay(staged bool) bool {'
edit(a,a+'if loanMode.Load()!=2{return false}')
edit('if p == nil {\n\t\t// A whole read','peerView:=p==nil; if p==nil{\n // A whole read')
edit('if !r.coverWindows(charge, peer) {','if !r.coverWindows(charge,peer){tally.refused.Add(1)')
edit('r.view = &frameView{data: b[r.off-pos : hi : hi], charge: charge}', '''r.view=&frameView{data:b[r.off-pos:hi:hi],charge:charge}
    nview:=int64(len(r.view.data))
    tally.chargedB.Add(charge)
    if peerView{tally.peerB.Add(nview)}else{tally.ownB.Add(nview)}
    if staged{tally.stagedB.Add(nview)}''')
edit('b := l.data\n\tl.data = nil','b:=l.data;l.data=nil;tally.deliveryB.Add(int64(len(b)))')
a='func (r *authObjReader) fill(buf []byte, off int64) error {'
edit(a,a+'tally.filled.Add(int64(len(buf)))')
edit('next := r.spare[:n]', 'tally.ahead.Add(int64(n));next:=r.spare[:n]')
a='p, err := xdLowerFrame(&d.hdr, i, buf, func(segs []xdDictSeg) ([]byte, error) { return x.dict(d, segs) })'
edit(a,a+'''
    if err==nil&&p!=nil&&f.mode==xdModeDeflate&&f.span>=2<<20{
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
    for _,slot:=range l.s.xdprogs.live{if slot!=nil{t.Fatal("still advertised")}}
    if authLongHeld.Load()!=0 || l.s.pipeStreams.Load()!=0 || authLongBusy.Load()!=0 {t.Fatal("unsettled reservations")}
    if l.s.win.Load().collecting.Load()!=0 {t.Fatal("collector not closed")}
    fmt.Printf("work '''+' '.join(n+'=%d' for n in names)+'''\\n",'''+','.join('tally.'+n+'.Load()' for n in names)+')')
(out/'zeros3_astra_lab_test.go').write_text(s.rstrip()+'\n}\n}\n')
