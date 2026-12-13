package main
import(
 "bytes"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)
func TestMA2628IndependentAuthorityOverlap(t *testing.T){
 src,cur,newDest:=df88AuthNamespace(t,3)
 mustOK(t,src.s.DeleteObject("b","cur/c00same"));delete(cur,"cur/c00same")
 old:=authReplLookahead;authReplLookahead=4
 t.Cleanup(func(){authReplLookahead=old;ma2628OpportunismEnabled=true})
 creds:=Credentials{AccessKeyID:defaultAccessKeyID,SecretAccessKey:defaultSecretAccessKey}
 var expected syncStats
 for rep:=range 4{for j:=range 3{
  arm:=(rep+j)%3
  t.Run(fmt.Sprintf("%d-%d",rep,arm),func(t *testing.T){
   ma2628OpportunismEnabled=arm==2
   dst:=newDest(true)
   var began,finished sync.Once
   blocked:=make(chan struct{})
   released:=make(chan struct{})
   var early atomic.Bool
   var exports atomic.Int64
   inner:=NewServer(src.s,creds,defaultRegion)
   source:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    if r.URL.Path==zeros3SyncObjectPath&&r.URL.Query().Get("key")=="cur/c00"{
     began.Do(func(){close(blocked);time.Sleep(55*time.Millisecond);finished.Do(func(){close(released)})})
    }
    if r.URL.Path==zeros3AuthExportPath{
     exports.Add(1)
     body,e:=io.ReadAll(r.Body)
     var req authExportRequest
     if e!=nil||json.Unmarshal(body,&req)!=nil{t.Error("could not inspect exact signed fixture");return}
     r.Body=io.NopCloser(bytes.NewReader(body))
     if req.Key=="cur/c01"{
      <-blocked
      select{case <-released:default:early.Store(true)}
      time.Sleep(110*time.Millisecond)
     }
    }
    inner.ServeHTTP(w,r)
   }));defer source.Close()
   dest:=httptest.NewServer(NewServer(dst.s,creds,defaultRegion));defer dest.Close()
   start:=time.Now()
   res,e:=replicateNamespace(namespaceReplicateConfig{
    Source:syncClientConfig{Endpoint:source.URL,HTTPClient:source.Client(),Bucket:"b",Creds:creds,Region:defaultRegion},
    Dest:syncClientConfig{Endpoint:dest.URL,HTTPClient:dest.Client(),Bucket:"b",Creds:creds,Region:defaultRegion},
    SourcePrefix:"cur",DestPrefix:"cur",PreferAuthority:true,NativeBatch:true,
   })
   elapsed:=time.Since(start);mustOK(t,e)
   if !res.OK()||res.Replicated!=3||res.Stats.AuthorityBytes==0||exports.Load()!=3{t.Fatal("independent authority fixture not reached",res)}
   for k,want:=range cur{_,got,e:=dst.s.GetObject("b",k);mustOK(t,e);if !bytes.Equal(got,want)||df88Versions(dst.s,k)!=2{t.Fatal("publication differs",k)}}
   if expected.LogicalBytes==0{expected=res.Stats}else if res.Stats!=expected{t.Fatal("reported stats changed",res.Stats)}
   t.Logf("MA2628 rep=%d arm=%d early_unrelated=%t source_exports=%d ns=%d",rep,arm,early.Load(),exports.Load(),elapsed.Nanoseconds())
  })
 }}
}
