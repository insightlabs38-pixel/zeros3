//go:build linux

package main
import(
 "bytes"
 "errors"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "strings"
 "syscall"
 "testing"
 "time"
)

func TestLR589EmptyShardBlocksAfterOfflineGC(t *testing.T){
 g1CDCSpecific(t,"layout")
 df56Writer(t,false)
 old:=smallObjectSegments
 smallObjectSegments=false
 defer func(){smallObjectSegments=old}()
 root:=t.TempDir()
 s,e:=OpenStore(root);mustOK(t,e);defer func(){if s!=nil{s.Close()}}()
 mustOK(t,s.CreateBucket("b"))
 for i:=range 4096{
  key:=fmt.Sprintf("key-%05d",i)
  _,e:=s.PutObject("b",key,b5Text(uint64(146000+i),8192+i%1024),"application/octet-stream",nil);mustOK(t,e)
  if i%8!=0{mustOK(t,s.DeleteObject("b",key))}
 }
 zero:=0
 plan,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&zero});mustOK(t,e);mustOK(t,s.ApplyHistoryPrune(&plan))
 _,e=s.gcOffline(true);mustOK(t,e)
 rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
 if !rr.OK()||rr.CurrentRootCount!=512{t.Fatal("normal offline GC survivor fixture incomplete")}
 chunkRoot:=filepath.Join(root,"chunks")
 auditDirs:=func()([]string,int64){
  var dirs []string;var blocks int64
  mustOK(t,filepath.WalkDir(chunkRoot,func(p string,d os.DirEntry,e error)error{
   if e!=nil{return e}
   if !d.IsDir(){return nil}
   info,e:=d.Info();if e!=nil{return e}
   v,ok:=info.Sys().(*syscall.Stat_t);if !ok{return fmt.Errorf("missing native directory blocks")}
   dirs=append(dirs,p);blocks+=v.Blocks*512
   return nil
  }))
  return dirs,blocks
 }
 oldTotals,e:=s.scanChunkFilesTbl(rr.tbl);mustOK(t,e)
 if oldTotals.totalCount<512||oldTotals.unreachableCount!=0{t.Fatal("unexpected post-GC materialization")}
 before,blocksBefore:=auditDirs()
 if len(before)<512{t.Fatal("native two-level fanout absent")}
 var removed int
 for stage:=range 2{
  if stage==1{
   // An isolated, exclusively opened scratch store. Rmdir cannot remove a file
   // or a nonempty shard. Never try this during ordinary publication.
   slices.SortFunc(before,func(a,b string)int{
    return strings.Count(b,string(os.PathSeparator))-strings.Count(a,string(os.PathSeparator))
   })
   for _,p:=range before{
    if p==chunkRoot{continue}
    e:=syscall.Rmdir(p)
    if e==nil{removed++;continue}
    if errors.Is(e,syscall.ENOTEMPTY)||errors.Is(e,syscall.EEXIST){continue}
    mustOK(t,e)
   }
   if removed==0{t.Fatal("no empty native shard directories recovered")}
  }
  dirs,blocks:=auditDirs()
  if stage==1&&blocks>=blocksBefore{t.Fatal("did not observe physical directory block recovery")}
  for pair:=range 7{
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a);at:=time.Now()
   got,e:=s.scanChunkFilesTbl(rr.tbl)
   ns:=time.Since(at).Nanoseconds();runtime.ReadMemStats(&b)
   mustOK(t,e)
   if got!=oldTotals{t.Fatal("native byte/file reachability accounting changed")}
   t.Logf("LR589 row stage=%d round=%d ns=%d alloc=%d allocations=%d dirs=%d dir_blocks=%d files=%d bytes=%d removed=%d",stage,pair,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,len(dirs),blocks,got.totalCount,got.totalBytes,removed)
  }
 }
 mustOK(t,s.Close())
 s,e=OpenStore(root);mustOK(t,e)
 h,signer:=newTestServerAndSignerFor(t,s)
 for i:=0;i<4096;i+=512{
  uri:=fmt.Sprintf("/b/key-%05d",i)
  q:=httptest.NewRequest(http.MethodGet,uri,nil);q.Header.Set("Range","bytes=0-4095")
  signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
  w:=httptest.NewRecorder();h.ServeHTTP(w,q)
  want:=b5Text(uint64(146000+i),8192+i%1024)
  if w.Code!=206||!bytes.Equal(w.Body.Bytes(),want[:4096]){t.Fatal("exact native survivor after reopen differs")}
 }
}
