package main
import(
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "net/http/httptest"
 "os"
 "runtime"
 "sync"
 "testing"
 "time"
)
func TestBacklogActualDecisionMarshal2334(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e)
 for _,membersN:=range []int{3,5}{
  var members []DecisionMember;var stores []*Store;var servers []*httptest.Server
  cred:=Credentials{AccessKeyID:"LOCAL2334",SecretAccessKey:"NativeRegisterEncoding"}
  for i:=0;i<membersN;i++{s,e:=OpenStore(t.TempDir());must(e);stores=append(stores,s);srv:=httptest.NewServer(NewServer(s,cred,"us-east-1"));servers=append(servers,srv);members=append(members,DecisionMember{Name:fmt.Sprintf("member-%d",i),Endpoint:srv.URL,StoreID:s.formatSnapshot().StoreID})}
  cfg:=DecisionConfig{Format:decisionFormat,Name:"marshal-study",Members:members};cfg.Group=decisionGroup(cfg.Name,members)
  c,e:=NewDecisionClient(cfg,syncClientConfig{Creds:cred,Region:"us-east-1",Out:io.Discard},nil);must(e)
  var captureMu sync.Mutex;var captures []DecisionRequest
  original:=c.ask
  c.ask=func(ctx context.Context,i int,req DecisionRequest)(DecisionReply,error){
   if req.Op=="accept"{copyReq:=req;copyReq.Value=bytes.Clone(req.Value);captureMu.Lock();captures=append(captures,copyReq);captureMu.Unlock()}
   return original(ctx,i,req)
  }
  _,e=c.Init(t.Context());must(e)
  for _,n:=range []int{128,4096,128<<10,512<<10}{
   source:=raw[12345:12345+n];payload,e:=json.Marshal(string(source));must(e)
   id:=fmt.Sprintf("body-%d",n)
   next,e:=c.Change(t.Context(),id,func(cur *Decision)(*Decision,error){v:=*cur;v.Body=bytes.Clone(payload);return &v,nil});must(e)
   if !bytes.Equal(next.Body,payload){t.Fatal("actual register body")}
   repeat,e:=c.Change(t.Context(),id,func(*Decision)(*Decision,error){t.Fatal("duplicate change callback");return nil,nil});must(e);if repeat.Version!=next.Version{t.Fatal("same version")}
   read,e:=c.Read(t.Context());must(e);if read.Version!=next.Version||!bytes.Equal(read.Body,payload){t.Fatal("actual signed read")}
   var req DecisionRequest
   captureMu.Lock()
   for _,r:=range captures{var v Decision;if json.Unmarshal(r.Value,&v)==nil&&v.Version==next.Version&&bytes.Equal(v.Body,payload){req=r;break}}
   captureMu.Unlock()
   if len(req.Value)==0{t.Fatal("actual canonical accepted request missing")}
   canonical,e:=json.Marshal(req);must(e);digest:=sha256.Sum256(canonical)
   for rep:=0;rep<3;rep++{for j:=0;j<2;j++{arm:=(rep+j)%2;runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before);start:=time.Now();var jobs int
    for k:=0;k<64;k++{
     var shared []byte
     if arm==1{shared,e=json.Marshal(req);must(e)}
     for peer:=0;peer<membersN;peer++{
      var b []byte
      if arm==0{b,e=json.Marshal(req);must(e)}else{b=shared}
      if sha256.Sum256(b)!=digest||!bytes.Equal(b,canonical){t.Fatal("exact request bytes")};jobs++
     }
    }
    wall:=time.Since(start);runtime.ReadMemStats(&after);t.Logf("members=%d actual_source=%d request_wire=%d arm=%d rep=%d peer_encodings=%d alloc=%d wall=%s",membersN,n,len(canonical),arm,rep,jobs,after.TotalAlloc-before.TotalAlloc,wall)
   }}
  }
  for i,s:=range stores{v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)};servers[i].Close();must(s.Close())}
 }
}
