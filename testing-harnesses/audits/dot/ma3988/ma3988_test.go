package main

import (
 "bytes"
 "fmt"
 "runtime"
 "sync/atomic"
 "testing"
 "time"
)

var ma3988Mode atomic.Int32
var ma3988Watch func(ncNumcoreDecStats,int64)

func TestMA3988SignedZN7Pieces(t *testing.T){
 defer ma3988Mode.Store(0)
 l:=zn7Lab(t,4)
 l.reclaim()
 // The sibling-object fixture uses the legacy group migrator to
 // guarantee a real ZN7 record. Keep this reader test independent
 // of the global optimizer's key-family choices.
 l.migrate(AuthPolicy{MinSaving:0.05,MaxDepth:2,MaxBases:2,MaxReadAmp:-1,AllowDelta:true})
 l.reclaim()
 var key string
 for i:=range 4{
    name:=fmt.Sprintf("model/v%d.safetensors",i)
    h:=sha256Sum(l.want[name])
    rec,e:=l.s.authLoad(h);mustOK(t,e)
    if rec==nil||rec.Form!=authFormDelta{continue}
    c:=l.s.newAuthCtx();ok:=authZN7IsContainer(c,rec);c.close()
    if ok {key=name;break}
 }
 if key==""{t.Fatal("no genuine ZN7 record selected")}
 l.s.SetAuthorityCache(0)
 want:=l.want[key]
 signed:=gf2SignedReader(t,l)
 var active atomic.Bool
 var payload, raw, windows, maxHeld atomic.Int64
 ma3988Watch=func(s ncNumcoreDecStats,held int64) {
    if !active.Load(){return}
    payload.Add(s.PayloadBytes);raw.Add(s.RawBaseBytes);windows.Add(s.Windows)
    for q:=maxHeld.Load();held>q;q=maxHeld.Load(){
      if maxHeld.CompareAndSwap(q,held){break}
    }
 }
 defer func(){active.Store(false)}()
 for _,q:=range []struct{name string;at,n int}{
    {"tiny",47<<10,4096},{"cross-edge",(512<<10)-8191,128<<10},
    {"piece-reuse",64<<10,1024<<10},{"wide",19<<10,len(want)-(64<<10)},
 }{
    t.Run(q.name,func(t *testing.T){
     if q.at<0||q.at+q.n>len(want){t.Fatal("fixture request overflows")}
     n:=5;if testRace{n=1}
     ref:=map[int64][3]int64{}
     for j:=range n{
      for _,m:=range []int32{int32(j%2),1-int32(j%2)}{
       ma3988Mode.Store(m);payload.Store(0);raw.Store(0);windows.Store(0);maxHeld.Store(0)
       rr, fallback:=l.s.auth.rangeReads.Load(),l.s.auth.fallbacks.Load()
       var a,b runtime.MemStats
       runtime.ReadMemStats(&a);clock:=time.Now()
       active.Store(true)
       got:=signed(key,q.at,q.n);active.Store(false)
       ns:=time.Since(clock).Nanoseconds();runtime.ReadMemStats(&b)
       if !bytes.Equal(got,want[q.at:q.at+q.n]){t.Fatal("different signed range bytes")}
       if l.s.auth.rangeReads.Load()-rr!=1||l.s.auth.fallbacks.Load()!=fallback{t.Fatal("range bypassed ZN7 authority")}
       p,rrr,w,h:=payload.Load(),raw.Load(),windows.Load(),maxHeld.Load()
       if w<1||h>16<<20||m==0&&h!=0{t.Fatal("unexpected decode or bound")}
       counts:=[3]int64{p,rrr,w}
       if old,ok:=ref[int64(m)];ok&&old!=counts{t.Fatal("one request leaked verified window state into another")}
       ref[int64(m)]=counts
       t.Logf("MA3988 price shape=%s round=%d arm=%d ns=%d alloc=%d payload=%d raw=%d decoded=%d held=%d",q.name,j,m,ns,b.TotalAlloc-a.TotalAlloc,p,rrr,w,h)
      }
     }
     t.Logf("MA3988 exact: %s signed ZN7 bytes without fallback",q.name)
    })
 }
}
