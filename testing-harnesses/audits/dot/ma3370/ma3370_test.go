package main
import(
 "fmt"
 "os"
 "reflect"
 "runtime"
 "testing"
 "time"
)
func TestMA3370AgeProofHoldout(t *testing.T){
 defer ma3367Age.Store(false)
 defer ma3370Policy.Store(0)
 keys:=make([]string,192)
 for i:=range keys{keys[i]=fmt.Sprintf("life/%03d",i)}
 cutoff:=time.Date(2026,10,15,0,0,0,0,time.UTC)
 legacy:=time.FixedZone("old", -6*3600)
 rounds:=4
 if os.Getenv("MA3370_RACE")=="1"{rounds=1}
 opt:=historyPruneOptions{Bucket:"b",Prefix:"life/",OlderThan:time.Hour,Now:cutoff.Add(time.Hour)}
 for _,x:=range []struct{tag string;oldGroups int;where int;expected int}{
  {"young-or-tie",0,0,0},{"first-old",192,0,192},{"last-old",192,4,192},{"mixed-last-old",48,4,48},{"interleaved-last-old",48,4,48},{"mostly-last-old",144,4,144},{"mostly-first-old",144,0,144},{"alternating-late",96,4,96},{"alternating-early",96,0,96},{"scattered-75%-late",144,4,144},
 }{
  t.Run(x.tag,func(t *testing.T){
   dir,s:=pruneFixture(t,keys,5)
   // Deterministic lifecycle fixture; these rows are changed only
   // in the temp store before publishing its native checkpoint.
   for i,k:=range keys{
    s.mu.Lock()
    orig,e:=s.histFind("b",k)
    if e!=nil||len(orig)!=5{s.mu.Unlock();t.Fatal("native fixture",k,len(orig),e)}
    staged:=make([]*historyVersionEntry,len(orig))
    for j,e:=range orig{
     v:=*e
     v.archivedAt=cutoff.Add(time.Duration((j+3)%5)*time.Minute)
     if j%2==0{v.archivedAt=v.archivedAt.In(legacy)}
     old:=i<x.oldGroups
     switch x.tag{
     case "interleaved-last-old":old=i%4==0
     case "alternating-late","alternating-early":old=i%2==0
     case "scattered-75%-late":old=i%4!=3
     }
     if old&&j==x.where{v.archivedAt=cutoff.Add(-time.Nanosecond).In(legacy)}
     staged[j]=&v
    }
    s.histSet("b",k,staged)
    s.mu.Unlock()
   }
   ma3367Age.Store(false)
   ordinary:=mustPrunePlan(t,s,opt)
   if ordinary.HistoricalSelected!=x.expected||ordinary.HistoricalExamined!=960{t.Fatal("fixture density differs",ordinary.HistoricalSelected,ordinary.HistoricalExamined)}
   mustOK(t,s.nsConsolidate(true));mustOK(t,s.Close())
   s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   if s.ns.gen==nil||!s.ns.gen.meta.Published{t.Fatal("no published archive table")}
   for round:=range rounds{
    for arm,mode:=range []int{0,2,3,3,2,0}{
     ma3367Age.Store(mode!=0)
     ma3370Policy.Store(int32(mode))
     ma3369Probed.Store(0)
     ma3369Skipped.Store(0)
     runtime.GC()
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     now:=time.Now()
     got:=mustPrunePlan(t,s,opt)
     ns:=time.Since(now).Nanoseconds()
     runtime.ReadMemStats(&b)
     if !reflect.DeepEqual(got,ordinary){t.Fatal("age planning changed",x.tag,arm,round)}
     p,skip:=ma3369Probed.Load(),ma3369Skipped.Load()
     if ((mode==2||mode==3)&&(x.tag=="last-old"&&(skip==0||p>=192)||x.tag=="young-or-tie"&&skip!=0))||(mode==3&&x.tag=="first-old"&&skip==0){t.Fatal("adaptation did not exercise its guard",x.tag,p,skip)}
     t.Logf("MA3370 sample age=%s round=%d arm=%d mode=%d selected=%d ns=%d allocated=%d probes=%d skipped=%d",x.tag,round,arm,mode,got.HistoricalSelected,ns,b.TotalAlloc-a.TotalAlloc,p,skip)
    }
   }
  })
 }
 t.Log("MA3370 exact published age plans with ties, clock disorder, early and late expirations")
}
