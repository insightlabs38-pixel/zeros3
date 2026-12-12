package main

import(
 "fmt"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "crypto/sha256"
 "testing"
 "time"
)

// Stable-tree comparator only. A product path would separately qualify the
// error ordering and directory identity during a shared layout change.
func ma1771StreamBytes(root string, isUnreachable func(string)bool, details bool)(fileScanTotals,error){
 var total fileScanTotals
 var walk func(string)error
 put:=func(info os.FileInfo,name string){
  size:=info.Size()
  total.totalBytes+=size;total.totalCount++
  if isUnreachable(name){total.unreachableBytes+=size;total.unreachableCount++}
 }
 walk=func(path string)error{
  f,e:=os.Open(path)
  if e!=nil{return e}
  defer f.Close()
  for {
   if details{
    list,e:=f.Readdir(256)
    for _,info:=range list{
     if info.IsDir(){
      if e:=walk(filepath.Join(path,info.Name()));e!=nil{return e}
     }else{put(info,info.Name())}
    }
    if e==io.EOF{return nil}
    if e!=nil{return e}
   }else{
    list,e:=f.ReadDir(256)
    for _,ent:=range list{
     if ent.IsDir(){
      if e:=walk(filepath.Join(path,ent.Name()));e!=nil{return e}
     }else{
      info,e:=ent.Info()
      if e!=nil{return e}
      put(info,ent.Name())
     }
    }
    if e==io.EOF{return nil}
    if e!=nil{return e}
   }
  }
 }
 st,e:=os.Lstat(root)
 if os.IsNotExist(e){return total,nil}
 if e!=nil{return total,e}
 if !st.IsDir(){put(st,st.Name());return total,nil}
 e=walk(root)
 return total,e
}


func TestMA1776ActualLooseChunkShardControl(t *testing.T){
 g1CDCSpecific(t,"layout")
 df56Writer(t,false)
 old:=smallObjectSegments
 smallObjectSegments=false
 defer func(){smallObjectSegments=old}()
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
 mustOK(t,s.CreateBucket("b"))
 for i:=range 2048{
  key:=fmt.Sprintf("object-%04d",i)
  _,e:=s.PutObject("b",key,b5Text(uint64(106100+i),8192+i%1100),"application/octet-stream",nil);mustOK(t,e)
  if i%7==0{mustOK(t,s.DeleteObject("b",key))}
 }
 zero:=0
 plan,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&zero});mustOK(t,e);mustOK(t,s.ApplyHistoryPrune(&plan))
 rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
 if !rr.OK(){t.Fatal("ordinary reachable chunk fixture failed")}
 dir:=filepath.Join(s.root,"chunks")
 predicate:=func(name string)bool{
  sum,ok:=hexDigest(name);return !ok||!rr.tbl.has(sum)
 }
 for stage:=range 2{
  if stage==1{
   for i:=range 2048{
    sha:=sha256.Sum256([]byte(fmt.Sprintf("known-empty-shard-%04d",i)))
    mustOK(t,os.MkdirAll(filepath.Dir(s.chunkPath(sha)),0700))
   }
  }
  var dirs int
  mustOK(t,filepath.WalkDir(dir,func(_ string,d os.DirEntry,e error)error{
   if e!=nil{return e}
   if d.IsDir(){dirs++}
   return nil
  }))
  want,e:=s.scanChunkFilesTbl(rr.tbl);mustOK(t,e)
  if want.totalCount<2000||want.unreachableCount==0{t.Fatal("genuine loose live and retired chunks should exercise classifier")}
  for pair:=range 7{for step:=range 2{
   arm:=(pair+step)%2
   var a,b runtime.MemStats;var got fileScanTotals
   runtime.ReadMemStats(&a);ts:=time.Now()
   if arm==0{got,e=s.scanChunkFilesTbl(rr.tbl)}else{got,e=ma1771StreamBytes(dir,predicate,true)}
   ns:=time.Since(ts).Nanoseconds();runtime.ReadMemStats(&b)
   mustOK(t,e)
   if got!=want{t.Fatal("actual native loose-chunk totals changed")}
   t.Logf("MA1776 row stage=%d pair=%d arm=%d ns=%d alloc=%d allocations=%d directories=%d files=%d unreachable=%d",stage,pair,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,dirs,got.totalCount,got.unreachableCount)
  }}
 }
}
