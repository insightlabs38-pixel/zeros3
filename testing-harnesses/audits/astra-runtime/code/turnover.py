"""Same-image AT, input and output size classes, and release after
verification. Count the loan allocation once, through its final return.
Run on AT. Diagnostic only. Keep the original controls verbatim."""
from pathlib import Path
import sys
out,trial,lab=map(Path,sys.argv[1:])
at=Path('zeros3.go').read_text()
s=(trial/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
old=at[at.index('// runBufClass rounds'):at.index('// ---- the pack descriptor cache')]
sub('func (p *runBuffers) take(n int) []byte {',old+'''
var policy=os.Getenv("RUN_POLICY")
var oldIn,oldOut sync.Pool
type checkout struct{ now,high atomic.Int64 }
var inputCap,outputCap,bothCap,runCap checkout
var moved,returned,detached atomic.Int64
func(c *checkout) mark(n int64) {
 v:=c.now.Add(n)
 if v<0{panic("negative ownership")}
 for h:=c.high.Load();h<v;h=c.high.Load(){if c.high.CompareAndSwap(h,v){return}}
}
func(p *runBuffers) meter() (*checkout,*sync.Pool,int) {
 if p==&packRunBufs{return &inputCap,&oldIn,packRunMaxStored}
 return &outputCap,&oldOut,packRunMaxLogical
}
func(p *runBuffers) take(n int) []byte {
 c,pool,lim:=p.meter()
 var b []byte
 if policy=="base"{b=getRunBuf(pool,n,lim)}else{b=p.sized(n)}
 c.mark(int64(cap(b)));bothCap.mark(int64(cap(b)))
 return b
}
func(p *runBuffers) sized(n int) []byte {''')
sub('func (p *runBuffers) put(b []byte) {','''func(p *runBuffers) put(b []byte) {
 if cap(b)==0{return}
 c,pool,_:=p.meter()
 bothCap.mark(-int64(cap(b)));c.mark(-int64(cap(b)))
 if policy=="base"{putRunBuf(pool,b);return}''')
sub('pr.detach(t.locs, t.data, t.errs)','if policy=="return"{pr.detach(t.locs,t.data,t.errs)}')
sub('r.releaseRun()\n\tpackRunBufs.put(r.buf)','''moved.Add(int64(raw));detached.Add(1)
 if r.loan==nil{returned.Add(int64(cap(r.buf)))}
 r.releaseRun()
 packRunBufs.put(r.buf)''')
sub('p.inflight += t.bytes','runCap.mark(1);p.inflight += t.bytes')
sub('p.inflight -= t.bytes','runCap.mark(-1);p.inflight -= t.bytes')
(out/'zeros3.go').write_text(s)
s=lab.read_text()
sub('ts := httptest.NewServer(handler)','''var active sync.WaitGroup
 if preview!=0 || (policy!="base" && policy!="class" && policy!="return"){t.Fatal("invalid control")}
 ts:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 active.Add(1);defer active.Done();handler.ServeHTTP(w,r)
 }))''')
sub('before := current()', '''counts:=[]*checkout{&inputCap,&outputCap,&bothCap,&runCap}
 for _,c:=range counts{if c.now.Load()!=0{t.Fatal("unsettled start")};c.high.Store(0)}
 moved.Store(0);returned.Store(0);detached.Store(0)
 before:=current()''')
sub('bg.Wait()', '''bg.Wait();active.Wait()
 for _,c:=range counts{if c.now.Load()!=0{t.Fatal("unsettled end")}}
 if l.s.pipeStreams.Load()!=0 || authLongHeld.Load()!=0 {t.Fatal("unsettled readers")}''')
sub('after := current()', '''after:=current()
 fmt.Printf("owned=%s policy=%s peakInput=%d peakOutput=%d peakBoth=%d peakTasks=%d movedB=%d earlyPrivateB=%d detach=%d endBoth=%d\\n",spec,policy,inputCap.high.Load(),outputCap.high.Load(),bothCap.high.Load(),runCap.high.Load(),moved.Load(),returned.Load(),detached.Load(),bothCap.now.Load())''')
(out/'lab.go').write_text(s)
