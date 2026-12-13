package main
import(
 "bytes"
 "encoding/json"
 "fmt"
 "runtime"
 "testing"
 "time"
)
func TestMA2550WholeBlocksNative(t *testing.T){
 const count=3072
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
 mustOK(t,s.CreateBucket("b"))
 body:=genRandomBytes(80218,2*cdcMaxChunkSize+4096)
 _,e=s.PutObject("b","anchor",body,"application/octet-stream",nil);mustOK(t,e)
 for i:=range count{
  _,_,e=s.CopyObject(CopyObjectRequest{SrcBucket:"b",SrcKey:"anchor",DstBucket:"b",DstKey:fmt.Sprintf("obj%04d",i)});mustOK(t,e)
 }
 rr,e:=s.reachabilityScanOpts(reachOpts{deep:true,keepManifests:true});mustOK(t,e)
 if !rr.ok()||len(rr.manifests)!=count+1||rr.tbl.len()<2{t.Fatal("not exercising multiple real proof blocks")}
 var reference []byte
 for _,arm:=range []int{0,2,1}{
  v := VerifyResult{Deep:true,JournalOK:true}
  var a,b runtime.MemStats
  runtime.GC()
  runtime.ReadMemStats(&a);start:=time.Now()
  if arm<2{ma2550OldProof(s,&rr,&v)}else{s.verifyWholeObjects(&rr,&v)}
  ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
  if !v.OK(){t.Fatalf("invalid clean proof: %+v",v.Issues)}
  body,e:=json.Marshal(v);mustOK(t,e)
  if reference==nil{reference=body}
  if !bytes.Equal(reference,body){t.Fatal("whole report differed")}
  t.Logf("MA2550 roots=%d chunks=%d arm=%d ns=%d bytes=%d",len(rr.manifests),rr.tbl.len(),arm,ns,b.TotalAlloc-a.TotalAlloc)
 }
}
