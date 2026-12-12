package main

import (
 "fmt"
 "bytes"
 "io"
 "net/http"
 "net/http/httptest"
 "io/fs"
 "os"
 "path/filepath"
 "syscall"
 "testing"
)

func lr646FileBlocks(t *testing.T,dir string)int64{
 t.Helper()
 var volume syscall.Statfs_t
 if e:=syscall.Statfs(dir,&volume);e!=nil||volume.Type!=0xef53{t.Fatalf("expected ext4 workspace %#x %v",volume.Type,e)}
 var bytes int64
 e:=filepath.WalkDir(dir,func(p string,d fs.DirEntry,e error)error{
  if e!=nil{return e}
  if d.Type().IsRegular(){bytes+=allocatedBytes(p)}
  return nil
 })
 if e!=nil{t.Fatal(e)}
 return bytes
}
func lr646Seed(t *testing.T,lane string)(string,map[string][]byte,map[string][]byte){
 t.Helper()
 dir,e:=os.MkdirTemp(os.Getenv("LR646_EXT4"),"rebalance-release-")
 if e!=nil{t.Fatal(e)}
 t.Cleanup(func(){os.RemoveAll(dir)})
 s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
 if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 paths,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),lane+"-*.tar.gz"))
 if e!=nil||len(paths)!=4{t.Fatal("pinned release family required",len(paths),e)}
 sizes:=[]int{685073,871461,634197,941353,827113}
 want:=map[string][]byte{}
 oldest:=map[string][]byte{}
 for _,p:=range paths{
  blob,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)}
  for off,i:=0,0;off<len(blob);i++{
   end:=min(off+sizes[i%len(sizes)],len(blob));name:=fmt.Sprintf("part-%03d",i)
   b:=blob[off:end]
   if _,e=s.PutObject("b",name,b,"application/octet-stream",nil);e!=nil{t.Fatal(e)}
   if oldest[name]==nil{oldest[name]=b}
   want[name]=b;off=end
  }
 }
 if e=s.Close();e!=nil{t.Fatal(e)}
 return dir,want,oldest
}

func lr646SignedCurrent(t *testing.T,s *Store,k string,want []byte){
 t.Helper()
 service,sig:=newTestServerAndSignerFor(t,s)
 ts:=httptest.NewServer(service);defer ts.Close()
 resp:=doSignedRequest(t,ts.Client(),ts.URL,sig,http.MethodGet,"/b/"+k,nil,nil)
 got,e:=io.ReadAll(resp.Body);resp.Body.Close()
 if e!=nil||resp.StatusCode!=http.StatusOK||!bytes.Equal(got,want){t.Fatalf("current restore mismatch status=%d bytes=%d err=%v",resp.StatusCode,len(got),e)}
}

func TestLR646CurrentPersistentCacheAfterHistoricalPromotion(t *testing.T) {
 remote:=newDF22Remote(t)
 for _,lane:=range []string{"curl","nginx","zstd"} {
  for _,capBytes:=range []int64{0,64<<10,2<<20}{
   name:=fmt.Sprintf("%s-cache-%d",lane,capBytes)
   t.Run(name,func(t *testing.T){
    remoteDiskCacheBytes=0
    defer func(){remoteDiskCacheBytes=0}()
    dir,want,old:=lr646Seed(t,lane)
    df22Init(t,dir,remote,"cache-promotion-"+name)
    opt:=rebalanceOptions{Apply:true,TargetBytes:defaultPackTargetBytes,Compress:true,Offload:true}
    placed,e:=tierRebalance(dir,opt)
    if e!=nil||placed.Offload==nil||placed.Offload.Packs==0{t.Fatalf("ordinary history offload: %+v %v",placed,e)}
    const k="part-000"
    if bytes.Equal(want[k],old[k]){t.Fatal("fixture requires different version bodies")}
    s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
    h:=historyFor(t,s,"b",k);if len(h)<3{t.Fatal("need three historical versions")}
    if _,_,e=s.RestoreObjectVersion("b",k,h[0].versionID);e!=nil{t.Fatal(e)}
    if e=s.Close();e!=nil{t.Fatal(e)}
    closeRemoteStore(dir)
    before:=lr646FileBlocks(t,dir)
    remoteDiskCacheBytes=capBytes
    for p:=range 3{
     s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
     rs,e:=remoteStoreFor(dir);if e!=nil{t.Fatal(e)}
     a:=rs.snapshot()
     lr646SignedCurrent(t,s,k,old[k])
     z:=rs.snapshot()
     if e=s.Close();e!=nil{t.Fatal(e)}
     closeRemoteStore(dir)
     after:=lr646FileBlocks(t,dir)
     t.Logf("LR646 row %s phase=%d cache_limit=%d get_requests=%d get_bytes=%d disk_hits=%d disk_writes=%d additional_local=%d backed_view=%d",lane,p,capBytes,z.Gets-a.Gets,z.GetBytes-a.GetBytes,z.DiskHits-a.DiskHits,z.DiskWrites-a.DiskWrites,after-before,z.DiskBytes)
    }
    s,e=OpenStore(dir);if e!=nil{t.Fatal(e)}
    defer s.Close()
    deep,e:=s.reachabilityScan(true,nil);if e!=nil||!deep.OK(){t.Fatalf("exact reachable body check %v",e)}
   })
  }
 }
}
