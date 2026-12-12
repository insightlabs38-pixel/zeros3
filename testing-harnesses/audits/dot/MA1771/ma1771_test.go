package main

import(
 "fmt"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "strings"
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

func TestMA1771StableLooseFileAccounting(t *testing.T){
 for _,variant:=range []string{"small","flat","sharded"}{
  t.Run(variant,func(t *testing.T){
   root:=t.TempDir()
   n:=16<<10
   if variant=="small"{n=128}
   var first string
   for i:=range n{
    name:=fmt.Sprintf("manifest-%06x",i)
    if i%11==0{name+="-obsolete"}
    dir:=root
    if variant=="sharded"{
     dir=filepath.Join(root,fmt.Sprintf("%02x",i%256))
     if i<256{mustOK(t,os.Mkdir(dir,0700))}
    }
    body:=make([]byte,17+i%192)
    dest:=filepath.Join(dir,name)
    if i==0{first=dest}
    mustOK(t,os.WriteFile(dest,body,0600))
   }
   // A normal symlink to a fixture file counts as a directory entry, not a copy.
   mustOK(t,os.Symlink(first,filepath.Join(root,"manifest-link")))
   unreachable:=func(name string)bool{return strings.HasSuffix(name,"-obsolete")}
   want,e:=walkFileBytes(root,unreachable);mustOK(t,e)
   if want.totalCount!=n+1||want.unreachableCount==0{t.Fatal("native file count control failed")}
   for pair:=range 7{for step:=range 3{
    arm:=(pair+step)%3
    var a,b runtime.MemStats
    var got fileScanTotals
    runtime.ReadMemStats(&a);ts:=time.Now()
    if arm==0{got,e=walkFileBytes(root,unreachable)}else{got,e=ma1771StreamBytes(root,unreachable,arm==2)}
    ns:=time.Since(ts).Nanoseconds();runtime.ReadMemStats(&b);mustOK(t,e)
    if got!=want{t.Fatalf("native loose-file totals differ: %+v vs %+v",got,want)}
    t.Logf("MA1771 row fixture=%s pair=%d arm=%d ns=%d alloc=%d allocations=%d files=%d bytes=%d obsolete=%d",variant,pair,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,got.totalCount,got.totalBytes,got.unreachableCount)
   }}
  })
 }
}
