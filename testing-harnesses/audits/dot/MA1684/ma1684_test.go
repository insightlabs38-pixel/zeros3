package main

import(
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "syscall"
 "testing"
 "time"
)

func ma1684CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestMA1684GCDryLeafPath(t *testing.T){
 defer func(){ma1683Trial=false;ma1684NoLeafPath=false}()
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 for _,n:=range []int{2048,10240}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   root:=t.TempDir()
   s,e:=OpenStore(root);mustOK(t,e);defer s.Close()
   mustOK(t,s.CreateBucket("b"))
   body:=b4Body(49317,24<<10)
   _,e=s.PutObject("b","keep",body,"application/octet-stream",nil);mustOK(t,e)
   s.sealSegments()
   // Owned scratch path with valid, deliberately unreferenced immutable records.
   for i:=range n{
    blob:=[]byte(fmt.Sprintf("independent unreferenced block %08d",i))
    sum:=sha256.Sum256(blob)
    path:=s.chunkPath(sum)
    mustOK(t,os.MkdirAll(filepath.Dir(path),0700))
    mustOK(t,os.WriteFile(path,blob,0600))
    if i%4==0{
     m:=buildManifestV1FromRefs([]chunkRef{{SHA256:hex.EncodeToString(sum[:]),Length:int64(len(blob))}},int64(len(blob)),sum,"e","application/octet-stream",nil)
     raw,e:=s.marshalManifest(m);mustOK(t,e)
     mustOK(t,os.WriteFile(filepath.Join(root,"manifests",m.ManifestUUID+".json"),raw,0600))
    }
   }
   ma1683Trial=true;ma1684NoLeafPath=false
   want,e:=s.gcOffline(false);mustOK(t,e)
   if !want.LiveSetOK||want.ChunksUnreachable!=n||want.ManifestsUnreachable!=n/4||want.BytesDeleted!=0{t.Fatal("invalid report baseline")}
   h,signer:=newTestServerAndSignerFor(t,s)
   signed:=func(){
    const uri="/b/keep"
    q:=httptest.NewRequest(http.MethodGet,uri,nil)
    q.Header.Set("Range","bytes=4096-8191")
    signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
    w:=httptest.NewRecorder();h.ServeHTTP(w,q)
    if w.Code!=206||!bytes.Equal(w.Body.Bytes(),body[4096:8192]){t.Fatal("exact signed survivor differs",w.Code)}
   }
   for pair:=range 7{
    for step:=range 2{
     arm:=(pair+step)%2;ma1684NoLeafPath=arm==1
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     cpu,wall:=ma1684CPU(t),time.Now()
     report,e:=s.gcOffline(false)
     elapsed,pCPU:=time.Since(wall).Nanoseconds(),ma1684CPU(t)-cpu
     runtime.ReadMemStats(&b)
     mustOK(t,e)
     if !reflect.DeepEqual(want,report){t.Fatal("exact dry report changed")}
     signed()
     t.Logf("MA1684 row entries=%d manifests=%d arm=%d pair=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d",n,n/4,arm,pair,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,pCPU,elapsed)
    }
   }
   ma1684NoLeafPath=true
   report,e:=s.gcOffline(true);mustOK(t,e)
   if report.ChunksDeleted!=n||report.ManifestsDeleted!=n/4{t.Fatal("owned scratch deletion receipt differs")}
   signed()
  })
 }
}
