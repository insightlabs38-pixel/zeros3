package main
import(
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "net/http/httptest"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "strings"
 "testing"
 "time"
)
func consumerIDParse2340(b []byte,arm int)(map[string]bool,[]string){
 st,e:=newConsumeState(ConsumeProgress{Shards:1,Rule:ConsumeRule{Key:"key",ID:"id"}},func(int)([]byte,[]byte,error){return nil,b,nil})
 if e!=nil{panic(e)}
 if arm==0{e=st.stockGet2340(0)}else{e=st.get(0)}
 if e!=nil{panic(e)}
 if st.added[0]!=len(st.order[0])||!st.loaded[0]{panic("actual state")}
 return st.ids[0],st.order[0]
}
func TestBacklogNativeConsumerID2340(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 root:="/tmp/zs-resume/studies/2329"
 for _,cohort:=range []string{"small","large"}{
  b,e:=os.ReadFile(filepath.Join(root,cohort+"-manifest.json"));must(e);var mf struct{IDs,Bytes int;Files map[string]string;EventsSHA256 string `json:"events_sha256"`};must(json.Unmarshal(b,&mf))
  var raw [][]byte;var count,total int
  for i:=0;i<256;i++{p,e:=os.ReadFile(filepath.Join(root,"ids-"+cohort,fmt.Sprintf("%02x.txt",i)));must(e);if fmt.Sprintf("%x",sha256.Sum256(p))!=mf.Files[fmt.Sprintf("%02x.txt",i)]{t.Fatal("actual source shard")};raw=append(raw,p);m,o:=consumerIDParse2340(p,0);count+=len(o);total+=len(p);for _,id:=range o{if !m[id]||int(sha256.Sum256([]byte(id))[0])!=i{t.Fatal("actual native shard geometry")}}}
  if count!=mf.IDs||total!=mf.Bytes{t.Fatal("actual cohort count",count,total)}
  for _,p:=range append(raw,[]byte("\n\na\na\n\nb"),[]byte("x"),[]byte{},[]byte(strings.Repeat("long-duplicate-id-0001\n",9000)),[]byte(strings.Repeat("\n",10000))){m,o:=consumerIDParse2340(p,0);for arm:=1;arm<2;arm++{n,q:=consumerIDParse2340(p,arm);if !reflect.DeepEqual(m,n)||!reflect.DeepEqual(o,q){t.Fatal("exact ID order and blank/duplicate controls")}}}
  for rep:=0;rep<3;rep++{for j:=0;j<2;j++{arm:=(rep+j)%2;runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before);start:=time.Now();var got int
   for iter:=0;iter<8;iter++{for _,b:=range raw{m,o:=consumerIDParse2340(b,arm);if len(m)!=len(o){t.Fatal("actual unique IDs")};got+=len(o);runtime.KeepAlive(m)}}
   wall:=time.Since(start);runtime.ReadMemStats(&after);if got!=8*count{t.Fatal("exact load count")};t.Logf("actual_cohort=%s IDs=%d bytes=%d arm=%d rep=%d alloc=%d wall=%s",cohort,count,total,arm,rep,after.TotalAlloc-before.TotalAlloc,wall)
  }}
  if cohort!="small"{continue}
  events,e:=os.ReadFile(filepath.Join(root,cohort+"-events.jsonl"));must(e);if fmt.Sprintf("%x",sha256.Sum256(events))!=mf.EventsSHA256{t.Fatal("exact event fixture")}
  s,e:=OpenStore(t.TempDir());must(e);defer s.Close();must(s.CreateBucket("events"));cred:=Credentials{AccessKeyID:"LOCAL2329",SecretAccessKey:"ActualDjangoHistoryIDs"};srv:=httptest.NewServer(NewServer(s,cred,"us-east-1"));defer srv.Close()
  cc:=syncClientConfig{Endpoint:srv.URL,Creds:cred,Region:"us-east-1",HTTPClient:srv.Client(),Workers:2,Out:io.Discard};uri:="s3://events/django";sc,e:=newStreamClient(cc,uri);must(e)
  _,e=sc.append(t.Context(),bytes.NewReader(events),StreamAppendConfig{Rule:streamRule{Time:"t",TimeFormat:"unix"},At:-1});must(e)
  cfg:=ConsumeConfig{Source:uri,Tree:newUUIDv7(),Rule:ConsumeRule{Key:"key",ID:"id",Time:"t",TimeFormat:"unix",Delete:"op=delete"},Shards:256}
  init,e:=Consume(t.Context(),cc,cfg);must(e);if init.Counts.Lines!=int64(count){t.Fatal("actual native initial",init.Counts)}
  // Duplicate actual events without inventing or changing operation identity.
  _,e=sc.append(t.Context(),bytes.NewReader(events),StreamAppendConfig{At:-1});must(e)
  resumed,e:=Consume(t.Context(),cc,ConsumeConfig{Tree:cfg.Tree,Source:uri});must(e);if resumed.Counts.Duplicates!=int64(count)||resumed.Counts.Keys!=init.Counts.Keys{t.Fatal("actual repeat semantics",resumed.Counts,init.Counts)}
  ck,e:=CheckConsumer(t.Context(),cc,cfg.Tree,0);must(e);if !ck.Equal{t.Fatal("native replay check",ck)}
  v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
 }
}
