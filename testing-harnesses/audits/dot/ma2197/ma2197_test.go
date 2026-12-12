//go:build linux

package main

import (
 "bytes"
 "io"
 "net/http"
 "net/http/httptest"
 "slices"
 "sync"
 "testing"
 "time"
)

func TestMA2197SignedWideIndexConcurrentMisses(t *testing.T) {
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 c:=&remoteReadIndexes
 clear:=func(){
  c.Lock()
  if len(ma2194Flights)!=0{t.Error("unfinished index flights")}
  c.m,c.order,c.used=map[remoteReadIndexKey]*remoteReadIndex{},nil,0
  c.Unlock()
 }
 defer clear()
 defer ma2194Mode.Store(false)
 r:=newDF22Remote(t)
 dir,bodies:=df22Store(t,8,12<<20)
 s:=df23Offload(t,dir,r,"")
 defer s.Close()
 svc,signer:=newTestServerAndSignerFor(t,s)
 srv:=httptest.NewServer(svc)
 defer srv.Close()
 rs,e:=remoteStoreFor(s.root);mustOK(t,e)
 var keys []string
 for k:=range bodies{keys=append(keys,k)}
 slices.Sort(keys)
 client:=srv.Client()
 client.Transport.(*http.Transport).MaxIdleConnsPerHost=32
 const off=8097
 reqFor:=func(k string)*http.Request{
  req:=mustSignedRequest(t,signer,http.MethodGet,srv.URL+"/b/"+k,nil)
  req.Header.Set("Range","bytes=8097-12192")
  return req
 }
 read:=func(req *http.Request,k string){
  rsp,e:=client.Do(req)
  if e!=nil{t.Error(e);return}
  v,e:=io.ReadAll(rsp.Body);rsp.Body.Close()
  if e!=nil||rsp.StatusCode!=http.StatusPartialContent||!bytes.Equal(v,bodies[k][off:off+4096]){t.Error("exact signed remote response",k,e)}
 }
 maxIndex,nIndexes:=int64(0),0
 for _,p:=range s.packSnap().packs{
  if b:=remoteBodyAt(p.path);b!=nil&&b.side.ReadIndexBytes>0{
   nIndexes++
   maxIndex=max(maxIndex,b.side.ReadIndexBytes)
  }
 }
 if maxIndex<16<<10 || nIndexes<2 {t.Fatal("no wide physical index",maxIndex,nIndexes)}
 t.Logf("MA2197 physical indexes=%d max_index_bytes=%d visible_keys=%d",nIndexes,maxIndex,len(keys))
 for _,k:=range keys{read(reqFor(k),k)}
 c.Lock()
 touched:=int64(0)
 for _,ri:=range c.m{touched=max(touched,ri.bytes)}
 c.Unlock()
 if touched<16<<10{t.Fatal("timed ranges do not exercise wide indexes",touched)}

 for _,shape:=range []string{"same","spread"}{
  for _,n:=range []int{1,4,16}{
   for rep:=range 7{
    for arm:=range 2 {
     pick:=(rep+arm)%2!=0
     ma2194Mode.Store(pick)
     var wall time.Duration
     var opens,parses,reads,joins int64
     snap:=rs.snapshot()
     for wave:=range 8 {
      clear()
      ma2194Opened.Store(0);ma2194Parsed.Store(0);ma2194Read.Store(0);ma2194Joined.Store(0)
      var ready,done sync.WaitGroup
      ready.Add(n);done.Add(n)
      start:=make(chan struct{})
      for i:=range n {
       p:=wave%len(keys)
       if shape=="spread"{p=(p+i)%len(keys)}
       k:=keys[p];req:=reqFor(k)
       go func(){defer done.Done();ready.Done();<-start;read(req,k)}()
      }
      ready.Wait();ts:=time.Now();close(start);done.Wait();wall+=time.Since(ts)
      opens+=ma2194Opened.Load();parses+=ma2194Parsed.Load();reads+=ma2194Read.Load();joins+=ma2194Joined.Load()
     }
     if parses<8||opens!=parses||reads==0||remoteStatsDelta(rs.snapshot(),snap).GetBytes!=0{t.Fatal("shaped verified index miss without remote page miss",opens,parses,reads)}
     t.Logf("MA2197 row shape=%s concurrency=%d rep=%d coalesce=%t signed=%d opens=%d parses=%d index_bytes=%d joined=%d wall=%d",shape,n,rep,pick,n*8,opens,parses,reads,joins,wall.Nanoseconds())
    }
   }
  }
 }
}
