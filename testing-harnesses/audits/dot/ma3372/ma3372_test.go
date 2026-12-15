package main
import(
 "fmt"
 "os"
 "reflect"
 "runtime"
 "testing"
 "time"
)
func TestMA3372AgeProofHoldout(t *testing.T){
 ma3372CheckFallback(t)
 defer ma3372Selective.Store(false)
 keys:=make([]string,192)
 for i:=range keys{keys[i]=fmt.Sprintf("life/%03d",i)}
 cutoff:=time.Date(2026,10,15,0,0,0,0,time.UTC)
 legacy:=time.FixedZone("old", -6*3600)
 rounds:=4
 if os.Getenv("MA3372_RACE")=="1"{rounds=1}
 opt:=historyPruneOptions{Bucket:"b",Prefix:"life/",OlderThan:time.Hour,Now:cutoff.Add(time.Hour)}
 for _,x:=range []struct{tag string;oldGroups int;where int;expected int}{
  {"young-or-tie",0,0,0},{"first-old",192,0,192},{"last-old",192,4,192},{"mixed-last-old",48,4,48},
 }{
  t.Run(x.tag,func(t *testing.T){
   opt.KeepLast=nil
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
     if i<x.oldGroups&&j==x.where{v.archivedAt=cutoff.Add(-time.Nanosecond).In(legacy)}
     staged[j]=&v
    }
    s.histSet("b",k,staged)
    s.mu.Unlock()
   }
   ma3372Selective.Store(false)
   ordinary:=mustPrunePlan(t,s,opt)
   if ordinary.HistoricalSelected!=x.expected||ordinary.HistoricalExamined!=960{t.Fatal("fixture density differs",ordinary.HistoricalSelected,ordinary.HistoricalExamined)}
   mustOK(t,s.nsConsolidate(true));mustOK(t,s.Close())
   s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   if s.ns.gen==nil||!s.ns.gen.meta.Published{t.Fatal("no published archive table")}
   for _,keep:=range []*int{nil,pruneKeep(2)}{
   opt.KeepLast=keep
   ma3372Selective.Store(false);ordinary=mustPrunePlan(t,s,opt)
   for round:=range rounds{
    for arm:=range 4{
     ma3372Selective.Store(arm==1||arm==2)
     runtime.GC()
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     now:=time.Now()
     got:=mustPrunePlan(t,s,opt)
     ns:=time.Since(now).Nanoseconds()
     runtime.ReadMemStats(&b)
     if !reflect.DeepEqual(got,ordinary){t.Fatal("age planning changed",x.tag,arm,round)}
     t.Logf("MA3372 sample age=%s keep=%v round=%d arm=%d selected=%d ns=%d allocated=%d",x.tag,keep!=nil,round,arm,got.HistoricalSelected,ns,b.TotalAlloc-a.TotalAlloc)
    }
   }
   }
  })
 }
 t.Log("MA3372 exact published age plans with keep, ties, clock disorder, early and late expirations")
}

func ma3372CheckFallback(t *testing.T){
 old:=time.Date(2026,1,1,0,0,0,0,time.UTC)
 g:=&nsGen{}
 for _,seqs:=range [][2]uint64{{1,1},{^uint64(0)-2,2},{1,2}}{
   rows:=[]*historyVersionEntry{
      {seq:seqs[0],archivedAt:old,manifestUUID:"legacy id",versionID:"legacy id",reason:"old",size:20},
      {seq:seqs[1],archivedAt:old.Add(time.Minute),manifestUUID:"second id",versionID:"another revision",reason:"keep",size:25},
   }
   d:=newNSDict(nil)
   data,e:=d.appendHistory(nil,rows);mustOK(t,e)
   g.strs=d.strs
   actual,e:=g.decodeHistory(data);mustOK(t,e)
   got,n,ok:=ma3372SelectStoredHistory(data,g.strs,nil,old.Add(time.Minute))
   if seqs[1]<=seqs[0]{
      if ok{t.Fatal("unordered/duplicate sequence did not fall back",seqs)}
      continue
   }
   if !ok||n!=2||!reflect.DeepEqual(got,selectPruneVersions(actual,nil,new(old.Add(time.Minute)))){
      t.Fatal("direct typed age selection changed",n,ok)
   }
   for _,short:=range [][]byte{data[:len(data)-1],append(append([]byte(nil),data...),0)}{
      if _,_,ok:=ma3372SelectStoredHistory(short,g.strs,nil,old.Add(time.Minute));ok{t.Fatal("malformed row did not use fallback")}
      if _,err:=g.decodeHistory(short);err==nil{t.Fatal("bad malformed test control")}
   }
 }
}
