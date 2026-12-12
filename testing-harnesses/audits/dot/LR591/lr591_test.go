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
 "slices"
 "strings"
 "syscall"
 "testing"
 "time"
)

func TestLR591DirectoryRebirthAfterOfflineCleanup(t *testing.T){
 g1CDCSpecific(t,"layout")
 df56Writer(t,false)
 old:=smallObjectSegments
 smallObjectSegments=false
 defer func(){smallObjectSegments=old}()
 body:=func(i int)[]byte{return b5Text(uint64(152000+i),8192+i%512)}
 for _,returning:=range []bool{false,true}{
  for repeat:=range 2{for step:=range 2{
   clean:=(repeat+step)%2!=0
   t.Run(fmt.Sprintf("%v/%d/%v",returning,repeat,clean),func(t *testing.T){
    root:=t.TempDir()
    s,e:=OpenStore(root);mustOK(t,e);defer s.Close()
    mustOK(t,s.CreateBucket("b"))
    var former []int
    for i:=range 1536{
     key:=fmt.Sprintf("old-%05d",i)
     _,e:=s.PutObject("b",key,body(i),"application/octet-stream",nil);mustOK(t,e)
     if i%4!=0 {former=append(former,i);mustOK(t,s.DeleteObject("b",key))}
    }
    zero:=0
    plan,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&zero});mustOK(t,e);mustOK(t,s.ApplyHistoryPrune(&plan))
    _,e=s.gcOffline(true);mustOK(t,e)
    base:=filepath.Join(root,"chunks")
    dirs:=func()([]string,int64){
     var rows []string;var blocks int64
     mustOK(t,filepath.WalkDir(base,func(p string,d os.DirEntry,e error)error{
      if e!=nil{return e}
      if !d.IsDir(){return nil}
      info,e:=d.Info();if e!=nil{return e}
      st,ok:=info.Sys().(*syscall.Stat_t);if !ok{return fmt.Errorf("native directory blocks unavailable")}
      rows=append(rows,p);blocks+=st.Blocks*512
      return nil
     }))
     return rows,blocks
    }
    init,initBlocks:=dirs()
    removed:=0
    if clean{
     // Fixture is exclusively owned and has no publisher during this phase.
     slices.SortFunc(init,func(a,b string)int{return strings.Count(b,"/")-strings.Count(a,"/")})
     for _,p:=range init{
      if p==base{continue}
      e:=syscall.Rmdir(p)
      if e==nil{removed++;continue}
      if !errors.Is(e,syscall.ENOTEMPTY)&&!errors.Is(e,syscall.EEXIST){mustOK(t,e)}
     }
    }
    after,afterBlocks:=dirs()
    if clean&&(removed==0||afterBlocks>=initBlocks){t.Fatal("no physical cleanup lane exercised")}
    seed:=func(i int)int{if returning{return former[i]};return 100000+i}
    start:=time.Now()
    for i:=range 768{
     _,e:=s.PutObject("b",fmt.Sprintf("new-%05d",i),body(seed(i)),"application/octet-stream",nil);mustOK(t,e)
    }
    ns:=time.Since(start).Nanoseconds()
    end,endBlocks:=dirs()
    rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
    if !rr.OK()||rr.CurrentRootCount!=1152{t.Fatal("native survivors/new content incomplete")}
    h,sig:=newTestServerAndSignerFor(t,s)
    for i:=0;i<768;i+=96{
     uri:=fmt.Sprintf("/b/new-%05d",i)
     q:=httptest.NewRequest(http.MethodGet,uri,nil);q.Header.Set("Range","bytes=0-4095")
     signTestRequest(t,q,sig,uri,"",nil,time.Now(),nil)
     w:=httptest.NewRecorder();h.ServeHTTP(w,q)
     if w.Code!=206||!bytes.Equal(w.Body.Bytes(),body(seed(i))[:4096]){t.Fatal("exact native bytes differed")}
    }
    t.Logf("LR591 row returning=%v repeat=%d clean=%v initial_dirs=%d initial_blocks=%d after_gc_dirs=%d after_gc_blocks=%d final_dirs=%d final_blocks=%d removed=%d ingest_ns=%d roots=%d",returning,repeat,clean,len(init),initBlocks,len(after),afterBlocks,len(end),endBlocks,removed,ns,rr.CurrentRootCount)
   })
  }}
 }
}
