package main

import (
 "bytes"
 "fmt"
 "io"
 "maps"
 "net/http"
 "net/http/httptest"
 "slices"
 "sync"
 "testing"
 "time"
)

type ma2000Page struct{key string; idx int64}
func TestMA2000SignedWholesaleColdFirstTouch(t *testing.T){
 remote:=newDF22Remote(t)
 for _,lane:=range []string{"ordinary","zstd-release"}{
  t.Run(lane,func(t *testing.T){
   var dir string
   var want map[string][]byte
   if lane=="ordinary" {dir,want=df38Setup(t,remote,"first-choice",12,0)
   }else{dir,want=lr631SourceFixture(t,remote,"zstd","first-choice-release",0)}
   keys:=slices.Sorted(maps.Keys(want))
   s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
   defer s.Close()
   front,signer:=newTestServerAndSignerFor(t,s)
   ts:=httptest.NewServer(front);defer ts.Close()
   rs,e:=remoteStoreFor(dir);if e!=nil{t.Fatal(e)}
   objs,e:=imageRemoteInventory(dir);if e!=nil{t.Fatal(e)}
   clear:=func(){
    s.purgeReadCaches()
    for key,o:=range objs{rs.invalidate(key,0,o.entry.Size)}
   }
   for _,cfg:=range []struct{name string; width int; cold bool}{
    {"wholecold4k",4096,true},{"wholecold64k",64<<10,true},{"mixed4k",4096,false},
   }{
    for round:=range 3{for step:=range 3{
     cutoff:=[]int{0,8192,12288}[(round+step)%3]
     clear()
     var mu sync.Mutex
     seen:=map[ma2000Page]bool{}
     var direct int
     pick:=func(r *remoteStore,key string,off int64,n int,cached bool)bool{
      if r!=rs||!cached||n<=0||off<0{return cached}
      lo,hi:=off/remotePageBytes,(off+int64(n)-1)/remotePageBytes
      if hi-lo>=256{return true}
      cacheKey:=ma2000Page{key,lo}
      mu.Lock()
      defer mu.Unlock()
      avoid:=n<=cutoff&&hi==lo&&!seen[cacheKey]
      for i:=lo;i<=hi;i++{
       if len(seen)>=256{clearSeenChoice(seen)}
       seen[ma2000Page{key,i}]=true
      }
      if avoid{direct++}
      return !avoid
     }
     before:=rs.snapshot();begin:=time.Now()
     var exact int
     for p:=range 48{
      if cfg.cold{clear();mu.Lock();clearSeenChoice(seen);mu.Unlock()}
      idx:=(11*p+5)%len(keys);if !cfg.cold&&p%3!=0{idx=0}
      key:=keys[idx];body:=want[key]
      if len(body)<cfg.width{continue}
      room:=len(body)-cfg.width+1
      off:=(8191*p+1147)%room
      if !cfg.cold&&p%3!=0{off=min(4096,room-1)}
      if cutoff>0{ma2000ReadChoice.Store(&pick)}
      resp:=doSignedRequest(t,ts.Client(),ts.URL,signer,http.MethodGet,"/b/"+key,nil,map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",off,off+cfg.width-1)})
      b,e:=io.ReadAll(resp.Body);resp.Body.Close()
      ma2000ReadChoice.Store(nil)
      if e!=nil||resp.StatusCode!=http.StatusPartialContent||!bytes.Equal(b,body[off:off+cfg.width]){
       t.Fatalf("signed output mismatch %v status %d bytes %d",e,resp.StatusCode,len(b))
      }
      exact++
     }
     ns:=time.Since(begin).Nanoseconds()
     end:=rs.snapshot()
     mu.Lock()
     t.Logf("MA2000 row %s trace=%s round=%d cutoff=%d exact=%d direct=%d gets=%d wire=%d wall_ns=%d",lane,cfg.name,round,cutoff,exact,direct,end.Gets-before.Gets,end.GetBytes-before.GetBytes,ns)
     mu.Unlock()
    }}
   }
  })
 }
}
func clearSeenChoice(m map[ma2000Page]bool){clear(m)}
