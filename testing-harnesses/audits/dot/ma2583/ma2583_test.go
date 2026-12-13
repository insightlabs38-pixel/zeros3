package main
import("archive/tar";"bytes";"compress/gzip";"fmt";"io";"maps";"net/http";"os";"runtime";"slices";"testing";"time")
func ma2583Source(t *testing.T,name string)map[string][]byte{
 f,e:=os.Open(name);mustOK(t,e);defer f.Close()
 z,e:=gzip.NewReader(f);mustOK(t,e);defer z.Close()
 tr:=tar.NewReader(z)
 files:=map[string][]byte{}
 n:=0
 for {
  h,e:=tr.Next()
  if e==io.EOF{break};mustOK(t,e)
  if h.Typeflag!=tar.TypeReg||h.Size<512||h.Size>64<<10{continue}
  n++
  if n%7!=0{continue}
  b,e:=io.ReadAll(tr);mustOK(t,e)
  files[fmt.Sprintf("d%03d/f%06d",n/100,n)]=b
  if len(files)==992{break}
 }
 if len(files)!=992{t.Fatal("not enough real file members",len(files))}
 return files
}
func TestMA2583ActualSignedRosterWindow(t *testing.T){
 files:=ma2583Source(t,os.Getenv("MA2583_FIXTURE"))
 keys:=slices.Sorted(maps.Keys(files))
 for _, n:=range []int{32,256,992}{
  selected:=make(map[string][]byte,n)
  for _,k:=range keys[:n]{selected[k]=files[k]}
  root:=t.TempDir()
  writeDirSyncTree(t,root,selected)
  var want syncStats
  var traffic int64
  var numBulk,numCommit int
  for rep:=range 3{
   for j:=range 3{
    arm:=(j+rep)%3
    ma2583UseStock.Store(arm<2)
    dst:=newDF86Peer(t,"b")
    cfg:=dst.cfg();cfg.Workers=2
    var a,b runtime.MemStats
    runtime.GC();runtime.ReadMemStats(&a);start:=time.Now()
    got,e:=syncDirectory(root,"b","",cfg)
    took:=time.Since(start);runtime.ReadMemStats(&b);mustOK(t,e)
    if !got.OK()||got.Synced!=n{t.Fatalf("unexpected sync status: n=%d %+v",n,got)}
    bulk:=dst.count(http.MethodPost+" "+zeros3BulkUploadPath)
    commit:=dst.count(http.MethodPost+" "+nativeBatchCommit)
    if bulk==0||commit==0{t.Fatal("fixture did not take signed native windows")}
    dst.mu.Lock();u:=dst.uploaded;dst.mu.Unlock()
    if rep==0&&j==0{want=got.Stats;traffic=u;numBulk=bulk;numCommit=commit}
    if got.Stats!=want||traffic!=u||numBulk!=bulk||numCommit!=commit{t.Fatal("signed traffic or report changed",n,arm,got.Stats)}
    for k,wantBody:=range selected {
     _,data,e:=dst.srv.store.GetObject("b",k);mustOK(t,e)
     if !bytes.Equal(wantBody,data){t.Fatalf("data differs %s",k)}
    }
    dst.ts.Close()
    mustOK(t,dst.srv.store.Close())
    t.Logf("MA2583 files=%d rep=%d arm=%d ns=%d alloc=%d bulk=%d commits=%d wire=%d",n,rep,arm,took.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,bulk,commit,u)
   }
  }
 }
}
