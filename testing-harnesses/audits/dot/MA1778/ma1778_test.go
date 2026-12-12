//go:build linux

package main
import(
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "syscall"
 "testing"
 "time"
)

func TestMA1778PiggybackNativeOfflineShardCleanup(t *testing.T){
 g1CDCSpecific(t,"layout")
 df56Writer(t,false)
 old:=smallObjectSegments
 smallObjectSegments=false
 defer func(){smallObjectSegments=old;ma1778EmptyRetire=false}()
 data:=func(i int)[]byte{return b5Text(uint64(201000+i),8192+i%301)}
 for _,heavy:=range []bool{false,true}{
  for pair:=range 2{for step:=range 2{
   arm:=(pair+step)%2
   t.Run(fmt.Sprintf("%v/%d/%d",heavy,pair,arm),func(t *testing.T){
    ma1778Removed=0;ma1778EmptyRetire=arm==1
    root:=t.TempDir()
    s,e:=OpenStore(root);mustOK(t,e);defer s.Close()
    mustOK(t,s.CreateBucket("b"))
    var lives []int
    for i:=range 2048{
     k:=fmt.Sprintf("k-%05d",i)
     _,e:=s.PutObject("b",k,data(i),"application/octet-stream",nil);mustOK(t,e)
     keep:=i%4!=0
     if heavy{keep=i%8==0}
     if keep{lives=append(lives,i)}else{mustOK(t,s.DeleteObject("b",k))}
    }
    zero:=0
    p,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&zero});mustOK(t,e);mustOK(t,s.ApplyHistoryPrune(&p))
    copyDirs:=func()(int,int64){
     var n int;var b int64
     mustOK(t,filepath.WalkDir(filepath.Join(root,"chunks"),func(p string,ent os.DirEntry,e error)error{
      if e!=nil{return e};if !ent.IsDir(){return nil}
      st,e:=ent.Info();if e!=nil{return e}
      native,ok:=st.Sys().(*syscall.Stat_t);if !ok{return fmt.Errorf("native block metadata absent")}
      n++;b+=native.Blocks*512;return nil
     }))
     return n,b
    }
    count,bytesBefore:=copyDirs()
    dry,e:=s.gcOffline(false);mustOK(t,e)
    afterDry,afterDryBytes:=copyDirs()
    if afterDry!=count||afterDryBytes!=bytesBefore||ma1778Removed!=0||dry.ChunksUnreachable==0{
     t.Fatal("dry run changed native shard accounting or lack of expiry")
    }
    at:=time.Now();rep,e:=s.gcOffline(true);duration:=time.Since(at).Nanoseconds();mustOK(t,e)
    after,bytesAfter:=copyDirs()
    rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
    if !rr.OK()||rr.CurrentRootCount!=len(lives)||rep.ChunksDeleted!=dry.ChunksUnreachable||
      (arm==1&&(ma1778Removed==0||after>=count||bytesAfter>=bytesBefore)){
     t.Fatal("healthy native prune/delete accounting differs")
    }
    h,sig:=newTestServerAndSignerFor(t,s)
    for _,i:=range []int{lives[0],lives[len(lives)/2],lives[len(lives)-1]}{
     uri:=fmt.Sprintf("/b/k-%05d",i)
     q:=httptest.NewRequest(http.MethodGet,uri,nil);q.Header.Set("Range","bytes=0-4095")
     signTestRequest(t,q,sig,uri,"",nil,time.Now(),nil)
     w:=httptest.NewRecorder();h.ServeHTTP(w,q)
     if w.Code!=206||!bytes.Equal(w.Body.Bytes(),data(i)[:4096]){t.Fatal("retained native bytes differ")}
    }
    t.Logf("MA1778 row heavy=%v pair=%d arm=%d ns=%d before=%d after=%d before_bytes=%d after_bytes=%d removed=%d chunk_deletes=%d roots=%d",heavy,pair,arm,duration,count,after,bytesBefore,bytesAfter,ma1778Removed,rep.ChunksDeleted,rr.CurrentRootCount)
   })
  }}
 }
}
