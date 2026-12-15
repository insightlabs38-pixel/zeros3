package main
import(
 "fmt"
 "os"
 "reflect"
 "runtime"
 "testing"
 "time"
)
func TestMA3374AgeDensity(t *testing.T){
 defer ma3372Selective.Store(false)
 defer ma3374Density.Store(false)
 const width=8
 keys:=make([]string,192)
 for i:=range keys{keys[i]=fmt.Sprintf("density/%04d",i)}
 cutoff:=time.Date(2026,10,17,0,0,0,0,time.UTC)
 legacy:=time.FixedZone("old",-6*3600)
 rounds:=4
 if os.Getenv("MA3374_RACE")=="1"{rounds=1}
 for _,s:=range []struct{tag string;old int;tail bool}{
    {"none",0,false},{"one-head",1,false},{"six-tail",6,true},{"all",8,false},{"clustered-dense",8,false},{"interleaved-dense",8,false},
 }{
   t.Run(s.tag,func(t *testing.T){
    p,st:=pruneFixture(t,keys,width)
    for num,key:=range keys{
     st.mu.Lock()
     rows,e:=st.histFind("b",key)
     if e!=nil||len(rows)!=width{st.mu.Unlock();t.Fatal("history fixture",len(rows),e)}
     clone:=make([]*historyVersionEntry,len(rows))
     for i,r:=range rows{
      v:=*r
      v.archivedAt=cutoff.Add(time.Duration((i+5)%width)*time.Minute)
      isOld:=i<s.old
      if s.tag=="clustered-dense"{isOld=num<144}
      if s.tag=="interleaved-dense"{isOld=num%4!=3}
      if s.tail{isOld=i>=width-s.old}
      if isOld{v.archivedAt=cutoff.Add(-time.Duration(i+1)*time.Nanosecond)}
      if i%2!=0{v.archivedAt=v.archivedAt.In(legacy)}
      clone[i]=&v
     }
     st.histSet("b",key,clone)
     st.mu.Unlock()
    }
    mustOK(t,st.nsConsolidate(true));mustOK(t,st.Close())
    st,e:=OpenStore(p);mustOK(t,e);defer st.Close()
    if st.ns.gen==nil||!st.ns.gen.meta.Published{t.Fatal("missing published namespace")}
    for _,keep:=range []int{0,2}{
     opt:=historyPruneOptions{Bucket:"b",Prefix:"density/",KeepLast:new(keep),OlderThan:time.Hour,Now:cutoff.Add(time.Hour)}
     ma3372Selective.Store(false)
     want:=mustPrunePlan(t,st,opt)
     perKey:=min(s.old,width-keep)
     if s.tail{perKey=max(0,s.old-keep)}
     keyCount:=len(keys)
     if s.tag=="clustered-dense"||s.tag=="interleaved-dense"{keyCount=144}
     if want.HistoricalSelected!=keyCount*perKey{t.Fatal("fixture expiration mismatch",s.tag,keep,want.HistoricalSelected)}
     for round:=range rounds{
      for slot,mode:=range []int{0,1,2,2,1,0}{
       ma3372Selective.Store(mode!=0);ma3374Density.Store(mode==2)
       ma3374Probed.Store(0);ma3374Paused.Store(0)
       runtime.GC()
       var a,b runtime.MemStats;runtime.ReadMemStats(&a)
       now:=time.Now()
       got:=mustPrunePlan(t,st,opt)
       ns:=time.Since(now).Nanoseconds()
       runtime.ReadMemStats(&b)
       if !reflect.DeepEqual(got,want){t.Fatal("dense expiration plan changed",s.tag,keep,round,mode)}
       probed,paused:=ma3374Probed.Load(),ma3374Paused.Load()
       if mode==2&&keep==0&&s.tag=="all"&&paused==0{t.Fatal("dense guard not exercised")}
       if mode==2&&(s.tag=="none"||keep!=0)&&paused!=0{t.Fatal("paused non-dense work",s.tag,keep)}
       t.Logf("MA3374 sample density=%s keep=%d round=%d arm=%d mode=%d selected=%d ns=%d allocated=%d probes=%d paused=%d",s.tag,keep,round,slot,mode,got.HistoricalSelected,ns,b.TotalAlloc-a.TotalAlloc,probed,paused)
      }
     }
    }
   })
 }
 t.Log("MA3374 exact zero-to-dense published selection and keep-last clipping")
}
