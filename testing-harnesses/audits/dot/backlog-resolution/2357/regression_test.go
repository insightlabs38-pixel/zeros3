package main
import(
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http/httptest"
 "os"
 "path/filepath"
 "testing"
)
func TestBacklogNativeConsumerReceipt2357(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 dir:="/tmp/zs-resume/studies/2329"
 b,e:=os.ReadFile(filepath.Join(dir,"small-manifest.json"));must(e);var m struct{EventsSHA256 string `json:"events_sha256"`};must(json.Unmarshal(b,&m))
 events,e:=os.ReadFile(filepath.Join(dir,"small-events.jsonl"));must(e);if fmt.Sprintf("%x",sha256.Sum256(events))!=m.EventsSHA256{t.Fatal("actual source")}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();must(s.CreateBucket("events"))
 cred:=Credentials{AccessKeyID:"LOCAL2357",SecretAccessKey:"NativeConsumerReceiptFixture"};srv:=httptest.NewServer(NewServer(s,cred,"us-east-1"));defer srv.Close()
 cfg:=syncClientConfig{Endpoint:srv.URL,Creds:cred,Region:"us-east-1",HTTPClient:srv.Client(),Out:io.Discard}
 uri:="s3://events/source";sc,e:=newStreamClient(cfg,uri);must(e)
 rule:=ConsumeRule{Key:"key",ID:"id",Time:"t",TimeFormat:"unix",Delete:"op=delete"}
 // Two actual batches, ordinary generation progress and explicit old-root replay.
 cut:=bytes.IndexByte(events[len(events)/2:],'\n')+len(events)/2+1
 _,e=sc.append(t.Context(),bytes.NewReader(events[:cut]),StreamAppendConfig{Rule:streamRule{Time:"t",TimeFormat:"unix"},At:-1});must(e)
 tree:=newUUIDv7();initial,e:=Consume(t.Context(),cfg,ConsumeConfig{Source:uri,Tree:tree,Rule:rule,Shards:16});must(e)
 _,e=sc.append(t.Context(),bytes.NewReader(events[cut:]),StreamAppendConfig{At:-1});must(e)
 final,e:=Consume(t.Context(),cfg,ConsumeConfig{Source:uri,Tree:tree});must(e);if final.Generation<=initial.Generation||final.Offset!=int64(len(events)){t.Fatal("actual progress")}
 for _,gen:=range []uint64{initial.Generation,final.Generation,0}{h,e:=openConsumer(cfg,tree,gen);must(e);if h.p.Offset!=h.p.Receipt.Offset{t.Fatal("native valid prefix")};ck,e:=CheckConsumer(t.Context(),cfg,tree,gen);must(e);if !ck.Equal{t.Fatal("native valid replay")}}
 fork,e:=s.FileTreeFork(tree,final.Generation);must(e);h,e:=openConsumer(cfg,fork.Tree,0);must(e)
 if h.gen!=fork.Gen||h.p.Generation!=final.Generation||h.p.Offset!=final.Offset{t.Fatal("same receipt across fork numbering")}
 ck,e:=CheckConsumer(t.Context(),cfg,fork.Tree,0);must(e);if !ck.Equal{t.Fatal("valid fork replay")}
 // Private shape controls on disposable native forks; no modification of original tree.
 for _,edit:=range []func(*ConsumeProgress){
  func(p *ConsumeProgress){p.Receipt=nil},
  func(p *ConsumeProgress){p.Receipt.Offset++},
  func(p *ConsumeProgress){p.Receipt.Version++},
  func(p *ConsumeProgress){p.Receipt.Stream="different"},
  func(p *ConsumeProgress){p.Origin=p.Offset+1},
 }{
  fork,e:=s.FileTreeFork(tree,final.Generation);must(e)
  h,e:=openConsumer(cfg,fork.Tree,0);must(e);p:=h.p;edit(&p)
  pj,e:=json.MarshalIndent(p,""," ");must(e)
  w,e:=s.FileTreeOpen(fork.Tree,fork.Gen);must(e);f,e:=w.OpenFile("/"+consumeProgress,os.O_WRONLY|os.O_TRUNC,0644);must(e)
  n,e:=f.WriteAt(append(pj,'\n'),0);must(e);if n!=len(pj)+1{t.Fatal("private fixture write")};must(f.Close())
  bad,e:=w.Commit();must(e);must(w.Close())
  if _,e=openConsumer(cfg,fork.Tree,0);!errors.Is(e,errConsumeSource){t.Fatal("coherence refusal",e)}
  if _,e=CheckConsumer(t.Context(),cfg,fork.Tree,bad.Gen);!errors.Is(e,errConsumeSource){t.Fatal("check refusal",e)}
  if _,e=Consume(t.Context(),cfg,ConsumeConfig{Source:uri,Tree:fork.Tree});!errors.Is(e,errConsumeSource){t.Fatal("resume refusal",e)}
  still,e:=s.FileTreeRootAt(fork.Tree,0);must(e);if still.Gen!=bad.Gen||still.commit!=bad.commit{t.Fatal("refusal published state")}
 }
 // The distinct change-feed representation has no ordinary stream receipt.
 must(s.CreateBucket("feed"));_,e=s.PutObject("feed","actual",events[:cut],"application/octet-stream",nil);must(e)
 ft:=newUUIDv7();fr,e:=Consume(t.Context(),cfg,ConsumeConfig{Source:"changes:s3://feed/",Tree:ft,Shards:16});must(e)
 fh,e:=openConsumer(cfg,ft,fr.Generation);must(e);if fh.p.Receipt!=nil{t.Fatal("change-feed form changed")}
 fc,e:=CheckConsumer(t.Context(),cfg,ft,fr.Generation);must(e);if !fc.Equal{t.Fatal("native feed replay")}
 // The original valid consumer remains unchanged.
 ck,e=CheckConsumer(t.Context(),cfg,tree,0);must(e);if !ck.Equal{t.Fatal("original native proof")}
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
