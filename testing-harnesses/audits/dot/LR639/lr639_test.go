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
 "strings"
 "sync/atomic"
 "testing"
)

func lr639FileBlocks(t *testing.T,dir string)int64{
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
func lr639Seed(t *testing.T,lane string)(string,map[string][]byte,map[string][]byte){
 t.Helper()
 dir,e:=os.MkdirTemp(os.Getenv("LR639_EXT4"),"rebalance-release-")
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

func lr639SignedCurrent(t *testing.T,s *Store,k string,want []byte){
 t.Helper()
 service,sig:=newTestServerAndSignerFor(t,s)
 ts:=httptest.NewServer(service);defer ts.Close()
 resp:=doSignedRequest(t,ts.Client(),ts.URL,sig,http.MethodGet,"/b/"+k,nil,nil)
 got,e:=io.ReadAll(resp.Body);resp.Body.Close()
 if e!=nil||resp.StatusCode!=http.StatusOK||!bytes.Equal(got,want){t.Fatalf("current restore mismatch status=%d bytes=%d err=%v",resp.StatusCode,len(got),e)}
}

func TestLR639PriceHistoricalPromotionRebalance(t *testing.T){
 remote:=newDF22Remote(t)
 for _,lane:=range []string{"curl","nginx","zstd"}{
  for _,threshold:=range []int{0,5,15}{
  caseName:=fmt.Sprintf("%s-min%d",lane,threshold)
  t.Run(caseName,func(t *testing.T){
   dir,want,old:=lr639Seed(t,lane)
   df22Init(t,dir,remote,"price-promotion-"+caseName)
   var reads,writes atomic.Int64
   proxy:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,q *http.Request){
    bodyObject:=strings.Contains(q.URL.Path,"/packs/")||strings.Contains(q.URL.Path,"/bundles/")
    if bodyObject&&q.Method==http.MethodPut&&q.Body!=nil {
     q.Body=&lr639CountReadCloser{q.Body,&writes}
    }
    if bodyObject&&q.Method==http.MethodGet{w=&lr639CountResponse{ResponseWriter:w,n:&reads}}
    df38Forward(w,q,remote.url)
   }))
   defer proxy.Close()
   df38Repoint(t,dir,proxy.URL)

   opt:=rebalanceOptions{Apply:true,TargetBytes:defaultPackTargetBytes,Compress:true,Offload:true}
   first,e:=tierRebalance(dir,opt)
   if e!=nil||first.Offload==nil||first.Offload.Packs==0{t.Fatalf("initial historical offload %v",e)}
   base:=lr639FileBlocks(t,dir)
   const k="part-000"
   if bytes.Equal(want[k],old[k]){t.Fatal("need distinct saved historical file bytes")}
   closeRemoteStore(dir)
   s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
   rs,e:=remoteStoreFor(dir);if e!=nil{t.Fatal(e)}
   hs:=historyFor(t,s,"b",k);if len(hs)<3{t.Fatal("need three actual historical versions",len(hs))}
   before:=rs.snapshot()
   if _,_,e=s.RestoreObjectVersion("b",k,hs[0].versionID);e!=nil{t.Fatal(e)}
   afterRestore:=rs.snapshot()
   lr639SignedCurrent(t,s,k,old[k])
   afterRead:=rs.snapshot()
   if e=s.Close();e!=nil{t.Fatal(e)}
   closeRemoteStore(dir)
   readBefore,writeBefore:=reads.Load(),writes.Load()
   opt.MinMisplacedPercent=threshold
   to,e:=tierRebalance(dir,opt)
   maintenanceRead,maintenanceWrite:=reads.Load()-readBefore,writes.Load()-writeBefore
   if e!=nil||!to.LiveSetOK||to.Offload==nil{t.Fatalf("policy after promotion %v",e)}
   placed:=lr639FileBlocks(t,dir)
   closeRemoteStore(dir)
   s,e=OpenStore(dir);if e!=nil{t.Fatal(e)}
   defer s.Close()
   rs,e=remoteStoreFor(dir);if e!=nil{t.Fatal(e)}
   again:=rs.snapshot()
   lr639SignedCurrent(t,s,k,old[k])
   last:=rs.snapshot()
   rr,e:=s.reachabilityScan(true,nil);if e!=nil||!rr.OK(){t.Fatalf("post-promotion live data %v",e)}
   t.Logf("LR639 row %s bytes=%d ext4_initial=%d ext4_after_placement=%d promotion_gets=%d cold_read_bytes=%d subsequent_read_bytes=%d remote_maintenance_get_bytes=%d remote_maintenance_put_bytes=%d rebalance_read_bytes=%d rebalance_written_bytes=%d deferred=%d remote_new_packs=%d",caseName,len(old[k]),base,placed,afterRestore.Gets-before.Gets,afterRead.GetBytes-afterRestore.GetBytes,last.GetBytes-again.GetBytes,maintenanceRead,maintenanceWrite,to.BytesRead,to.BytesWritten,to.PacksDeferred,to.Offload.Packs)
  })
  }
 }
}

type lr639CountReadCloser struct {io.ReadCloser; n *atomic.Int64}
func(c *lr639CountReadCloser)Read(b []byte)(int,error){
 n,e:=c.ReadCloser.Read(b)
 c.n.Add(int64(n));return n,e
}
type lr639CountResponse struct{
 http.ResponseWriter
 n *atomic.Int64
 code int
}
func(c *lr639CountResponse)WriteHeader(code int){c.code=code;c.ResponseWriter.WriteHeader(code)}
func(c *lr639CountResponse)Write(b []byte)(int,error){
 n,e:=c.ResponseWriter.Write(b)
 if c.code==http.StatusOK||c.code==http.StatusPartialContent{c.n.Add(int64(n))}
 return n,e
}
