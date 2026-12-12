package main

import (
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "sync/atomic"
 "testing"
)

func TestMA1991RestoreUsesBoundedGroupedRecall(t *testing.T){
 r:=newDF22Remote(t)
 for _,lane:=range []struct{name string; n int; below int64; expect int64}{
  {"singles",8,0,8},{"bundles",32,4<<20,9},
 }{
  t.Run(lane.name,func(t *testing.T){
   dir,want:=df38Setup(t,r,lane.name,lane.n,lane.below)
   var get atomic.Int64
   p:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,q *http.Request){
    if q.Method==http.MethodGet&&q.Header.Get("Range")!=""{get.Add(1)}
    df38Forward(w,q,r.url)
   }))
   defer p.Close()
   df38Repoint(t,dir,p.URL)
   base:=t.TempDir()
   art:=filepath.Join(base,"artifact")
   df38Backup(t,dir,art)
   out:=filepath.Join(base,"local")
   before:=get.Load()
   rep,e:=RemoteBackupRestore(RemoteRestoreOptions{Artifact:art,Dest:out,Mode:"local"})
   if e!=nil{t.Fatal(e)}
   count:=get.Load()-before
   if rep.RecalledPacks!=lane.n||count!=lane.expect{
    t.Fatalf("signed restore recalled %d with %d gets; want %d/%d",rep.RecalledPacks,count,lane.n,lane.expect)
   }
   if f,e:=os.Stat(filepath.Join(out,remoteConfigName));!os.IsNotExist(e){t.Fatalf("local restore kept remote dependency: %v %v",f,e)}
   df38Read(t,out,want)
   t.Logf("MA1991 restore %s packs=%d exact_objects=%d range_gets=%d physical_pack_bytes=%d",lane.name,rep.RecalledPacks,len(want),count,rep.RecalledBytes)
  })
 }
}
func TestMA1991GroupedRecallBudgetAndDenseGuard(t *testing.T){
 const width int64=4<<20
 mk:=func(n,gap int,size int64)[]restoreRecallMember{
  var res []restoreRecallMember
  for i:=0;i<n;i++{
   c:=remoteSidecar{ID:fmt.Sprintf("%064x",i+1),Offset:int64(i)*(size+int64(gap)),Size:size,IndexOffset:size-768,ObjectSize:int64(n)*(size+int64(gap)),ObjectSHA256:fmt.Sprintf("%064x",42)}
   res=append(res,restoreRecallMember{side:c})
  }
  return res
 }
 if w:=planRestoreRecallGroup(mk(8,0,1<<20),width);len(w)!=2{t.Fatalf("dense plan windows %v",w)}
 for _,g:=range [][]restoreRecallMember{mk(1,0,1<<20),mk(8,16<<10,1<<20),mk(4097,0,1<<20),mk(8,0,3<<30)}{
  if w:=planRestoreRecallGroup(g,width);w!=nil{t.Fatalf("unexpected acceptance of non-improving or oversized shape %v",len(w))}
 }
}
