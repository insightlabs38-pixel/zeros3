package main
import(
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "testing"
)

var ma2521Out []byte
func TestMA2521TypedDescribeExact(t *testing.T) {
 p:=newDF86Peer(t,"b")
 root:=os.Getenv("MA2521_CORPUS")
 for _,lane:=range []struct{name,fixture string;n int}{
  {"small","",128},{"curl","curl-8.24.0.tar.gz",4},{"cmake","cmake-4.3.6.tar.gz",4},
 }{
  t.Run(lane.name,func(t *testing.T){
   var body []byte
   if lane.fixture!=""{var e error;body,e=os.ReadFile(filepath.Join(root,lane.fixture));mustOK(t,e)}else{body=[]byte("tiny typed response test")}
   var items []nativeBatchObject
   for i:=range lane.n{
    key:=fmt.Sprintf("%s/%03d <&%% 雪",lane.name,i)
    _,e:=p.srv.store.PutObject("b",key,body,"application/octet-stream",map[string]string{"esc":"<\u2028\\>"});mustOK(t,e)
    items=append(items,nativeBatchObject{Bucket:"b",Key:key})
   }
   items=append(items,nativeBatchObject{Bucket:"b",Key:"absent"},nativeBatchObject{Bucket:"b",Key:""})
   req:=httptest.NewRequest(http.MethodPost,nativeBatchDescribe,nil)
   measure:=func(typed bool) (int,[]byte){
    w:=httptest.NewRecorder()
    p.srv.writeNativeBatchDescribe(w,req,items,typed)
    return w.Code,w.Body.Bytes()
   }
   a,legacy:=measure(false); b,typed:=measure(true)
   if a!=http.StatusOK||b!=a||!bytes.Equal(typed,legacy){t.Fatalf("body differs %d %d",a,b)}
   cfg:=p.cfg()
   data,e:=json.Marshal(nativeBatchEnvelope[nativeBatchObject]{Version:nativeBatchVersion,Items:items});mustOK(t,e)
   res,received,e:=cfg.signAndDoLimit(context.Background(),http.MethodPost,nativeBatchDescribe,data,map[string]string{"Content-Type":"application/json"},maxNativeBatchBytes)
   mustOK(t,e)
   if res.StatusCode!=http.StatusOK||!bytes.Equal(legacy,received){t.Fatal("signed typed wire differs")}
   var reply nativeBatchEnvelope[nativeBatchItem]
   mustOK(t,json.Unmarshal(received,&reply))
   if len(reply.Items)!=len(items)||reply.Items[lane.n].Status!=404||reply.Items[lane.n+1].Status!=400{t.Fatal("status changed")}
   for i,it:=range reply.Items[:lane.n]{
    d,e:=nativeObjectDescription(it,items[i]);mustOK(t,e)
    if d.Size!=int64(len(body))||len(d.Chunks)==0{t.Fatal("source descriptor lost references")}
   }
   for rep:=range 3{
    for j:=range 3{
     arm:=(rep+j)%3
     run:=testing.Benchmark(func(b *testing.B){for b.Loop(){code,out:=measure(arm==2);if code!=200{b.Fatal(code)};ma2521Out=out}})
     t.Logf("MA2521 lane=%s rep=%d arm=%d wire=%d ns=%d bytes=%d allocs=%d",lane.name,rep,arm,len(typed),run.NsPerOp(),run.AllocedBytesPerOp(),run.AllocsPerOp())
    }
   }
  })
 }
}

func TestMA2521BudgetBeforeOutput(t *testing.T){
 p:=newDF86Peer(t,"b")
 body,e:=os.ReadFile(filepath.Join(os.Getenv("MA2521_CORPUS"),"cmake-4.3.6.tar.gz"));mustOK(t,e)
 name:="release"
 _,e=p.srv.store.PutObject("b",name,body,"application/octet-stream",nil);mustOK(t,e)
 request:=nativeBatchObject{Bucket:"b",Key:name}
 r:=httptest.NewRequest(http.MethodPost,nativeBatchDescribe,nil)
 measure:=func(items []nativeBatchObject,typed bool)*httptest.ResponseRecorder{
  w:=httptest.NewRecorder();p.srv.writeNativeBatchDescribe(w,r,items,typed);return w
 }
 single:=measure([]nativeBatchObject{request},false)
 var env nativeBatchEnvelope[nativeBatchItem]
 mustOK(t,json.Unmarshal(single.Body.Bytes(),&env))
 if len(env.Items)!=1||env.Items[0].Status!=200{t.Fatal("incorrect budget fixture")}
 n:=1+(maxNativeBatchBytes-1024)/(len(env.Items[0].Body)+64)
 if n>maxNativeBatchObjects{t.Fatalf("budget fixture too small: %d items",n)}
 items:=make([]nativeBatchObject,n);for i:=range items{items[i]=request}
 old,fast:=measure(items,false),measure(items,true)
 if old.Code!=http.StatusRequestEntityTooLarge||fast.Code!=old.Code||!bytes.Equal(old.Body.Bytes(),fast.Body.Bytes())||
  bytes.Contains(fast.Body.Bytes(),[]byte(`"items"`)){
   t.Fatalf("budget/spooled reply differs: stock %d typed %d",old.Code,fast.Code)
 }
 t.Logf("MA2521 capped-response items=%d body=%d status=%d",n,fast.Body.Len(),fast.Code)
}
