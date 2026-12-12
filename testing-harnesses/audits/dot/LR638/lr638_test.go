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

func lr638FileBlocks(t *testing.T,dir string)int64{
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
func lr638Seed(t *testing.T,lane string)(string,map[string][]byte,map[string][]byte){
 t.Helper()
 dir,e:=os.MkdirTemp(os.Getenv("LR638_EXT4"),"rebalance-release-")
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

func lr638SignedCurrent(t *testing.T,s *Store,k string,want []byte){
 t.Helper()
 service,sig:=newTestServerAndSignerFor(t,s)
 ts:=httptest.NewServer(service);defer ts.Close()
 resp:=doSignedRequest(t,ts.Client(),ts.URL,sig,http.MethodGet,"/b/"+k,nil,nil)
 got,e:=io.ReadAll(resp.Body);resp.Body.Close()
 if e!=nil||resp.StatusCode!=http.StatusOK||!bytes.Equal(got,want){t.Fatalf("current restore mismatch status=%d bytes=%d err=%v",resp.StatusCode,len(got),e)}
}

func TestLR638ReadPromotedHistoryBeforeAndAfterPlacement(t *testing.T){
 remote:=newDF22Remote(t)
 for _,lane:=range []string{"curl","nginx","zstd"}{
  t.Run(lane,func(t *testing.T){
   dir,want,old:=lr638Seed(t,lane)
   df22Init(t,dir,remote,"promote-history-"+lane)
   opt:=rebalanceOptions{Apply:true,TargetBytes:defaultPackTargetBytes,Compress:true,Offload:true}
   first,e:=tierRebalance(dir,opt)
   if e!=nil||first.Offload==nil||first.Offload.Packs==0{t.Fatalf("initial historical offload %v",e)}
   base:=lr638FileBlocks(t,dir)
   const k="part-000"
   if bytes.Equal(want[k],old[k]){t.Fatal("need distinct saved historical file bytes")}
   closeRemoteStore(dir)
   s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
   rs,e:=remoteStoreFor(dir);if e!=nil{t.Fatal(e)}
   hs:=historyFor(t,s,"b",k);if len(hs)<3{t.Fatal("need three actual historical versions",len(hs))}
   before:=rs.snapshot()
   if _,_,e=s.RestoreObjectVersion("b",k,hs[0].versionID);e!=nil{t.Fatal(e)}
   afterRestore:=rs.snapshot()
   lr638SignedCurrent(t,s,k,old[k])
   afterRead:=rs.snapshot()
   if e=s.Close();e!=nil{t.Fatal(e)}
   closeRemoteStore(dir)
   to,e:=tierRebalance(dir,opt)
   if e!=nil||!to.LiveSetOK||to.Offload==nil{t.Fatalf("policy after promotion %v",e)}
   placed:=lr638FileBlocks(t,dir)
   closeRemoteStore(dir)
   s,e=OpenStore(dir);if e!=nil{t.Fatal(e)}
   defer s.Close()
   rs,e=remoteStoreFor(dir);if e!=nil{t.Fatal(e)}
   again:=rs.snapshot()
   lr638SignedCurrent(t,s,k,old[k])
   last:=rs.snapshot()
   rr,e:=s.reachabilityScan(true,nil);if e!=nil||!rr.OK(){t.Fatalf("post-promotion live data %v",e)}
   t.Logf("LR638 row %s bytes=%d ext4_initial=%d ext4_after_placement=%d promotion_gets=%d pre_placement_read_gets=%d pre_placement_wire=%d post_placement_read_gets=%d post_placement_wire=%d new_offload_packs=%d",lane,len(old[k]),base,placed,afterRestore.Gets-before.Gets,afterRead.Gets-afterRestore.Gets,afterRead.GetBytes-afterRestore.GetBytes,last.Gets-again.Gets,last.GetBytes-again.GetBytes,to.Offload.Packs)
  })
 }
}
