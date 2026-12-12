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
)

type ma1994ReadSpan struct {key string; lo,hi int64; cachedSmall bool}
type ma1994WireDemand struct {
 calls, small, cached, cachedSmall, isolatedCachedSmall int64
 input, smallBytes int64
}
func TestMA1994SignedReadDemandGeometry(t *testing.T){
 remote:=newDF22Remote(t)
 for _,lane:=range []string{"ordinary","zstd-release"}{
  t.Run(lane,func(t *testing.T){
   var dir string;var want map[string][]byte
   if lane=="ordinary"{
    dir,want=df38Setup(t,remote,"demand-ordinary",12,0)
   }else{
    dir,want=lr631SourceFixture(t,remote,"zstd","signed-demand-zstd",0)
   }
   keys:=slices.Sorted(maps.Keys(want))
   s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
   defer s.Close()
   service,signer:=newTestServerAndSignerFor(t,s)
   ts:=httptest.NewServer(service);defer ts.Close()
   rs,e:=remoteStoreFor(dir);if e!=nil{t.Fatal(e)}
   objects,e:=imageRemoteInventory(dir);if e!=nil{t.Fatal(e)}
   for _,cfg:=range []struct{name string; width int; isolated bool}{
    {"cold4k",4096,true},{"cold64k",64<<10,true},{"mixed4k",4096,false},
   }{
    var mu sync.Mutex
    var d ma1994WireDemand
    var seq []ma1994ReadSpan
    record:=func(r *remoteStore,key string,off int64,n int,cached bool){
     if r!=rs||n==0{return}
     mu.Lock();defer mu.Unlock()
     d.calls++;d.input+=int64(n)
     seq=append(seq,ma1994ReadSpan{key,off/remotePageBytes,(off+int64(n)-1)/remotePageBytes,cached&&int64(n)<remotePageBytes})
     if cached{d.cached++}
     if int64(n)<remotePageBytes{d.small++;d.smallBytes+=int64(n);if cached{d.cachedSmall++}}
    }
    for key,o:=range objects{rs.invalidate(key,0,o.entry.Size)}
    before:=rs.snapshot()
    var gotRequests int
    for p:=range 48{
     if cfg.isolated{
      s.purgeServingCaches()
      for key,o:=range objects{rs.invalidate(key,0,o.entry.Size)}
     }
     idx:=(11*p+5)%len(keys)
     if !cfg.isolated&&p%3!=0{idx=0}
     k:=keys[idx];b:=want[k]
     if len(b)<cfg.width{continue}
     maxOff:=len(b)-cfg.width+1
     off:=(8191*p+1147)%maxOff
     if !cfg.isolated&&p%3!=0{off=min(4096,maxOff-1)}
     hdr:=map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",off,off+cfg.width-1)}
     ma1994DemandTrace.Store(&record)
     resp:=doSignedRequest(t,ts.Client(),ts.URL,signer,http.MethodGet,"/b/"+k,nil,hdr)
     data,e:=io.ReadAll(resp.Body);resp.Body.Close()
     ma1994DemandTrace.Store(nil)
     mu.Lock()
     for i,p:=range seq{
      if !p.cachedSmall{continue}
      overlaps:=false
      for j,z:=range seq {if i!=j&&p.key==z.key&&p.lo<=z.hi&&z.lo<=p.hi{overlaps=true;break}}
      if !overlaps{d.isolatedCachedSmall++}
     }
     seq=seq[:0]
     mu.Unlock()
     if e!=nil||resp.StatusCode!=http.StatusPartialContent||!bytes.Equal(data,b[off:off+cfg.width]){
      t.Fatalf("exact signed response failed status=%d bytes=%d err=%v",resp.StatusCode,len(data),e)
     }
     gotRequests++
    }
    if gotRequests==0{t.Fatal("no live signed input")}
    after:=rs.snapshot()
    mu.Lock()
    t.Logf("MA1994 row %s trace=%s requests=%d logical_calls=%d request_subpage=%d request_cached=%d request_cached_subpage=%d isolated_cached_subpage=%d input_bytes=%d subpage_input_bytes=%d actual_wire=%d actual_gets=%d",lane,cfg.name,gotRequests,d.calls,d.small,d.cached,d.cachedSmall,d.isolatedCachedSmall,d.input,d.smallBytes,after.GetBytes-before.GetBytes,after.Gets-before.Gets)
    mu.Unlock()
   }
  })
 }
}
