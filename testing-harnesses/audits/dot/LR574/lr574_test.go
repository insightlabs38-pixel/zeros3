package main
import(
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "runtime"
 "testing"
 "time"
)
func TestLR574SignedArchiveIndexTiming(t *testing.T){
 g1CDCSpecific(t,"layout")
 df56Writer(t,false)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","4")
 oldRaw,oldSeg:=remoteRawBlockLog,smallObjectSegments
 remoteRawBlockLog,smallObjectSegments=14,false
 defer func(){remoteRawBlockLog,smallObjectSegments=oldRaw,oldSeg;lr569Indexes=nil}()
 for _,rev:=range []int{0,2}{
  t.Run(fmt.Sprint(rev),func(t *testing.T){
   z,e:=os.ReadFile(fmt.Sprintf("../tmp/rev%d.zip",rev));mustOK(t,e)
   dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e)
   mustOK(t,s.CreateBucket("b"))
   _,e=s.PutObject("b","archive.zip",z,"application/zip",nil);mustOK(t,e)
   rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
   if !rr.OK(){t.Fatal("archive reachability changed")}
   _,e=s.compactLive(rr.liveSet(),compactOptions{Tier:tierHot,TargetBytes:1<<20,MinBytes:1,PackSmall:true});mustOK(t,e)
   mustOK(t,s.Close());s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
   idx:=map[string]*remoteReadIndex{}
   for _,p:=range s.packSnap().packs{
    if p.open{continue}
    f,e:=openPack(p.path);mustOK(t,e)
    encoded,e:=buildRemoteReadIndex(f,p.size,p.id,0);mustOK(t,e);mustOK(t,f.Close())
    if len(encoded)==0{continue}
    v,e:=parseRemoteReadIndex(encoded);mustOK(t,e)
    idx[p.path]=v
   }
   if len(idx)==0{t.Fatal("no verified raw read indexes")}
   h,signer:=newTestServerAndSignerFor(t,s)
   get:=func(i int)(ns,b,c int64){
    const n=4096
    off:=(int64(i)*33173+70039)*(int64(len(z))-n)/1742289
    uri:="/b/archive.zip"
    q:=httptest.NewRequest(http.MethodGet,uri,nil)
    q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",off,off+n-1))
    signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
    w:=httptest.NewRecorder()
    a,b0:=lr564PackCalls.Load(),lr564PackBytes.Load()
    start:=time.Now()
    h.ServeHTTP(w,q)
    ns=time.Since(start).Nanoseconds()
    b,c=lr564PackBytes.Load()-b0,lr564PackCalls.Load()-a
    if w.Code!=206||!bytes.Equal(w.Body.Bytes(),z[off:off+n]){t.Fatalf("signed archive changed, status %d",w.Code)}
    return
   }
   for _,warm:=range []bool{false,true}{
    for pair:=range 7{
     for step:=range 2{
      arm:=(pair+step)%2
      lr569Indexes=nil
      if arm==1{lr569Indexes=idx}
      s.purgeReadCaches()
      if warm{for j:=range 144{get(j%48)}}
      var m0,m1 runtime.MemStats
      runtime.ReadMemStats(&m0)
      var ns,body,calls int64
      for i:=range 48{
       if !warm{s.purgeReadCaches()}
       n,b,c:=get(i);ns+=n;body+=b;calls+=c
      }
      runtime.ReadMemStats(&m1)
      t.Logf("LR574 row rev=%d warm=%v pair=%d arm=%d ns=%d bytes=%d calls=%d allocated=%d signed=48",rev,warm,pair,arm,ns,body,calls,m1.TotalAlloc-m0.TotalAlloc)
     }
    }
   }
   lr569Indexes=nil
  })
 }
}
