//go:build linux

package main
import(
 "fmt"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "syscall"
 "testing"
 "time"
)

// Stable-leaf trial. Keep the incumbent path for any nested directory,
// unconfirmed path identity, observed mutation, or read error.
func ma1773LeafOnce(root string,unreachable func(string)bool,afterBatch func())(fileScanTotals,bool){
 var t fileScanTotals
 before,e:=os.Lstat(root)
 if e!=nil||!before.IsDir(){return t,false}
 f,e:=os.OpenFile(root,os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW,0)
 if e!=nil{return t,false}
 defer f.Close()
 open,e:=f.Stat()
 if e!=nil||!os.SameFile(open,before){return t,false}
 a,ok:=open.Sys().(*syscall.Stat_t)
 if !ok{return t,false}
 for {
  fs,e:=f.Readdir(256)
  for _,fi:=range fs {
   if fi.IsDir(){return t,false}
   size:=fi.Size();t.totalBytes+=size;t.totalCount++
   if unreachable(fi.Name()){t.unreachableBytes+=size;t.unreachableCount++}
  }
  if afterBatch!=nil{afterBatch();afterBatch=nil}
  if e==io.EOF{break}
  if e!=nil{return t,false}
 }
 fdEnd,e:=f.Stat()
 if e!=nil{return t,false}
 b,ok:=fdEnd.Sys().(*syscall.Stat_t)
 if !ok||a.Ctim!=b.Ctim||a.Mtim!=b.Mtim||a.Size!=b.Size{return t,false}
 namedEnd,e:=os.Lstat(root)
 if e!=nil||!namedEnd.IsDir()||!os.SameFile(fdEnd,namedEnd){return t,false}
 c,ok:=namedEnd.Sys().(*syscall.Stat_t)
 if !ok||b.Ctim!=c.Ctim||b.Mtim!=c.Mtim||b.Size!=c.Size{return t,false}
 return t,true
}

func TestMA1773GuardedManifestLeafTotals(t *testing.T){
 for _,shape:=range []string{"flat","nested"}{
  t.Run(shape,func(t *testing.T){
   d:=t.TempDir()
   root:=d
   if shape=="nested"{root=filepath.Join(d,"a");mustOK(t,os.Mkdir(root,0700))}
   for i:=range 4096{
    k:=fmt.Sprintf("%08x",i)
    if i%5==0{k+="-orphan"}
    mustOK(t,os.WriteFile(filepath.Join(root,k),make([]byte,1+i%57),0600))
   }
   unreachable:=func(k string)bool{return strings.HasSuffix(k,"-orphan")}
   want,e:=walkFileBytes(d,unreachable);mustOK(t,e)
   for pair:=range 7{for step:=range 2{
    arm:=(pair+step)%2
    var a,b runtime.MemStats
    var got fileScanTotals
    var used bool
    runtime.ReadMemStats(&a);ts:=time.Now()
    if arm==1{got,used=ma1773LeafOnce(d,unreachable,nil)}
    if !used{got,e=walkFileBytes(d,unreachable);mustOK(t,e)}
    ns:=time.Since(ts).Nanoseconds();runtime.ReadMemStats(&b)
    if got!=want||used!=(arm==1&&shape=="flat"){t.Fatal("guarded totals or fallback differ")}
    t.Logf("MA1773 row shape=%s pair=%d arm=%d ns=%d alloc=%d allocations=%d accepted=%v count=%d",shape,pair,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,used,got.totalCount)
   }}
   if shape=="flat"{
    mutate:=func(){mustOK(t,os.WriteFile(filepath.Join(d,"normal-addition"),[]byte("new"),0600))}
    if _,ok:=ma1773LeafOnce(d,unreachable,mutate);ok{t.Fatal("changed native directory was accepted")}
    got,e:=walkFileBytes(d,unreachable);mustOK(t,e)
    if got.totalCount!=want.totalCount+1||got.totalBytes!=want.totalBytes+3{t.Fatal("normal fallback not exact after addition")}
   }
  })
 }
}
