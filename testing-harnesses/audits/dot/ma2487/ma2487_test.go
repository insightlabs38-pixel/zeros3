package main
import("bytes";"compress/gzip";"encoding/json";"fmt";"io";"os";"path/filepath";"runtime";"testing";"time")
func TestMA2487FullVerifyIdenticalProofShares(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_MAINT_WORKERS","2")
 stockBudget:=verifyWholeReuseBudget
 defer func(){verifyWholeReuseBudget=stockBudget;ma2487Share=false}()
 const size=1<<20
 file,e:=os.Open(filepath.Join(os.Getenv("LR631_CORPUS"),"nginx-1.28.3.tar.gz"));mustOK(t,e)
 gz,e:=gzip.NewReader(file);mustOK(t,e)
 seed:=make([]byte,size);_,e=io.ReadFull(gz,seed);mustOK(t,e);mustOK(t,gz.Close());mustOK(t,file.Close())
 for _,lane:=range []string{"identical","near","distinct"} {t.Run(lane,func(t *testing.T){
  s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close();mustOK(t,s.CreateBucket("b"))
  const keys=64
  for i:=range keys{
   var d []byte
   switch lane{case "identical":d=seed
    case "near":d=bytes.Clone(seed);copy(d[(i%8)*(size/8)+4096:],b4Body(248700+i,100))
    default:d=b4Body(248700+i,size)
   }
   _,e=s.PutObject("b",fmt.Sprintf("k-%03d",i),d,"application/octet-stream",nil);mustOK(t,e)
  }
  s.sealSegments()
  var reference []byte
  for _,budget:=range []int64{0,64<<20}{
   verifyWholeReuseBudget=budget
   for rep:=range 3{for j:=range 3{
    mode:=(rep+j)%3;ma2487Share=mode==2
    runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    aliased,fresh:=ma2487Aliased.Load(),ma2487Fresh.Load();start:=time.Now()
    got,e:=s.Verify(true);ns:=time.Since(start).Nanoseconds();mustOK(t,e);runtime.ReadMemStats(&b)
    if !got.OK()||got.CurrentRootCount!=keys{t.Fatalf("invalid proof: %+v",got)}
    out,e:=json.Marshal(got);mustOK(t,e)
    if reference==nil{reference=out}else if !bytes.Equal(reference,out){t.Fatal("changed report")}
    skipped:=ma2487Aliased.Load()-aliased
    if mode==2&&lane=="identical"&&budget>0 {if skipped!=keys-1{t.Fatalf("not all expected aliases: %d",skipped)}} else if skipped!=0{t.Fatal("unexpected alias")}
    t.Logf("MA2487 row shape=%s budget=%d rep=%d mode=%d aliased=%d fresh=%d ns=%d bytes=%d",lane,budget,rep,mode,skipped,ma2487Fresh.Load()-fresh,ns,b.TotalAlloc-a.TotalAlloc)
   }}
  }
 })}
}
func TestMA2487NegativeReportControl(t *testing.T){
 ma2487Share=true
 defer func(){ma2487Share=false}()
 t.Run("logical",TestDF87WholeLogicalDamageEqualsIncumbent)
 t.Run("reread",TestDF87WholeDamageAfterScanEqualsIncumbent)
}
