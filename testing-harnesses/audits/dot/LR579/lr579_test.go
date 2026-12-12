package main

import (
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
)

func TestLR579RemoteCapacityGuard(t *testing.T) {
 g1CDCSpecific(t,"layout")
 df56Writer(t,false)
 old:=smallObjectSegments
 smallObjectSegments=false
 defer func(){smallObjectSegments=old;lr579Guard=false}()
 r:=newDF22Remote(t)
 body:=b5Text(71,6<<20)
 dir:=df23Native(t,map[string][]byte{"a":body})
 netSim:=newDF22Net(r.url)
 link:=httptest.NewServer(netSim)
 defer link.Close()
 s:=df23Offload(t,dir,r,link.URL)
 _,m,e:=s.HeadObject("b","a");mustOK(t,e)
 st:=s.packSnap()
 var pos int64
 var offs []int64
 for _,c:=range m.Chunks{
  d,e:=decodeHexSHA256(c.SHA256);mustOK(t,e)
  loc,ok:=st.lookup(d)
  if ok&&remoteBodyAt(st.packs[loc.pack].path)!=nil&&st.spanReadable(loc)&&c.Length>(1<<20)/chunkCacheShards-128&&c.Length<=(8<<20)/chunkCacheShards-128&&len(offs)<10 {
   offs=append(offs,pos+12386)
  }
  pos+=c.Length
 }
 if len(offs)<4{t.Fatalf("remote fixture missed the desired chunk size: %d",len(offs))}
 mustOK(t,s.Close())
 for _,mib:=range []int{1,8}{
  t.Run(fmt.Sprint(mib),func(t *testing.T){
   t.Setenv("ZEROS3_CHUNK_CACHE_MIB",fmt.Sprint(mib))
   for pair:=range 4{for step:=range 2{
    df23ResetCaches(dir)
    netSim.set(2*time.Millisecond,100)
    s,e:=OpenStore(dir);mustOK(t,e)
    rs,e:=remoteStoreFor(dir);mustOK(t,e)
    h,signer:=newTestServerAndSignerFor(t,s)
    arm:=(pair+step)%2;lr579Guard=arm==1
    for burst:=range 4{
     start:=rs.snapshot()
     var nsec int64
     for _,off:=range offs{
      const uri="/b/a"
      q:=httptest.NewRequest(http.MethodGet,uri,nil)
      q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",off,off+4095))
      signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
      w:=httptest.NewRecorder()
      ts:=time.Now();h.ServeHTTP(w,q);nsec+=time.Since(ts).Nanoseconds()
      if w.Code!=206||!bytes.Equal(w.Body.Bytes(),body[off:off+4096]){t.Fatalf("status=%d",w.Code)}
     }
     d:=remoteStatsDelta(rs.snapshot(),start)
     t.Logf("LR579 row mib=%d pair=%d arm=%d burst=%d ns=%d gets=%d bytes=%d misses=%d hits=%d signed=%d",mib,pair,arm,burst,nsec,d.Gets,d.GetBytes,d.PageMisses,d.PageHits,len(offs))
    }
    mustOK(t,s.Close())
   }}
  })
 }
}
