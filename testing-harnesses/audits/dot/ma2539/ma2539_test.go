package main
import(
 "bytes"
 "context"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "path/filepath"
 "testing"
)
var ma2539Body []byte
func TestMA2539SingleRosterExact(t *testing.T){
 p:=newDF86Peer(t,"b")
 cfg:=p.cfg()
 root:=os.Getenv("MA2539_CORPUS")
 for _,lane:=range []struct{name,filename string;wide bool}{
  {"empty","",false},{"small","",false},
  {"curl","curl-8.24.0.tar.gz",true},{"cmake","cmake-4.3.6.tar.gz",true},
 }{
  t.Run(lane.name,func(t *testing.T){
   key:="objects/"+lane.name+" %#雪"
   var body []byte
   if lane.wide{
    v,e:=os.ReadFile(filepath.Join(root,lane.filename));mustOK(t,e);body=v
   }else if lane.name=="small"{body=[]byte("small fixture data")}
   _,e:=p.srv.store.PutObject("b",key,body,"application/octet-stream",map[string]string{"unicode":"雪<"});mustOK(t,e)
   measure:=func(arm int,closure bool)(int,[]byte){
    r:=httptest.NewRecorder()
    if arm<=1{ma2539OldDescriptor(p.srv,r,"b",key,"",closure,closure)}else{
     p.srv.writeSyncObjectDescriptor(r,"b",key,"",closure,closure)
    }
    return r.Code,r.Body.Bytes()
   }
   for _,closure:=range []bool{false,true}{
    ac,base:=measure(0,closure);bc,other:=measure(2,closure)
    if ac!=200||bc!=ac||!bytes.Equal(other,base){t.Fatal("descriptor differed",closure)}
    q:=url.Values{"bucket":{"b"},"key":{key}}
    if closure {q.Set("closure","1");q.Set("closure-bases","1")}
    r,b,e:=cfg.signAndDo(context.Background(),http.MethodGet,zeros3SyncObjectPath+"?"+q.Encode(),nil,nil);mustOK(t,e)
    if r.StatusCode!=ac||!bytes.Equal(base,b){t.Fatal("signed route differs",closure)}
   }
   for rep:=range 3{
    for j:=range 3{
     arm:=(j+rep)%3
     b:=testing.Benchmark(func(b *testing.B){
      for b.Loop(){status,body:=measure(arm,false);if status!=200{b.Fatal(status)};ma2539Body=body}
     })
     t.Logf("MA2539 lane=%s rep=%d arm=%d ns=%d bytes=%d allocs=%d",lane.name,rep,arm,b.NsPerOp(),b.AllocedBytesPerOp(),b.AllocsPerOp())
    }
   }
   _,e=p.srv.store.PutObject("b",key,[]byte("replacement"),"application/octet-stream",nil);mustOK(t,e)
   prior,_,e:=p.srv.store.ListVersions("b",key);mustOK(t,e)
   if len(prior)!=1{t.Fatal("retained control missing")}
   id:=prior[0].versionID
   old:=httptest.NewRecorder()
   ma2539OldDescriptor(p.srv,old,"b",key,id,false,false)
   path:=zeros3SyncObjectPath+"?"+(url.Values{"bucket":{"b"},"key":{key},"retained-version":{id}}).Encode()
   r,priorBody,e:=cfg.signAndDo(context.Background(),http.MethodGet,path,nil,nil);mustOK(t,e)
   if r.StatusCode!=200||old.Code!=200||!bytes.Equal(priorBody,old.Body.Bytes()){t.Fatal("signed retained descriptor differs")}
  })
 }
}
