package main
import(
 "bytes";"crypto/sha256";"encoding/json";"fmt";"io";"net/http/httptest";"os";"path/filepath";"reflect";"runtime";"slices";"testing";"time"
)
func TestBacklogStateQueryKeys2376(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 dir:="/tmp/zs-resume/studies/2329"
 b,e:=os.ReadFile(filepath.Join(dir,"large-manifest.json"));must(e);var m struct{EventsSHA256 string `json:"events_sha256"`};must(json.Unmarshal(b,&m))
 events,e:=os.ReadFile(filepath.Join(dir,"large-events.jsonl"));must(e);if fmt.Sprintf("%x",sha256.Sum256(events))!=m.EventsSHA256{t.Fatal("fixture")}
 // Use exact source record identities, path keys and timestamps, not invented rows.
 var keyset=map[string]bool{};var low,high int64
 for _,p:=range bytes.Split(bytes.TrimSuffix(events,[]byte{'\n'}),[]byte{'\n'}){var row struct{Key string `json:"key"`;T int64 `json:"t"`};must(json.Unmarshal(p,&row));keyset[row.Key]=true;if low==0||row.T<low{low=row.T};if row.T>high{high=row.T}}
 keys:=make([]string,0,len(keyset));for k:=range keyset{keys=append(keys,k)};slices.Sort(keys);if len(keys)<2048{t.Fatal("fixture too small",len(keys))}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();must(s.CreateBucket("events"));hold:=s.maintRun.hold();defer hold()
 cred:=Credentials{AccessKeyID:"LOCAL2376",SecretAccessKey:"StateSelectionFixture"};srv:=httptest.NewServer(NewServer(s,cred,"us-east-1"));defer srv.Close()
 cfg:=syncClientConfig{Endpoint:srv.URL,Creds:cred,Region:"us-east-1",HTTPClient:srv.Client(),Out:io.Discard}
 client:=func(kind string)*streamStateClient{sc,e:=newStreamClient(cfg,"s3://events/actual");must(e);c,e:=newStreamStateClient(sc,kind);must(e);return c}
 sc,e:=newStreamClient(cfg,"s3://events/actual");must(e);cut:=len(events)/2+bytes.IndexByte(events[len(events)/2:],'\n')+1
 _,e=sc.append(t.Context(),bytes.NewReader(events[:cut]),StreamAppendConfig{Rule:streamRule{Time:"t",TimeFormat:"unix"},At:-1});must(e)
 specs:=[]StreamStateSpec{{Kind:"latest",Key:"key",ID:"id",Op:"op",Order:"time"},{Kind:"window",Key:"key",ID:"id",Value:"t",Width:604800*1000000}}
 for i:=range specs{sp:=&specs[i];_,e=client(sp.Kind).build(t.Context(),StreamStateBuild{Spec:sp});must(e)}
 _,e=sc.append(t.Context(),bytes.NewReader(events[cut:]),StreamAppendConfig{At:-1});must(e)
 for i:=range specs{sp:=&specs[i];_,e=client(sp.Kind).build(t.Context(),StreamStateBuild{});must(e)}
 for _,sp:=range specs{
  var queries []StateQuery
  for _,n:=range []int{0,1,16,31,32,128,1024,2048}{q:=StateQuery{Deleted:true};for j:=range n{q.Keys=append(q.Keys,keys[(j*7919)%len(keys)])};if n>0{q.Keys=append(q.Keys,q.Keys[0],"not-a-real-path")};queries=append(queries,q)}
  lo,hi:=(low+(high-low)/3)*1000000,(low+2*(high-low)/3)*1000000
  queries=append(queries,StateQuery{Keys:keys[:1024],From:&lo,To:&hi},StateQuery{Keys:keys[:128],From:&hi,To:&lo},StateQuery{Keys:keys[:128],Generation:1},StateQuery{Keys:keys[:128],Deleted:false})
  for i,q:=range queries{
   a:=client(sp.Kind);want,g,ss,e:=a.stockQuery2376(t.Context(),q);must(e)
   b:=client(sp.Kind);got,gg,sss,e:=b.query(t.Context(),q);must(e)
   if !reflect.DeepEqual(want,got)||!reflect.DeepEqual(g,gg)||!reflect.DeepEqual(ss,sss)||a.stats!=b.stats{t.Fatal("exact query differs",sp.Kind,i,a.stats,b.stats)}
   if i==0||i==3||i==5||i==7||i==8{for rep:=0;rep<2;rep++{for k:=0;k<2;k++{arm:=(rep+k)%2;c:=client(sp.Kind);runtime.GC();var x,y runtime.MemStats;runtime.ReadMemStats(&x);start:=time.Now();var rows []StateEntry;if arm==0{rows,_,_,e=c.stockQuery2376(t.Context(),q)}else{rows,_,_,e=c.query(t.Context(),q)};must(e);elapsed:=time.Since(start);runtime.ReadMemStats(&y);if !reflect.DeepEqual(want,rows){t.Fatal("panel output")};t.Logf("kind=%s keys=%d arm=%d rep=%d rows=%d requests=%d statebytes=%d alloc=%d wall=%s",sp.Kind,len(q.Keys),arm,rep,len(rows),c.stats.Requests,c.stats.StateBytes,y.TotalAlloc-x.TotalAlloc,elapsed)}}}
  }
 }
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
