package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "io"
 "net/http"
 "os"
 "runtime"
 "strings"
 "sync"
 "testing"
 "time"
)

func TestMA2639SignedCommitEnvelopeReuse(t *testing.T){
 oldCap:=ma2639CaptureCap
 defer func(){ma2639CaptureCap=oldCap}()
 for _,name:=range []string{"curl","cmake"}{
  t.Run(name,func(t *testing.T){
   b,e:=os.ReadFile(os.Getenv("MA2639_"+name));mustOK(t,e)
   digest:=sha256.Sum256(b)
   p:=newDF86ReplPeers(t,4)
   keys:=[]string{"000","001","002","003"}
   for _,k:=range keys{
    _,e=p.src.store.PutObject("source","objects/"+k,b,"application/octet-stream",map[string]string{"stable":"metadata"});mustOK(t,e)
   }
   _,e=p.dst.store.PutObject("destination","seed",b,"application/octet-stream",nil);mustOK(t,e)
   peer:=strings.TrimPrefix(p.cfg.Dest.Endpoint,"http://")
   var mu sync.Mutex
   var bodies [][]byte
   p.intercept=func(_ http.ResponseWriter,r *http.Request)bool{
    if r.Host!=peer||r.URL.Path!=nativeBatchCommit{return false}
    data,e:=io.ReadAll(r.Body)
    if e!=nil{t.Error(e);return false}
    r.Body=io.NopCloser(bytes.NewReader(data))
    mu.Lock();bodies=append(bodies,data);mu.Unlock()
    return false
   }
   ma2639CaptureCap=0
   warm,e:=replicateNamespace(p.cfg);mustOK(t,e)
   if !warm.OK()||warm.Replicated!=4||warm.Stats.UploadedBytes!=0 {t.Fatalf("wrong warm control %+v",warm)}
   // Compare rounds where the destination exists and has the same metadata.
   rounds:=7
   for rep:=range rounds{for j:=range 3{
    arm:=(rep+j)%3
    ma2639CaptureCap=0
    if arm==2{ma2639CaptureCap=256<<10}
    var a,z runtime.MemStats
    runtime.ReadMemStats(&a);start:=time.Now()
    r,e:=replicateNamespace(p.cfg)
    ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&z)
    mustOK(t,e)
    if !r.OK()||r.Replicated!=4||r.Stats.UploadedBytes!=0||r.Stats.LogicalBytes!=int64(4*len(b)){t.Fatalf("signed stats differ %+v",r)}
    t.Logf("MA2639 corpus=%s rep=%d arm=%d ns=%d alloc=%d",name,rep,arm,ns,z.TotalAlloc-a.TotalAlloc)
   }}
   mu.Lock()
   if len(bodies)!=1+rounds*3 {t.Fatal("wrong commit request count",len(bodies))}
   expected:=bodies[1]
   for _,body:=range bodies[2:] {if !bytes.Equal(body,expected){t.Fatal("signed request body changed")}}
   t.Logf("MA2639 corpus=%s encoding_bytes=%d",name,len(expected))
   mu.Unlock()
   for _,k:=range keys{
    _,m,e:=p.dst.store.HeadObject("destination","replica/"+k);mustOK(t,e)
    if m.ObjectSHA256!=hex.EncodeToString(digest[:]) {
     t.Fatal("output digest differs",k)
    }
   }
  })
 }
}
