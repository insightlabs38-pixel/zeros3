package main

import (
 "fmt"
 "io/fs"
 "os"
 "path/filepath"
 "syscall"
 "testing"
)

func lr636FileBlocks(t *testing.T,dir string)int64{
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
func lr636Seed(t *testing.T,lane string)(string,map[string][]byte){
 t.Helper()
 dir,e:=os.MkdirTemp(os.Getenv("LR636_EXT4"),"rebalance-release-")
 if e!=nil{t.Fatal(e)}
 t.Cleanup(func(){os.RemoveAll(dir)})
 s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
 if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 paths,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),lane+"-*.tar.gz"))
 if e!=nil||len(paths)!=4{t.Fatal("pinned release family required",len(paths),e)}
 sizes:=[]int{685073,871461,634197,941353,827113}
 want:=map[string][]byte{}
 for _,p:=range paths{
  blob,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)}
  for off,i:=0,0;off<len(blob);i++{
   end:=min(off+sizes[i%len(sizes)],len(blob));name:=fmt.Sprintf("part-%03d",i)
   b:=blob[off:end]
   if _,e=s.PutObject("b",name,b,"application/octet-stream",nil);e!=nil{t.Fatal(e)}
   want[name]=b;off=end
  }
 }
 if e=s.Close();e!=nil{t.Fatal(e)}
 return dir,want
}
func TestLR636PolicyRebalanceSmallHistoryBeforeOffload(t *testing.T){
 remote:=newDF22Remote(t)
 for _,lane:=range []string{"curl","nginx","zstd"}{
  for _,currentCold:=range []bool{false,true}{
   name:=fmt.Sprintf("%s-currentcold-%t",lane,currentCold)
   t.Run(name,func(t *testing.T){
    dir,want:=lr636Seed(t,lane)
    df22Init(t,dir,remote,name)
    if currentCold{
     if _,e:=tierPolicySet(dir,tierPolicyRule{Scope:"current",Bucket:"b",Tier:"cold"});e!=nil{t.Fatal(e)}
    }
    before:=lr636FileBlocks(t,dir)
    plain,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
    report,e:=plain.remoteOffload(DefaultRemoteOffloadOptions())
    if e!=nil{t.Fatal(e)}
    if e=plain.Close();e!=nil{t.Fatal(e)}
    opt:=rebalanceOptions{Apply:true, TargetBytes:defaultPackTargetBytes,Compress:true,Offload:true}
    res,e:=tierRebalance(dir,opt)
    if e!=nil||res.Offload==nil||!res.LiveSetOK{t.Fatalf("existing tier policy/placement: %+v %v",res,e)}
    after:=lr636FileBlocks(t,dir)
    df38Read(t,dir,want)
    verify,e:=OpenStore(dir)
    if e!=nil{t.Fatal(e)}
    deep,e:=verify.reachabilityScan(true,nil)
    closeErr:=verify.Close()
    if e!=nil||closeErr!=nil||!deep.OK(){t.Fatalf("cold and historical data verification: %v close %v",e,closeErr)}

    t.Logf("LR636 row %s initial_offload_candidates=%d rebalanced_offload_packs=%d remote_object_bytes=%d local_before=%d local_after=%d local_delta=%d",name,report.Packs,res.Offload.Packs,res.Offload.ObjectBytes,before,after,after-before)
   })
  }
 }
}
