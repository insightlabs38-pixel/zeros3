package main

import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "runtime"
 "syscall"
 "testing"
 "time"
)

func lr545CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestLR545BuildDoesNotPolluteDemandCache(t *testing.T){
 defer func(){lr545NoBuildAdmit=false}()
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 for _,mib:=range []string{"1","32"}{
  t.Run("cache"+mib,func(t *testing.T){
   t.Setenv("ZEROS3_NS_PAGE_CACHE_MIB",mib)
   dir:=t.TempDir()
   s,e:=OpenStore(dir);mustOK(t,e)
   mustOK(t,s.CreateBucket("b"))
   key:=func(i int)string{return fmt.Sprintf("object/section-%02d/%08d-%016x",i/1024,i,uint64(i)*0x9e3779b97f4a7c15)}
   const n=24576
   body:=[]byte("same exact read across checkpoint builds")
   for i:=range n{
    _,e=s.PutObject("b",key(i),body,"application/octet-stream",nil);mustOK(t,e)
   }
   mustOK(t,s.nsConsolidate(true));mustOK(t,s.Close())
   keeps:=make([]string,8)
   for i:=range keeps{keeps[i]="b\x00"+key(19000+i*661)}
   var proof [32]byte
   for pair:=range 7{
    for step:=range 2{
     arm:=(pair+step)%2
     lr545NoBuildAdmit=arm==1
     s,e=OpenStore(dir);mustOK(t,e)
     g:=s.ns.gen
     if g==nil{t.Fatal("no actual generation")}
     obj,_:=g.tables()
     // Focus on an already-running store with a calibrated demand hot set.
     // Repeat the control at default size, retaining the real adoption seeds.
     if mib=="1"{g.cache=newNSPageCache()}
     for _,q:=range keeps{_,found,e:=obj.get(q);mustOK(t,e);if !found{t.Fatal("missing hot row")}}
     stable:=g.reads.Load()
     for _,q:=range keeps{_,found,e:=obj.get(q);mustOK(t,e);if !found{t.Fatal("missing calibrated row")}}
     if stable!=g.reads.Load(){t.Fatal("demand set does not fit before build")}
     s.commitMu.Lock()
     snap,e:=s.nsFreeze(false)
     s.commitMu.Unlock()
     mustOK(t,e)
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     start,cpu,wall:=g.reads.Load(),lr545CPU(t),time.Now()
     gen,e:=s.nsBuild(snap);mustOK(t,e)
     took,ns:=time.Since(wall).Nanoseconds(),lr545CPU(t)-cpu
     runtime.ReadMemStats(&b)
     build:=g.reads.Load()-start
     for _,q:=range keeps{_,found,e:=obj.get(q);mustOK(t,e);if !found{t.Fatal("missing old row before swap")}}
     follow:=g.reads.Load()-start-build
     st,e:=gen.f.Stat();mustOK(t,e)
     h:=sha256.New()
     _,e=io.Copy(h,io.NewSectionReader(gen.f,0,st.Size()));mustOK(t,e)
     var got [32]byte
     copy(got[:],h.Sum(nil))
     if proof==([32]byte{}){proof=got}
     if got!=proof{t.Fatal("new generation serialization changed")}
     mustOK(t,s.nsSwap(snap,gen,nil))
     server,signer:=newTestServerAndSignerFor(t,s)
     path:="/b/"+key(n-1)
     r:=httptest.NewRequest(http.MethodGet,path,nil)
     signTestRequest(t,r,signer,path,"",nil,time.Now(),nil)
     out:=httptest.NewRecorder();server.ServeHTTP(out,r)
     if out.Code!=200 || !bytes.Equal(out.Body.Bytes(),body){t.Fatal("signed GET after swap changed",out.Code)}
     mustOK(t,s.Close())
     t.Logf("LR545 row mib=%s pair=%d arm=%d verified_page_reads=%d old_demand_misses=%d alloc=%d cpu_ns=%d wall_ns=%d proof=%x",mib,pair,arm,build,follow,b.TotalAlloc-a.TotalAlloc,ns,took,got)
    }
   }
  })
 }
}
