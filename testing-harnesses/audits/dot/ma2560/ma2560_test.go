package main
import(
 "encoding/json"
 "crypto/sha256"
 "encoding/hex"
 "reflect"
 "bytes"
 "os"
 "runtime"
 "testing"
 "time"
)
func TestMA2560ExistingNativeFixture(t *testing.T){
 s,e:=OpenStore(os.Getenv("MA2560_STORE"));mustOK(t,e);defer s.Close()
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
   if arm<=1{ma2560OriginalWhole(s,&rr,&result)}else{s.verifyWholeObjects(&rr,&result)}
   ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
   if !result.OK(){t.Fatalf("incorrect clean proof: %+v",result)}
   body,e:=json.Marshal(result);mustOK(t,e)
   if reference==nil{reference=body}
   if !bytes.Equal(body,reference){t.Fatal("proof result changed")}
   t.Logf("MA2560 roots=%d rep=%d arm=%d ns=%d allocated=%d",len(rr.manifests),rep,arm,ns,b.TotalAlloc-a.TotalAlloc)
  }
 }
}

func TestMA2560LiteralMembershipControls(t *testing.T) {
 a,b:=sha256.Sum256([]byte("a")),sha256.Sum256([]byte("b"))
 empty:=sha256.Sum256(nil)
 valid:=newDigestTable(2);valid.put(a,1);valid.put(b,1)
 missing:=newDigestTable(1);missing.put(b,1)
 enc:=func(v [32]byte)string{return hex.EncodeToString(v[:])}
 cases:=[]struct{name string; m *reachManifest;tbl *digestTable;invalid []uint32;members,issues int}{
  {"equal",&reachManifest{total:1,objSHA:enc(a),sums:a[:],ends:[]int64{1}},valid,nil,0,0},
  {"equal-missing",&reachManifest{total:1,objSHA:enc(a),sums:a[:],ends:[]int64{1}},missing,nil,0,0},
  {"equal-invalid",&reachManifest{total:1,objSHA:enc(a),sums:a[:],ends:[]int64{1}},valid,[]uint32{0},0,0},
  {"different",&reachManifest{total:1,objSHA:enc(b),sums:a[:],ends:[]int64{1}},valid,nil,1,0},
  {"different-missing",&reachManifest{total:1,objSHA:enc(b),sums:a[:],ends:[]int64{1}},missing,nil,0,0},
  {"different-invalid",&reachManifest{total:1,objSHA:enc(b),sums:a[:],ends:[]int64{1}},valid,[]uint32{0},0,0},
  {"malformed",&reachManifest{total:1,objSHA:"wrong",sums:a[:],ends:[]int64{1}},valid,nil,0,1},
  {"empty",&reachManifest{objSHA:enc(empty)},valid,nil,0,0},
  {"empty-wrong-total",&reachManifest{total:1,objSHA:enc(empty)},valid,nil,0,1},
  {"empty-other-digest",&reachManifest{objSHA:enc(a)},valid,nil,0,1},
  {"multiple",&reachManifest{total:2,objSHA:enc(a),sums:append(append([]byte{},a[:]...),b[:]...),ends:[]int64{1,2}},valid,nil,1,0},
 }
 var s Store
 for _,c:=range cases{
  t.Run(c.name,func(t *testing.T){
   rr:=reachabilityResult{manifests:map[string]*reachManifest{"fixture":c.m},tbl:c.tbl}
   mask:=makeWholeProofInvalid(c.tbl.len(),c.invalid)
   var olds,news []uint32
   var oldi,newi []VerifyIssue
   before:=s.ma2560OriginalCollect(&rr,mask,"fixture",4,&olds,&oldi,nil)
   after:=s.wholeCollect(&rr,mask,"fixture",4,&news,&newi,nil)
   if !reflect.DeepEqual(before,after)||!reflect.DeepEqual(oldi,newi)||len(after)!=c.members||len(newi)!=c.issues{
    t.Fatalf("whole-proof behavior changed: members %+v / %+v, issues %+v / %+v",before,after,oldi,newi)
   }
   if c.name=="equal"&&(len(olds)==0||len(news)!=0){t.Fatal("expected no reference scratch on the fast branch")}
  })
 }
}
