package main
import(
 "compress/gzip"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "runtime"
 "syscall"
 "testing"
 "time"
)
func TestMA2614NativeFixture(t *testing.T){
 s,e:=OpenStore(os.Getenv("MA2614_STORE"));mustOK(t,e);defer s.Close()
 mustOK(t,s.CreateBucket("b"))
 for idx,path:=range []string{os.Getenv("MA2614_OLDER"),os.Getenv("MA2614_NEWER")}{
  f,e:=os.Open(path);mustOK(t,e)
  z,e:=gzip.NewReader(f);mustOK(t,e)
  d,e:=io.ReadAll(io.LimitReader(z,96<<20));mustOK(t,e)
  if len(d)>=96<<20{t.Fatal("unbounded archive fixture")}
  mustOK(t,z.Close());mustOK(t,f.Close())
  key:=fmt.Sprintf("src/%d",idx)
  _,e=s.PutObject("b",key,d,"application/octet-stream",nil);mustOK(t,e)
  for j:=range 96 {
   _,_,e=s.CopyObject(CopyObjectRequest{SrcBucket:"b",SrcKey:key,DstBucket:"b",DstKey:fmt.Sprintf("copy/%02d/%03d",idx,j)})
   mustOK(t,e)
  }
 }
}
func TestMA2614NativeProof(t *testing.T){
 s,e:=OpenStore(os.Getenv("MA2614_STORE"));mustOK(t,e);defer s.Close()
 var a,b runtime.MemStats
 runtime.ReadMemStats(&a);start:=time.Now()
 res,e:=s.Verify(true)
 elapsed:=time.Since(start);runtime.ReadMemStats(&b);mustOK(t,e)
 if !res.OK()||res.CurrentRootCount!=194{t.Fatalf("unexpected native result: %+v",res)}
 report,e:=json.Marshal(res);mustOK(t,e)
 var peak syscall.Rusage;mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&peak))
 t.Logf("MA2614 arm=%s cap=%s roots=%d ns=%d alloc=%d RSSpeak_KiB=%d report=%x",os.Getenv("MA2614_ARM"),os.Getenv("GOMEMLIMIT"),res.CurrentRootCount,elapsed.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,peak.Maxrss,sha256.Sum256(report))
}
