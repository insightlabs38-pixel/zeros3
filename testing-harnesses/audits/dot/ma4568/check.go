package main

import (
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "testing"
 "time"
)

func TestMA4568DirectorySync(t *testing.T){
 const top=24576
 if testing.Short(){t.Skip("the physical fixture is intentionally wide")}
 root:=t.TempDir()
 paths:=[]string{".","a","a/deeper","b","b.9","c","c/small"}
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 for _,p:=range paths[1:]{must(os.MkdirAll(filepath.Join(root,p),0700))}
 for i:=0;i<top;i++{
  dir:=root
  if i%4==0{dir=filepath.Join(root,"a","deeper")}
  if i%8==0{dir=filepath.Join(root,"c")}
  f,e:=os.OpenFile(filepath.Join(dir,fmt.Sprintf("obj-%07d",i)),os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600)
  must(e)
  if i%512==0{_,e=f.WriteString("zeroS3 restore sync fixture");must(e)}
  must(f.Close())
 }
 for r:=0;r<4;r++{
  var seen []string
  ma4568Synced=func(p string){d,e:=filepath.Rel(root,p);must(e);seen=append(seen,d)}
  runtime.GC()
  var a,b runtime.MemStats
  runtime.ReadMemStats(&a)
  start:=time.Now()
  must(syncTree(root))
  took:=time.Since(start)
  runtime.ReadMemStats(&b)
  if !slices.Equal(seen,paths){t.Fatal("different sync coverage/order",seen)}
  t.Logf("MA4568 round=%d files=%d exact_dirs=%d alloc=%d malloc=%d walk_us=%d",r,top,len(paths),b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,took.Microseconds())
 }
 ma4568Synced=func(path string){t.Error("non-directory triggered sync",path)}
 must(syncTree(filepath.Join(root,"obj-0000001")))
 if syncTree(filepath.Join(root,"not-there"))==nil{t.Fatal("missing root accepted")}
 ma4568Synced=func(string){}
}
