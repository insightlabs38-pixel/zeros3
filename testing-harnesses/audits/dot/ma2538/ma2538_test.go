package main
import(
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "net/url"
 "testing"
)
var ma2538Outcome []byte
func TestMA2538ExactDescribeForms(t *testing.T){
 p:=newDF86Peer(t,"b")
 cfg:=p.cfg()
 for _,n:=range []int{48,512}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   var rows []nativeBatchObject
   for i:=range n{
    key:=fmt.Sprintf("p%d/k%04d %%#?雪 \"quoted\"",n,i)
    _,e:=p.srv.store.PutObject("b",key,[]byte(fmt.Sprintf("body-%d",i)),"application/octet-stream",map[string]string{"x":"<&雪"});mustOK(t,e)
    rows=append(rows,nativeBatchObject{Bucket:"b",Key:key})
   }
   rows=append(rows,nativeBatchObject{Bucket:"b",Key:"missing"},nativeBatchObject{Bucket:"b",Key:""})
   req:=httptest.NewRequest(http.MethodPost,nativeBatchDescribe,nil)
   batch:=func(arm int)(int,[]byte){
    w:=httptest.NewRecorder()
    if arm<2{ma2538OldBatch(p.srv,w,req,rows)}else{p.srv.writeNativeBatchDescribe(w,req,rows)}
    return w.Code,w.Body.Bytes()
   }
   a,old:=batch(0);b,candidate:=batch(2)
   if a!=200||b!=a||!bytes.Equal(old,candidate){t.Fatal("native results differ")}
   data,e:=json.Marshal(nativeBatchEnvelope[nativeBatchObject]{Version:nativeBatchVersion,Items:rows});mustOK(t,e)
   resp,got,e:=cfg.signAndDoLimit(context.Background(),http.MethodPost,nativeBatchDescribe,data,map[string]string{"Content-Type":"application/json"},maxNativeBatchBytes)
   mustOK(t,e);if resp.StatusCode!=200||!bytes.Equal(got,old){t.Fatal("signed body differs")}
   for _,item:=range []nativeBatchObject{rows[0],rows[n],rows[n+1]}{
    q:=url.Values{"bucket":{item.Bucket},"key":{item.Key},"closure":{"1"},"closure-bases":{"1"}}
    path:=zeros3SyncObjectPath+"?"+q.Encode()
    signed,blob,e:=cfg.signAndDo(context.Background(),http.MethodGet,path,nil,nil);mustOK(t,e)
    rec:=httptest.NewRecorder()
    ma2538OldObject(p.srv,rec,httptest.NewRequest(http.MethodGet,path,nil))
    if signed.StatusCode!=rec.Code||!bytes.Equal(blob,rec.Body.Bytes()){t.Fatal("object query route differs")}
   }
   for rep:=range 3{
    for j:=range 3{
     arm:=(rep+j)%3
     v:=testing.Benchmark(func(b *testing.B){for b.Loop(){
      status,body:=batch(arm);if status!=200{b.Fatal(status)};ma2538Outcome=body
     }})
     t.Logf("MA2538 lane=%d rep=%d arm=%d ns=%d bytes=%d allocs=%d",n,rep,arm,v.NsPerOp(),v.AllocedBytesPerOp(),v.AllocsPerOp())
    }
   }
  })
 }
}
