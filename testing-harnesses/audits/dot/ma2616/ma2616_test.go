package main
import(
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "os"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)
func TestMA2616Fixture(t *testing.T){
 l:=&authLab{t:t,dir:os.Getenv("MA2616_STORE"),want:map[string][]byte{}}
 l.open();defer l.close()
 mustOK(t,l.s.CreateBucket("b"))
 for f:=range 8 {
  buf:=genRandomBytes(int64(261600+f),2<<20)
  l.put(fmt.Sprintf("family/%02d/base",f),slices.Clone(buf))
  for v:=range 3{
   for i:=v*19+17;i<len(buf);i+=96 {buf[i]^=byte(31+v)}
   l.put(fmt.Sprintf("family/%02d/v%d",f,v),slices.Clone(buf))
  }
 }
 l.migrate(AuthPolicy{MinSaving:.05,MaxDepth:3,AllowDelta:true})
 l.reclaim()
 rr:=df87Scan(t,l.s)
 if len(rr.AuthLive)<24{t.Fatal("retained native proofs not exercised",len(rr.AuthLive))}
}
func TestMA2616ProofPeak(t *testing.T){
 s,e:=OpenStore(os.Getenv("MA2616_STORE"));mustOK(t,e);defer s.Close()
 var a,b runtime.MemStats
 runtime.ReadMemStats(&a);start:=time.Now()
 result,e:=s.Verify(true)
 elapsed:=time.Since(start);runtime.ReadMemStats(&b)
 mustOK(t,e)
 if !result.OK()||result.AuthoritiesVerified<24||result.CurrentRootCount!=32{t.Fatalf("native proof cohort changed: %+v",result)}
 report,e:=json.Marshal(result);mustOK(t,e)
 var r syscall.Rusage;mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&r))
 t.Logf("MA2616 arm=%s cap=%s authorities=%d roots=%d ns=%d alloc=%d RSSpeak_KiB=%d report=%x",os.Getenv("MA2616_ARM"),os.Getenv("GOMEMLIMIT"),result.AuthoritiesVerified,result.CurrentRootCount,elapsed.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,r.Maxrss,sha256.Sum256(report))
}
