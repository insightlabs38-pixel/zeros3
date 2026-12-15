package main
import(
 "bytes"
 "fmt"
 "reflect"
 "runtime"
 "sync"
 "testing"
 "time"
)
func TestMA3354CheckpointPrice(t *testing.T){
 keys:=make([]string,1024)
 for i:=range keys{keys[i]=fmt.Sprintf("zone/%02d/prefix/artifact-%05d",i%29,i)}
 dir,s:=pruneFixture(t,keys,5)
 mustOK(t,s.nsConsolidate(true))
 mustOK(t,s.Close())
 s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
 if s.ns.gen==nil||!s.ns.gen.meta.Published{t.Fatal("not reading a published namespace generation")}
 for _,c:=range []struct{tag string; keep int}{{"fully-protected",9},{"two-per-key",3},{"dense",0}}{
  opt:=historyPruneOptions{Bucket:"b",KeepLast:pruneKeep(c.keep)}
  want:=mustPrunePlan(t,s,opt)
  for round:=range 4{
   for slot,m:=range []int{0,1,2,3,1,2,3,0}{
    runtime.GC()
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a)
    var actual HistoryPruneResult
    var err error
    launch:=time.Now()
    switch m{case 1:actual,err=s.ma3354GuardOnly(opt);case 2:actual,err=s.ma3347PlanHistoryPrune(opt);case 3:actual,err=s.ma3355CountOnlyPlan(opt);default:actual,err=s.PlanHistoryPrune(opt)}
    ns:=time.Since(launch).Nanoseconds()
    runtime.ReadMemStats(&b)
    mustOK(t,err)
    if !reflect.DeepEqual(want,actual){t.Fatal("checkpoint plan changed",c.tag,round,slot)}
    t.Logf("MA3354 sample shape=%s mode=%d slot=%d round=%d selected=%d ns=%d allocated=%d",c.tag,m,slot,round,actual.HistoricalSelected,ns,b.TotalAlloc-a.TotalAlloc)
   }
  }
 }
 t.Log("MA3354 exact reopened durable-table plans across four modes")
}
func TestMA3354ConcurrentGeneration(t *testing.T){
 keys:=make([]string,256)
 for i:=range keys{keys[i]=fmt.Sprintf("zone/%06d",i)}
 _,s:=pruneFixture(t,keys,5)
 defer s.Close()
 mustOK(t,s.nsConsolidate(true))
 old,e:=s.historyRows("b","zone/","");mustOK(t,e)
 s.mu.Lock()
 view,release,e:=s.nsHistoryView(nsKey("b","zone/"))
 s.mu.Unlock()
 mustOK(t,e)
 if !view.next()||view.from>=0{release();t.Fatal("expected a real table payload")}
 payload:=bytes.Clone(view.payload)
 held:=view.base.t.g
 cases:=[][]byte{payload}
 for i:=range payload{
  cases=append(cases,payload[:i])
  for _,mask:=range []byte{1,128,255}{
   p:=bytes.Clone(payload);p[i]^=mask
   cases=append(cases,p)
  }
 }
 good:=0
 for _,p:=range cases{
   count,_,ok:=ma3355Protected(p,held.strs,64,nil)
   want,err:=held.decodeHistory(p)
   if ok{
    good++
    if err!=nil||count!=len(want){release();t.Fatal("validated count path disagreed")}
   } else if err==nil&&len(want)<=64{release();t.Fatal("unexpected legacy parity gap")}
 }
 release()
 if good==0{t.Fatal("no protected table row")}
 const canonical="12345678-1234-4123-8123-123456789abc"
 const version="ff345678-1234-4123-8123-123456789abc"
 const hexETag="0123456789abcdef0123456789abcdef"
 legacy:=time.Date(1902,4,4,1,2,3,456,time.FixedZone("old",-5*3600))
 entries:=[]*historyVersionEntry{
   {manifestUUID:canonical,versionID:canonical,etag:hexETag,archivedAt:time.Unix(-1060,4).UTC(),seq:1,reason:"overwrite",contentType:"text/plain"},
   {manifestUUID:canonical,versionID:version,etag:"legacy",archivedAt:legacy,seq:2,size:3,reason:"delete",contentType:"text/plain"},
   {manifestUUID:"legacy UUID that remains valid inline",versionID:"old document revision",etag:hexETag,archivedAt:legacy,seq:17,size:4,reason:"old",contentType:"legacy MIME"},
 }
 for _,dict:=range []*nsDict{newNSDict(nil),{strs:make([]string,nsDictMax),idx:map[string]uint64{}}}{
   row,e:=dict.appendHistory(nil,entries);mustOK(t,e)
   g:=&nsGen{strs:dict.strs}
   expected,e:=g.decodeHistory(row);mustOK(t,e)
   n,_,ok:=ma3355Protected(row,dict.strs,len(expected),nil)
   if !ok||n!=len(expected){t.Fatal("legacy or inline protected count differs",n,len(expected))}
   if _,_,ok=ma3355Protected(row,dict.strs,len(expected)-1,nil);ok{t.Fatal("count path cannot protect an eligible row")}
 }
 t.Logf("MA3355 checked %d on-disk row mutations/truncations, %d valid",len(cases),good)
 started,signal:=make(chan struct{}),make(chan struct{})
  var once sync.Once
 got:=make(map[string][]*historyVersionEntry)
 done:=make(chan error,1)
 defer func(){
  select{case <-signal:default:close(signal)}
  select{case <-done:case <-time.After(10*time.Second):}
 }()
 go func(){
  defer close(done)
  done<-s.ma3347HistoryRows("b","zone/","",func(k []byte,r []*historyVersionEntry){
    once.Do(func(){close(started);<-signal})
    got[string(k)]=r
  })
 }()
 select{case <-started:case <-time.After(10*time.Second):t.Fatal("did not capture pinned view")}
 mustPutObject(t,s,"b",keys[92],[]byte("new generation while prior scan is held"),"text/plain",nil)
 mustOK(t,s.nsConsolidate(true))
 close(signal)
 select{case e:=<-done:mustOK(t,e);case <-time.After(10*time.Second):t.Fatal("old generation scan did not finish")}
 if !reflect.DeepEqual(old,got){t.Fatal("older generation changed during a concurrent swap")}
 live,e:=s.historyRows("b","zone/","");mustOK(t,e)
 if len(live[keys[92]])!=len(old[keys[92]])+1{t.Fatal("mutating control did not add history")}
 t.Log("MA3354 exact pinned history survived write and published generation swap")
}
