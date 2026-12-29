"""Compare CQ policy, CS, DG through complete ordered sequences.
Reset the three data caches between sequences only. Other runtime
state and the device page cache remain warm. Each turn has fresh
exact signed reads. A cover counts whole-range hits, not span hits."""
from pathlib import Path
import sys
out,src,lab=map(Path,sys.argv[1:])
s=src.read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
names='lowered fullWire fullDecoded savedIndex seekWire sought returned expanded failed carried carryCharge passed fullBusy covers plans derived attempted admitted'.split()
a='type xdRestart struct {'
edit(a,'var seekEnabled atomic.Int32\nvar seeks struct{'+','.join(names)+' atomic.Int64}\n'+a)
a='pc.restartBytes += cost'
edit(a,a+'\nseeks.savedIndex.Add(cost)')
a='b := a.expand(src, lo, last)'
edit(a,'''seeks.seekWire.Add(f.plen)
    b := a.expand(src,lo,last)
    if b==nil {seeks.failed.Add(1)} else {
        seeks.sought.Add(1)
        seeks.returned.Add(last-lo)
        seeks.expanded.Add(int64(end-start))
    }''')
a='if f.mode == xdModeDeflate && f.span > pc.budget/8 && f.span <= authLongWindow && f.span > xdStride {'
edit(a,'if seekEnabled.Load()!=0 && '+a[3:])
a='func (x *authLong) seekLiteral(d *authDeltaBody, u authLongUnit, f xdFrame, e authLongExt) (bool, error) {'
edit(a,a+'\nif seekEnabled.Load()==0{return false,nil}')
a='if r.interior && out.indexUsed {'
edit(a,'if seekEnabled.Load()==2 && r.interior && out.indexUsed {')
a='if hit := c.covered(sm.sha, rng); hit != nil {'
edit(a,a+'\nseeks.covers.Add(1)')
a='r.again, r.held = true, n\n\t\tif r.rng.start >= 0'
edit(a,'seeks.plans.Add(1);'+a)
a='func (r *longReader) finishInterior() {'
edit(a,a+'\nif r.derived{seeks.derived.Add(1)}')
a='r.c.keepOutput(k, b, r.born)'
edit(a,'seeks.attempted.Add(int64(len(b)));if '+a+'{seeks.admitted.Add(int64(len(b)))}')
i=s.index('func (c *winCache) keepOutput(')
j=s.index('\n}',i)
body=s[i:j]
assert body.count('return')==1
edit(body,body.replace('born int64) {','born int64) bool {').replace('return','return false')+'\nreturn true')
a='active := pc.flight[k] != nil || pc.m[k] != nil'
edit(a,a+'\n if active {seeks.fullBusy.Add(1)}')
a='x.forward = literalView{off: hi, held: held, data: b[hi-lo:]}'
edit(a,'seeks.carried.Add(last-hi);seeks.carryCharge.Add(held)\n'+a)
a='r.viewHeld = view.held'
edit(a,a+'\n seeks.passed.Add(int64(len(view.data)))')
a='p, err := xdLowerMarked(&d.hdr, i, buf, func(segs []xdDictSeg) ([]byte, error) { return x.dict(d, segs) }, marks)'
edit(a,a+'''
            if err==nil && f.mode==xdModeDeflate && f.span>2<<20 && len(p.rel)==1 && p.tag[0]==0{
                seeks.lowered.Add(1)
                seeks.fullWire.Add(f.plen)
                seeks.fullDecoded.Add(int64(len(p.data)))
            }''')
(out/'zeros3.go').write_text(s)
s=lab.read_text()
edit('"net/http/httptest"', '"net/http"\n"net/http/httptest"')
edit('ts := httptest.NewServer(srv)', '''var handling sync.WaitGroup
ts:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    handling.Add(1);defer handling.Done()
    srv.ServeHTTP(w,r)
}))''')
edit('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for turn,mode:=range "012012120201210102021"{
    seekEnabled.Store(int32(mode-'0'))
    l.s.SetWindowCache(l.s.win.Load().budget)
    l.s.ccache.purge()
    l.s.xdprogs.purge()
    for _,spec:=range strings.Fields(os.Getenv("CASES")){
        fmt.Printf("turn=%d mode=%c spec=%s\\n",turn,mode,spec)
        '''+'\n'.join('seeks.'+n+'.Store(0)' for n in names))
edit('bg.Wait()', '''bg.Wait()
    handling.Wait()
    if authLongHeld.Load()!=0 || l.s.pipeStreams.Load()!=0 || authLongBusy.Load()!=0 {t.Fatal("unsettled reservations")}
    pc:=l.s.xdprogs
    pc.mu.Lock()
    restart,all:=pc.restartBytes,pc.bytes
    if restart<0||restart>pc.budget/8||all>pc.budget||all<restart{t.Error("directory accounting")}
    pc.mu.Unlock()
    fmt.Printf("work kept=%d total=%d '''+' '.join(n+'=%d' for n in names)+'''\\n",restart,all,'''+','.join('seeks.'+n+'.Load()' for n in names)+')')
(out/'zeros3_astra_lab_test.go').write_text(s.rstrip()+'\n}\n')
