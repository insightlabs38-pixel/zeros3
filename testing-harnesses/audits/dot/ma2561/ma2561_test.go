package main
import(
 "bytes"
 "encoding/json"
 "fmt"
 "maps"
 "os"
 "runtime"
 "testing"
 "time"
)
func TestMA2561ExistingNativeFixture(t *testing.T){
 s,e:=OpenStore(os.Getenv("MA2561_STORE"));mustOK(t,e);defer s.Close()
 for _, deep:=range []bool{false,true}{
  var reference []byte
  for rep:=range 3{
   for j:=range 3{
    arm:=(j+rep)%3
    var src VerifyResult
    var a,b runtime.MemStats
    runtime.GC(); runtime.ReadMemStats(&a); start:=time.Now()
    if arm<2 {src,e=s.ma2561OriginalVerify(deep)}else{src,e=s.Verify(deep)}
    elapsed:=time.Since(start);runtime.ReadMemStats(&b)
    mustOK(t,e)
    if !src.OK()||src.CurrentRootCount!=120000||src.Deep!=deep{t.Fatalf("invalid fixture or Verify result: roots=%d ok=%v",src.CurrentRootCount,src.OK())}
    raw,e:=json.Marshal(src);mustOK(t,e)
    if reference==nil{reference=raw}else if !bytes.Equal(raw,reference){t.Fatal("full report changed")}
    t.Logf("MA2561 deep=%v roots=%d rep=%d arm=%d ns=%d bytes=%d allocs=%d",deep,src.CurrentRootCount,rep,arm,elapsed.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
   }
  }
 }
}
func TestMA2561IndexesStayAvailable(t *testing.T){
 for _,layout:=range []string{"loose","inline"}{
  t.Run(layout,func(t *testing.T){
   if layout=="inline"{useProductionLayout(t)}else{old:=smallObjectSegments;smallObjectSegments=false;t.Cleanup(func(){smallObjectSegments=old})}
   s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
   mustOK(t,s.CreateBucket("b"))
   for j:=range 34 {
    data:=[]byte(fmt.Sprintf("obj-%03d",j))
    if j%11==0{data=b4Body(2561+j,384<<10)}
    _,e=s.PutObject("b",fmt.Sprintf("obj-%03d",j),data,"",nil);mustOK(t,e)
   }
   if layout=="inline"{s.sealSegments()}
   normal,e:=s.reachabilityScanOpts(reachOpts{deep:true,keepManifests:true,keepWholeOnly:true});mustOK(t,e)
   lean,e:=s.reachabilityScanOpts(reachOpts{deep:true,keepManifests:true,keepWholeOnly:true,omitManifestLiveDigests:true});mustOK(t,e)
   if normal.manTbl==nil||normal.manTbl.len()!=34||len(normal.ManifestSHA)!=34||lean.manTbl!=nil||lean.ManifestSHA!=nil{
    t.Fatalf("manifest indexes: stock table=%v hashes=%d; lean table-nil=%v hashes-nil=%v",normal.manTbl!=nil,len(normal.ManifestSHA),lean.manTbl==nil,lean.ManifestSHA==nil)
   }
   if !maps.Equal(normal.ReferencedManifests,lean.ReferencedManifests)||normal.ChunksChecked!=lean.ChunksChecked||normal.ManifestsChecked!=lean.ManifestsChecked||len(normal.manifests)!=len(lean.manifests)||!normal.ok()||!lean.ok(){
    t.Fatal("root or chunk evidence changed")
   }
   actualInline:=false
   for _,sum:=range normal.ManifestSHA{
    if !normal.manTbl.has(sum){t.Fatal("normal digest table lost rooted manifest")}
    if _,ok:=s.packSnap().lookup(sum);ok{actualInline=true}
   }
   if actualInline!=(layout=="inline"){t.Fatalf("wrong actual fixture layout, inline=%v",actualInline)}
   for _,deep:=range []bool{false,true}{
    a,e:=s.ma2561OriginalVerify(deep);mustOK(t,e)
    b,e:=s.Verify(deep);mustOK(t,e)
    aj,e:=json.Marshal(a);mustOK(t,e);bj,e:=json.Marshal(b);mustOK(t,e)
    if !a.OK()||!b.OK()||!bytes.Equal(aj,bj){t.Fatal("mismatched native Verify results")}
   }
  })
 }
}
