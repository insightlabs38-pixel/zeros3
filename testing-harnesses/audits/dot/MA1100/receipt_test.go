package main

import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "runtime"
 "sync"
 "testing"
 "time"
)

func TestMA1100ConcurrentColdFill(t *testing.T){
 l:=newAuthLab(t);l.s.rep.hardCodecs.Store(true)
 var want [][]byte
 for i,f:=range []string{"ma863/data/wide_plain.parquet","ma863/data/wide_snappy.parquet","ma1089/fixtures/wide-v2-snappy.parquet","ma1095/fixture/v2-brotli.parquet"}{
  b,e:=os.ReadFile("../../"+f);mustOK(t,e)
  want=append(want,b);k:=fmt.Sprintf("v%d.parquet",i);l.put(k,b)
  root,_,e:=l.s.repConstructAt(l.man(k),nil,nil,0,true);mustOK(t,e)
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(b),Size:int64(len(b)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
 }
 l.reclaim()
 srv,sig:=newTestServerAndSignerFor(t,l.s)
 server:=httptest.NewServer(srv);defer server.Close()
 cache:=l.s.repCache()
 cache.mu.Lock();budget:=cache.max;cache.max=4<<20;cache.mu.Unlock()
 defer func(){cache.purge();cache.mu.Lock();cache.max=budget;cache.mu.Unlock()}()
 type query struct{r *http.Request; want []byte}
 for round,modes:=range [][]int64{{0,3,4,0},{4,0,0,3},{0,4,3,0}} {
  for _,mode:=range modes{
   for _,keys:=range []int{1,2,4}{
    cache.purge()
    ma1100Mode.Store(mode)
    for _,x:=range []interface{Store(int64)}{&ma1100Hits,&ma1100Misses,&ma1100Waited,&ma1100Leaders,&ma1100Rejects,&ma1100Bypasses}{x.Store(0)}
    var requests [2][]query
    for wave:=range requests{
     for j:=0;j<12;j++{
      i:=j%keys
      b:=want[i];at:=(round*177+j*11191+wave*141)%(len(b)-4096)
      r:=mustSignedRequest(t,sig,"GET",server.URL+fmt.Sprintf("/b/v%d.parquet",i),nil)
      r.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",at,at+4095))
      requests[wave]=append(requests[wave],query{r,b[at:at+4096]})
     }
    }
    for wave,qs:=range requests{
     hits0,misses0,wait0,leaders0:=ma1100Hits.Load(),ma1100Misses.Load(),ma1100Waited.Load(),ma1100Leaders.Load()
     var wg sync.WaitGroup
     fail:=make(chan error,len(qs))
     barrier:=make(chan struct{})
     var a,b runtime.MemStats;runtime.ReadMemStats(&a);st:=time.Now();c0:=ma1100CPU()
     for _,q:=range qs{
      wg.Add(1)
      go func(){
       defer wg.Done();<-barrier
       out,e:=server.Client().Do(q.r)
       if e!=nil{fail<-e;return}
       defer out.Body.Close()
       raw,e:=io.ReadAll(out.Body)
       if e!=nil{fail<-e;return}
       if out.StatusCode!=http.StatusPartialContent||!bytes.Equal(raw,q.want){fail<-fmt.Errorf("signed data differs, status %d",out.StatusCode)}
      }()
     }
     close(barrier);wg.Wait();close(fail)
     d,cpu:=time.Since(st).Nanoseconds(),ma1100CPU()-c0;runtime.ReadMemStats(&b)
     for e:=range fail{mustOK(t,e)}
     if mode==4&&ma1100Leaders.Load()-leaders0>int64(keys){t.Fatal("more than one cold fill per root")}
     ma1100Gate.Lock();pending:=len(ma1100Gate.in);ma1100Gate.Unlock()
     if pending!=0{t.Fatal("unreleased flights")}
     cache.mu.Lock();charge:=cache.cost;cache.mu.Unlock()
     if charge>4<<20{t.Fatal("cache over budget")}
     t.Logf("keys=%d r=%d m=%d wave=%d hit=%d miss=%d join=%d leaders=%d peak_charge=%d ns=%d cpu=%d alloc=%d",keys,round,mode,wave,ma1100Hits.Load()-hits0,ma1100Misses.Load()-misses0,ma1100Waited.Load()-wait0,ma1100Leaders.Load()-leaders0,charge,d,cpu,b.TotalAlloc-a.TotalAlloc)
    }
   }
  }
 }
 l.verifyOK("concurrent typed memo")
 l.close()
}
