package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "slices"
 "strings"
 "sync"
 "testing"
 "time"
)
func TestMA2612RealSpoolCaps(t *testing.T){
 src:=newAuthLab(t)
 bases:=map[string][]byte{}
 want:=map[string][]byte{}
 for i:=range 3 {
  key:=fmt.Sprintf("cur/%d",i)
  base:=genRandomBytes(int64(261201+i),12<<20)
  edit:=genRandomBytes(int64(261211+i),3<<20)
  out:=bytes.Clone(base)
  for j,h:=0,0;j<len(out)&&h<len(edit);j,h=j+(256<<10),h+(64<<10){
   copy(out[j:j+(64<<10)],edit[h:h+(64<<10)])
  }
  src.put(fmt.Sprintf("hist/%d",i),base);src.put(key,out)
  bases[key],want[key]=base,out
 }
 src.migrate(AuthPolicy{MinSaving:.05,AllowDelta:true,MaxDepth:2})
 old:=authLookaheadSpoolCap;t.Cleanup(func(){authLookaheadSpoolCap=old})
 var got [2]nsReplicateResult
 for i,cap:=range []int64{16<<20,1<<20}{
  t.Run(fmt.Sprintf("cap%d",cap),func(t *testing.T){
   authLookaheadSpoolCap=cap
   dst:=newAuthLab(t)
   for key,base:=range bases{
    digest:=sha256.Sum256(base)
    rec:=mustLoad(t,src.s,sha256.Sum256(want[key]))
    if len(rec.Bases)==0||rec.Bases[0].SHA!=digest{t.Fatalf("%s did not choose a real delta against expected base",key)}
    var frame bytes.Buffer
    mustOK(t,src.s.ExportAuthorityClosure(digest,&frame));mustOK(t,dst.s.ImportAuthorityClosure(&frame))
    dst.put(key,base)
   }
   td:=t.TempDir();t.Setenv("TMPDIR",td)
   var mu sync.Mutex
   var n,staged,head,peakFiles int
   var peakBytes,largest int64
   ma2612Prepared=func(cap int64,f *os.File){
    mu.Lock();defer mu.Unlock()
    n++;if cap>0{staged++}else{head++}
    x,e:=f.Stat();if e!=nil{t.Error(e);return}
    largest=max(largest,x.Size())
    if cap>0&&x.Size()>cap{t.Errorf("speculative file %d over cap %d",x.Size(),cap)}
    lst,e:=os.ReadDir(td);if e!=nil{t.Error(e);return}
    var bytes int64;files:=0
    for _,ent:=range lst {
     if !strings.HasPrefix(ent.Name(),"zeros3-replicate-authority-"){continue}
     if info,e:=ent.Info();e==nil{bytes+=info.Size();files++}
    }
    peakFiles=max(peakFiles,files);peakBytes=max(peakBytes,bytes)
   }
   defer func(){ma2612Prepared=nil}()
   start:=time.Now()
   res,imports:=df88ReplicateCur(t,src,dst,4,nil)
   elapsed:=time.Since(start)
   if !res.OK()||res.Replicated!=3||len(imports)!=3||!slices.IsSorted(imports)||n!=3||largest<=1<<20{t.Fatalf("missing real spool/import cap %d: %+v imports=%v n=%d largest=%d",cap,res,imports,n,largest)}
   if i==0&&staged!=3||i==1&&(head!=3||staged!=0||peakFiles!=1){t.Fatalf("unexpected real admission cap=%d staged=%d head=%d peak=%d",cap,staged,head,peakFiles)}
   for k,b:=range want{_,out,e:=dst.s.GetObject("b",k);mustOK(t,e);if !bytes.Equal(out,b){t.Fatal("body not exact",k)}}
   remaining,e:=os.ReadDir(td);mustOK(t,e)
   for _,x:=range remaining{if strings.HasPrefix(x.Name(),"zeros3-replicate-authority-"){t.Fatal("spool still present",x.Name())}}
   got[i]=res
   t.Logf("MA2612 cap=%d imports=%d wire=%d staged=%d head=%d observed_peak_files=%d observed_peak_bytes=%d largest_file=%d elapsed_ns=%d",cap,len(imports),res.Stats.AuthorityBytes,staged,head,peakFiles,peakBytes,largest,elapsed.Nanoseconds())
  })
 }
 if got[0].Stats!=got[1].Stats{t.Fatalf("caps changed actual destination statistics: %+v",got)}
}
