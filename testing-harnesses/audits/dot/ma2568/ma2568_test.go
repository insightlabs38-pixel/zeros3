package main
import("crypto/sha256";"encoding/json";"os";"runtime";"strconv";"syscall";"testing";"time")
func TestMA2568ProcessPeak(t *testing.T){
 mode,e:=strconv.Atoi(os.Getenv("MA2568_MODE"));mustOK(t,e)
 if mode<0||mode>2{t.Fatal("invalid arm")}
 s,e:=OpenStore(os.Getenv("MA2568_STORE"));mustOK(t,e);defer s.Close()
 var result VerifyResult
 var a,b runtime.MemStats
 runtime.ReadMemStats(&a); begin:=time.Now()
 if mode<2{result,e=s.ma2566Control(true,false,false)}else{result,e=s.Verify(true)}
 elapsed:=time.Since(begin);runtime.ReadMemStats(&b)
 mustOK(t,e)
 if !result.OK()||result.CurrentRootCount!=120000{t.Fatal("incorrect native verification")}
 proof,e:=json.Marshal(result);mustOK(t,e)
 var peak syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&peak))
 t.Logf("MA2568 arm=%d soft=%s roots=%d ns=%d alloc=%d RSSpeak_KiB=%d report=%x",mode,os.Getenv("GOMEMLIMIT"),result.CurrentRootCount,elapsed.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,peak.Maxrss,sha256.Sum256(proof))
}
