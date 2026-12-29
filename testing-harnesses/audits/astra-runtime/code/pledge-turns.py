"""0 DG, 1 DG dropping ordinary or grouped residents before staging,
2 DJ including cross-reader outstanding offers. Each ordered three-
request-size sequence starts with fresh window, program and chunk caches."""
from pathlib import Path
import sys
out,src,lab,control=map(Path,sys.argv[1:])
s=src.read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
names='lowered wire decoded covers plans derived attempted admitted eligible refund booked released whole'.split()
a='type winStaging [winShards]int64'
edit(a,'var preflight atomic.Int32\nvar booking struct{'+','.join(names)+' atomic.Int64}\n'+a)
# Preserve the local per-request plan for whole admissions in both controls.
old=control.read_text()
a='func (a *servedOutput) offer(f xdFrame, pr *xdProg) {'
i=old.index(a)
body=old[i:old.index('\n}',i)+2].replace(') offer(',') localOffer(')
edit(a,body+'\n'+a+'\nif preflight.Load()!=2 {a.localOffer(f,pr);return}')
edit('a.c.unstage(&a.staging)','if preflight.Load()==2 {a.c.unstage(&a.staging)}')
a='r.derived && size == spanSize'
edit('if '+a+' {','if '+a+' {booking.eligible.Add(size)}; if preflight.Load()!=0 && '+a+' {')
a='if cost > c.budget/winShards-sh.tot-c.staged[i].Load() {'
edit(a,'if preflight.Load()==1{return true};'+a)
edit('p[i] += cost','p[i]+=cost;booking.booked.Add(cost);if whole{booking.whole.Add(cost)}')
edit('c.staged[i].Add(-n)','c.staged[i].Add(-n);booking.released.Add(n)')
edit('r.held -= refund','r.held-=refund;booking.refund.Add(refund)')
a='if hit := c.covered(sm.sha, rng); hit != nil {'
edit(a,a+'\nbooking.covers.Add(1)')
a='r.again, r.held = true, n\n\t\tif r.rng.start >= 0'
edit(a,'booking.plans.Add(1);'+a)
a='func (r *longReader) finishInterior() {'
edit(a,a+'\nif r.derived{booking.derived.Add(1)}')
a='r.c.keepOutput(k, b, r.born)'
edit(a,'booking.attempted.Add(int64(len(b)));if '+a+'{booking.admitted.Add(int64(len(b)))}')
i=s.index('func (c *winCache) keepOutput(')
j=s.index('\n}',i)
body=s[i:j]
assert body.count('return')==1
edit(body,body.replace('born int64) {','born int64) bool {').replace('return','return false')+'\nreturn true')
a='p, err := xdLowerMarked(&d.hdr, i, buf, func(segs []xdDictSeg) ([]byte, error) { return x.dict(d, segs) }, marks)'
edit(a,a+'''
        if err==nil && f.mode==xdModeDeflate && f.span>2<<20 && len(p.rel)==1 && p.tag[0]==0{
            booking.lowered.Add(1)
            booking.wire.Add(f.plen)
            booking.decoded.Add(int64(len(p.data)))
        }''')
a='b := a.expand(src, lo, last)'
edit(a,a+'\nbooking.wire.Add(f.plen); if b!=nil{booking.decoded.Add(int64(end-start))}')
(out/'zeros3.go').write_text(s)
s=lab.read_text()
edit('"net/http/httptest"', '"net/http"\n"net/http/httptest"')
edit('ts := httptest.NewServer(srv)', '''var handling sync.WaitGroup
ts:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    handling.Add(1);defer handling.Done()
    srv.ServeHTTP(w,r)
}))''')
edit('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for turn,mode:=range "012012120201210102021"{
    preflight.Store(int32(mode-'0'))
    l.s.SetWindowCache(l.s.win.Load().budget)
    l.s.ccache.purge()
    l.s.xdprogs.purge()
    for _,spec:=range strings.Fields(os.Getenv("CASES")){
        fmt.Printf("turn=%d mode=%c spec=%s\\n",turn,mode,spec)
        '''+'\n'.join('booking.'+n+'.Store(0)' for n in names))
edit('bg.Wait()', '''bg.Wait()
    handling.Wait()
    if authLongHeld.Load()!=0 || l.s.pipeStreams.Load()!=0 || authLongBusy.Load()!=0 {t.Fatal("unsettled reservations")}
    wc:=l.s.win.Load()
    for i:=range wc.staged{if wc.staged[i].Load()!=0{t.Fatal("unsettled offers",i)}}
    if wc.collecting.Load()!=0 {t.Fatal("collector not closed")}
    fmt.Printf("work '''+' '.join(n+'=%d' for n in names)+'''\\n",'''+','.join('booking.'+n+'.Load()' for n in names)+')')
(out/'zeros3_astra_lab_test.go').write_text(s.rstrip()+'\n}\n')
