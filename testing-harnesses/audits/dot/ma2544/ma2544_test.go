package main
import(
 "encoding/json"
 "bytes"
 "os"
 "runtime"
 "testing"
 "time"
)
func TestMA2544ExistingNativeFixture(t *testing.T){
 s,e:=OpenStore(os.Getenv("MA2544_STORE"));mustOK(t,e);defer s.Close()
 rr,e:=s.reachabilityScanOpts(reachOpts{deep:true,keepManifests:true});mustOK(t,e)
 if len(rr.manifests)!=120000||!rr.ok(){t.Fatalf("unhealthy fixture, roots=%d",len(rr.manifests))}
 var reference []byte
 for rep:=range 3{
  for j:=range 3{
   arm:=(j+rep)%3
   result := VerifyResult{Deep:true,JournalOK:true}
   var a,b runtime.MemStats
   runtime.GC()
   runtime.ReadMemStats(&a);start:=time.Now()
   if arm<=1{ma2544OldWhole(s,&rr,&result)}else{s.verifyWholeObjects(&rr,&result)}
   ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
   if !result.OK(){t.Fatalf("incorrect clean proof: %+v",result)}
   body,e:=json.Marshal(result);mustOK(t,e)
   if reference==nil{reference=body}
   if !bytes.Equal(body,reference){t.Fatal("proof result changed")}
   t.Logf("MA2544 roots=%d rep=%d arm=%d ns=%d allocated=%d",len(rr.manifests),rep,arm,ns,b.TotalAlloc-a.TotalAlloc)
  }
 }
}
