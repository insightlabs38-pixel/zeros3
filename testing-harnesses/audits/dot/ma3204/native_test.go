package main

import (
 "bytes"
 "context"
 "crypto/sha256"
 "fmt"
 "net/http"
 "os"
 "path/filepath"
 "runtime"
 "testing"
 "time"
)
func TestMA3204PointCopyInventory(t *testing.T){
 authEachLayout(t,func(t *testing.T){
  srv,_,cfg,closeFn:=newSnapshotTestServer(t,"b")
  defer closeFn()
  store:=srv.store
  root:=os.Getenv("MA3204_ROOT")
  b,e:=os.ReadFile(filepath.Join(root,"lr735/fixture/curl-8.24.0.tar.gz"));mustOK(t,e)
  if len(b)<1<<20{t.Fatal("archive fixture too small")}
  obj,e:=store.PutObject("b","src",b,"application/octet-stream",nil);mustOK(t,e)
  man,e:=store.readVerifiedManifest(obj.manifestUUID,obj.manifestSHA256);mustOK(t,e)
  pieces,e:=store.authWritePieces(t.Context(),b);mustOK(t,e)
  mustOK(t,store.authPublish(&authRecord{SHA:sha256.Sum256(b),Size:int64(len(b)),Gen:1,Form:authFormPin,Pieces:pieces}))
  var parts [8][]byte
  var p [8]authPiece
  for i:=range parts{
   parts[i]=genRandomBytes(30920+int64(i),801+i)
   v,e:=store.authWritePieces(t.Context(),parts[i]);mustOK(t,e)
   if len(v)!=1{t.Fatal("fixture not a single physical chunk")}
   p[i]=v[0]
  }
  defer ma3204Point.Store(false)
  made:=0
  for _,count:=range []int{0,64,512}{
   for ;made<count;made++{
    x,y,z:=made/64,(made/8)%8,made%8
    h:=sha256.New()
    for _,k:=range []int{x,y,z}{h.Write(parts[k])}
    key:=[32]byte(h.Sum(nil))
    n:=int64(len(parts[x])+len(parts[y])+len(parts[z]))
    mustOK(t,store.authPublish(&authRecord{SHA:key,Size:n,Gen:1,Form:authFormPin,Pieces:[]authPiece{p[x],p[y],p[z]}}))
   }
   for round:=0;round<4;round++{
    ord:=[]int{0,1};if round%2==1{ord=[]int{1,0}}
    for _,arm:=range ord{
     ma3204Point.Store(arm==1)
     ma3204InventoryRows.Store(0)
     runtime.GC()
     var a,z runtime.MemStats;runtime.ReadMemStats(&a)
     tick:=time.Now();cpu:=fb13CPU()
     for j:=0;j<18;j++{
      handled,e:=store.authAvailable(man);mustOK(t,e)
      if !handled{t.Fatal("point case did not use real authority")}
     }
     ns:=time.Since(tick);cp:=fb13CPU()-cpu
     runtime.ReadMemStats(&z)
     rows:=ma3204InventoryRows.Load()
     if arm==1&&rows!=0||arm==0&&rows<int64((count+1)*18){t.Fatal("inventory not exercised",rows,count,arm)}
     t.Logf("MA3204_RESULT corpus=%s-%d round=%d arm=%d inventory_rows=%d alloc=%d elapsed_ns=%d cpu_ns=%d exact=18",t.Name(),count,round,arm,rows,z.TotalAlloc-a.TotalAlloc,ns.Nanoseconds(),cp.Nanoseconds())
     dest:=fmt.Sprintf("/b/copy-%d-%d-%d",count,round,arm)
     status,out,e:=cfg.signAndDo(context.Background(),http.MethodPut,dest,nil,map[string]string{"X-Amz-Copy-Source":"/b/src"});mustOK(t,e)
     if status.StatusCode!=200||!bytes.Contains(out,[]byte("CopyObjectResult")){t.Fatal("bad signed copy",status.StatusCode)}
     response,got,e:=cfg.signAndDo(context.Background(),http.MethodGet,dest,nil,nil);mustOK(t,e)
     if response.StatusCode!=200||!bytes.Equal(got,b){t.Fatal("signed exact content mismatch",count,round,arm,response.StatusCode)}
    }
   }
  }
  t.Log("MA3204 exact signed copy bodies=24")
 })
}
func TestMA3204BrokenClosureStillRefused(t *testing.T){
 ma3204Point.Store(true)
 defer ma3204Point.Store(false)
 TestAuthorityCopyAndRestoreOfBodyOnlyContent(t)
}
