package main
import(
 "bytes"
 "fmt"
 "os"
 "reflect"
 "runtime"
 "strings"
 "sync/atomic"
 "testing"
 "time"
)
func TestBacklogNativeScopedMetadata2323(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base227/zeros3.go");must(e)
 for _,outside:=range []int{128,1024}{
  s,e:=OpenStore(t.TempDir());must(e);must(s.CreateBucket("focus"));must(s.CreateBucket("others"));must(s.KeepVersions("focus"))
  var ms []manifestV1;var data [][]byte
  put:=func(bucket,key string,p []byte,meta map[string]string)manifestV1{en,e:=s.PutObject(bucket,key,p,"application/octet-stream",meta);must(e);m,e:=s.readVerifiedManifest(en.manifestUUID,en.manifestSHA256);must(e);ms=append(ms,m);data=append(data,p);return m}
  for i:=0;i<4;i++{at:=i*97313; p:=bytes.Clone(raw[at:at+(64<<10)])
   for j:=0;j<3;j++{p=bytes.Clone(p);for a:=j*91;a<len(p);a+=4096{p[a]^=byte(j+1)};put("focus",fmt.Sprintf("history/%d",i),p,nil)}
  }
  for i:=0;i<outside;i++{
   at:=i*12011%(len(raw)-(16<<10));p:=bytes.Clone(raw[at:at+(16<<10)])
   if i%3==0{p=data[0]}else if i%3==1{p=raw[:16<<10]}
   m:=put("others",fmt.Sprintf("alias/%04d",i),p,map[string]string{"note":strings.Repeat("native-owned-metadata-",40)+fmt.Sprint(i)})
   if i%64==3{sha,e:=decodeHexSHA256(m.ObjectSHA256);must(e);must(s.authEnsurePin(&authObj{sha:sha,man:m}))}
  }
  for _,explicit:=range []bool{false,true}{
   if explicit&&outside>128{continue}
   pol:=OptimizePolicy{AuthPolicy:AuthPolicy{Apply:false,AllowDelta:true,Candidates:4,MinObject:4096,MaxDepth:2,MaxBases:1,Workers:2,Order:"newest",Bucket:"focus",Prefix:"history/"},Profile:"mixed",Algorithm:"local",Discovery:"region",MaxEvals:3000,lean:true,noPlanCache:true}
   if explicit{pol.scopes=[]optScope{{"focus","history/"}}}
   var stock *OptimizeReport
   for rep:=0;rep<2;rep++{for j:=0;j<2;j++{
    arm:=(rep+j)%2;runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before)
    var peak atomic.Uint64;peak.Store(before.HeapAlloc);stop:=make(chan struct{});done:=make(chan struct{})
    go func(){defer close(done);tick:=time.NewTicker(5*time.Millisecond);defer tick.Stop();for{select{case<-stop:return;case<-tick.C:var m runtime.MemStats;runtime.ReadMemStats(&m);for old:=peak.Load();m.HeapAlloc>old&&!peak.CompareAndSwap(old,m.HeapAlloc);old=peak.Load(){}}}}()
    start:=time.Now();var r OptimizeReport
    if arm==0{r,e=s.stockAuthorityOptimize2323(t.Context(),pol)}else{r,e=s.AuthorityOptimize(t.Context(),pol)}
    wall:=time.Since(start);close(stop);<-done;must(e);runtime.ReadMemStats(&after)
    // Compare full deterministic cost/state and selected operation identities,
    // not runtime counters, clocks, cache warmth, or sampled heap.
    if stock==nil{stock=&r}else if stock.CDCOnly!=r.CDCOnly||stock.Current!=r.Current||stock.Local!=r.Local||stock.Planned!=r.Planned||stock.Nodes!=r.Nodes||stock.Live!=r.Live||stock.Options!=r.Options||stock.Components!=r.Components||stock.Evals!=r.Evals||!reflect.DeepEqual(stock.Changes,r.Changes){t.Fatal("exact scoped plan differs",stock.Planned,r.Planned)}
    t.Logf("actual_outside=%d explicit_scope=%t arm=%d rep=%d nodes=%d options=%d components=%d alloc=%d sampled_peak_delta=%d wall=%s",outside,explicit,arm,rep,r.Nodes,r.Options,r.Components,after.TotalAlloc-before.TotalAlloc,peak.Load()-before.HeapAlloc,wall)
   }}
  }
  for i,m:=range ms{p,e:=s.manifestBytes(m);must(e);if !bytes.Equal(p,data[i]){t.Fatal("exact real current/retained data")}}
  v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)};must(s.Close())
 }
}
