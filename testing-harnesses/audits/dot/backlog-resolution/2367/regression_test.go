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
 "testing"
 "time"
)
func TestBacklogNativeConsumerFiles2367(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 pick:=func(st *consumeState,arm int,every bool)(map[string][]byte,map[string][]byte,error){if arm==0{return st.stockFiles2367(every)};return st.files(every)}
 rule:=ConsumeRule{Key:"key",ID:"id",Time:"t",TimeFormat:"unix",Delete:"op=delete"}
 dir:="/tmp/zs-resume/studies/2329"
 for _,cohort:=range []string{"small","large"}{
  b,e:=os.ReadFile(filepath.Join(dir,cohort+"-manifest.json"));must(e);var mf struct{IDs,Bytes int;EventsSHA256 string `json:"events_sha256"`};must(json.Unmarshal(b,&mf))
  events,e:=os.ReadFile(filepath.Join(dir,cohort+"-events.jsonl"));must(e);if fmt.Sprintf("%x",sha256.Sum256(events))!=mf.EventsSHA256{t.Fatal("actual fixture")}
  for _,shards:=range []int{16,256}{
   st,e:=newConsumeState(ConsumeProgress{Shards:shards,Rule:rule},nil);must(e)
   var off int64
   for line:=range bytes.SplitSeq(events,[]byte{'\n'}){if len(line)==0{continue};must(st.apply(off,line));off+=int64(len(line)+1)}
   if st.p.Counts.Lines!=int64(mf.IDs){t.Fatal("actual source count")}
   for _,every:=range []bool{true,false}{
    a,b,e:=pick(st,0,every);must(e);c,d,e:=pick(st,1,every);must(e)
    if !reflect.DeepEqual(a,c)||!reflect.DeepEqual(b,d){t.Fatal("exact native file output",cohort,shards,every)}
   }
   var nbytes int;var entries int
   for i,m:=range st.shards{entries+=len(m);_ = i}
   a,_,e:=pick(st,0,true);must(e);for _,p:=range a{nbytes+=len(p)}
   for rep:=0;rep<3;rep++{for j:=0;j<2;j++{arm:=(rep+j)%2;runtime.GC();var b,a runtime.MemStats;runtime.ReadMemStats(&b);start:=time.Now();var total int
    for range 5{p,q,e:=pick(st,arm,true);must(e);if len(q)!=0{t.Fatal("full adds")};for _,x:=range p{total+=len(x)};runtime.KeepAlive(p)}
    wall:=time.Since(start);runtime.ReadMemStats(&a);if total!=5*nbytes{t.Fatal("actual output bytes")}
    t.Logf("cohort=%s shards=%d entries=%d bytes=%d arm=%d rep=%d alloc=%d wall=%s",cohort,shards,entries,nbytes,arm,rep,a.TotalAlloc-b.TotalAlloc,wall)
   }}
   // Exact dirty-only subset and clean state after publication.
   st.published();st.dirty[0]=true;st.newIDs[0]=true
   a,b,e:=pick(st,0,false);must(e);c,d,e:=pick(st,1,false);must(e);if !reflect.DeepEqual(a,c)||!reflect.DeepEqual(b,d){t.Fatal("dirty subset")}
  }
  if cohort!="small"{continue}
  s,e:=OpenStore(t.TempDir());must(e);defer s.Close();must(s.CreateBucket("events"));cred:=Credentials{AccessKeyID:"LOCAL2367",SecretAccessKey:"ActualDjangoConsumerFiles"};srv:=httptest.NewServer(NewServer(s,cred,"us-east-1"));defer srv.Close()
  cc:=syncClientConfig{Endpoint:srv.URL,Creds:cred,Region:"us-east-1",HTTPClient:srv.Client(),Workers:2,Out:io.Discard};uri:="s3://events/django";sc,e:=newStreamClient(cc,uri);must(e)
  // Published native generations and exact consumer replay, not only private buffers.
  _,e=sc.append(t.Context(),bytes.NewReader(events),StreamAppendConfig{Rule:streamRule{Time:"t",TimeFormat:"unix"},At:-1});must(e)
  tree:=newUUIDv7();r,e:=Consume(t.Context(),cc,ConsumeConfig{Source:uri,Tree:tree,Rule:rule,Shards:16});must(e)
  ck,e:=CheckConsumer(t.Context(),cc,tree,r.Generation);must(e);if !ck.Equal{t.Fatal("native exact consumer")}
  v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
 }
 st,e:=newConsumeState(ConsumeProgress{Shards:1,Rule:rule},nil);must(e);must(st.get(0))
 a,b,e:=pick(st,0,true);must(e);c,d,e:=pick(st,1,true);must(e);if !reflect.DeepEqual(a,c)||!reflect.DeepEqual(b,d){t.Fatal("nil empty outputs")}
 must(st.apply(1,[]byte(`{"key":"<漢字>&","id":"\"escaped\"","t":1,"op":"put","v":"\u2028<"}`)))
 a,b,e=pick(st,0,true);must(e);c,d,e=pick(st,1,true);must(e);if !reflect.DeepEqual(a,c)||!reflect.DeepEqual(b,d){t.Fatal("escaped unicode row")}
 st.shards[0]["invalid"]=&consumeEntry{K:"invalid",V:json.RawMessage("{")}
 a,b,e=pick(st,0,true);c,d,f:=pick(st,1,true)
 if e==nil||f==nil||e.Error()!=f.Error()||a!=nil||b!=nil||c!=nil||d!=nil{t.Fatal("exact invalid row errors",e,f)}
}
