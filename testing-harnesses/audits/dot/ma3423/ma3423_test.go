package main

import (
 "fmt"
 "net/http/httptest"
 "os"
 "runtime"
 "testing"
 "time"
)

func TestMA3423WholeSharedRosterMemory(t *testing.T){
 useProductionLayout(t);df56Writer(t,true)
 defer ma3412UnitTrial.Store(0)
 defer ma3423FirstRoster.Store(false)
 setMode:=func(mode int){if mode&2!=0{ma3412UnitTrial.Store(3)}else{ma3412UnitTrial.Store(0)};ma3423FirstRoster.Store(mode&1!=0)}
 d:=t.TempDir()
 old:=segTargetBytes;segTargetBytes=64<<20;defer func(){segTargetBytes=old}()
 s,e:=OpenStore(d);mustOK(t,e)
 mustOK(t,s.CreateBucket("b"))
 keys,loops,rounds:=768,6,8
 if os.Getenv("MA3423_RACE")=="1"{keys,loops,rounds=192,3,2}
 put:=func(label string,passes int){for j:=0;j<passes;j++{for i:=0;i<keys;i++{
    _,e:=s.PutObject("b",fmt.Sprintf("k/%04d",i),[]byte(fmt.Sprintf("%s/%03d/%04d",label,j,i)),"text/plain",nil);mustOK(t,e)
 }}}
 put("prefix",10)
 mustOK(t,s.nsConsolidate(true))
 base,_:=df104Published(s)
 put("suffix",1)
 format:=s.formatSnapshot()
 u,e:=txnUnitsOf(d,format,true,nil);mustOK(t,e)
 if len(u)<keys*8{t.Fatalf("fixture lost live unit population: %d",len(u))}
 want:=nsDump(t,s)
 mustOK(t,s.Close())
 after,e:=txnUnitsOf(d,format,true,nil);mustOK(t,e)
 if len(after)!=len(u){t.Fatalf("close changed active unit geometry: %d vs %d",len(after),len(u))}
 for mode:=0;mode<4;mode++{
   setMode(mode)
   again,e:=txnUnitsOf(d,format,true,nil);mustOK(t,e)
   if len(again)!=len(u){t.Fatal("transferred roster changed size")}
   for i,a:=range again{
     x:=u[i]
     if x.off!=a.off||x.first!=a.first||x.n!=a.n||string(x.tail)!=string(a.tail)||string(x.frames)!=string(a.frames){t.Fatalf("mode %d changed roster row %d",mode,i)}
   }
   o,e:=OpenStoreShared(d);mustOK(t,e)
   if got:=nsDump(t,o);got!=want{t.Fatalf("mode %d changed state",mode)}
   creds:=Credentials{AccessKeyID:"audit",SecretAccessKey:"audit-secret"}
   const region="us-east-1"
   ts:=httptest.NewServer(NewServer(o,creds,region))
   for i:=0;i<keys;i+=max(1,keys/16){
      got:=getSyncObjectBytes(t,ts,creds,region,"b",fmt.Sprintf("k/%04d",i))
      if string(got)!=fmt.Sprintf("suffix/000/%04d",i){t.Fatalf("mode %d wrong bytes for key %d",mode,i)}
   }
   ts.Close();mustOK(t,o.Close())
 }
 for r:=0;r<rounds;r++{
    for _,offset:=range []int{0,1,3,2}{
       mode:=(r+offset)%4;setMode(mode)
       runtime.GC()
       var a,b runtime.MemStats
       runtime.ReadMemStats(&a)
       begin:=time.Now()
       for i:=0;i<loops;i++{
         o,e:=OpenStoreShared(d);mustOK(t,e)
         if off,_:=df104Published(o);off!=base||o.txnPending!=0{t.Fatal("same checkpoint and complete journal required")}
         mustOK(t,o.Close())
       }
       elapsed:=time.Since(begin)
       runtime.ReadMemStats(&b)
       t.Logf("MA3423 units=%d round=%d mode=%d opens=%d ns=%d bytes=%d allocs=%d",len(u),r,mode,loops,elapsed.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
    }
 }
 t.Log("MA3423 exact: signed warm shared reopen and unchanged published-prefix state")
}
