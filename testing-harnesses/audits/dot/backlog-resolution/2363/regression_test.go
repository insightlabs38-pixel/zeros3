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
 "reflect"
 "runtime"
 "testing"
 "time"
)
func TestBacklogNativeConsumerFragments2363(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e)
 if fmt.Sprintf("%x",sha256.Sum256(raw))!="83eb56a44ba0ebf9c3165ef94bf6343ba788b9ed236b9f558603864714831a2d"{t.Fatal("source fixture")}
 line:=func(n int,key string)[]byte{p,e:=json.Marshal(map[string]any{"key":key,"id":key,"value":string(raw[:n]),"t":1760000000});must(e);return append(p,'\n')}
 type event struct{Off int64;SHA [32]byte;N int}
 // Exact state, including partial take and callback failure (uses owned fixture only).
 failure:=errors.New("test callback failure")
 write:=func(w *consumeLines,arm int,p []byte)(int,error){if arm==0{return w.stockWrite2363(p)};return w.Write(p)}
 eq:=func(a,b *consumeLines){t.Helper();if a.at!=b.at||a.stop!=b.stop||a.stopped!=b.stopped||!bytes.Equal(a.pend,b.pend)||!bytes.Equal(a.carry,b.carry)||(a.pend==nil)!=(b.pend==nil)||(a.carry==nil)!=(b.carry==nil){t.Fatal("state diverged")}}
 for _,n:=range []int{16,8192,32768}{
  p:=append(line(n,"source"),line(89,"second")...);p=append(p,[]byte("unfinished")...)
  for _,frag:=range []int{1,31,4096,65536}{
   if frag==1&&n>8192{continue}
   for _,stop:=range []int64{0,1,int64(len(line(n,"source")))}{
    var got [2][]event;mk:=func(arm int)*consumeLines{return &consumeLines{stop:stop,fn:func(off int64,b []byte)error{got[arm]=append(got[arm],event{off,sha256.Sum256(b),len(b)});return nil}}}
    a,b:=mk(0),mk(1)
    for i:=0;i<len(p);i+=frag{x:=p[i:min(len(p),i+frag)];an,ae:=write(a,0,x);bn,be:=write(b,1,x);if an!=bn||!errors.Is(ae,be)||!errors.Is(be,ae){t.Fatal("write outcome",ae,be)};eq(a,b)
     // Empty writes with a carry must preserve exact logical state.
     _,ae=write(a,0,nil);_,be=write(b,1,nil);if !errors.Is(ae,be)||!errors.Is(be,ae){t.Fatal("empty write")};eq(a,b)
     if ae!=nil||a.stopped{break}
    }
    ae,be:=a.all(),b.all();if fmt.Sprint(ae)!=fmt.Sprint(be)||!reflect.DeepEqual(got[0],got[1]){t.Fatal("exact callbacks",ae,be)};eq(a,b)
   }
  }
 }
 for _,arm:=range []int{0,1}{w:=&consumeLines{fn:func(int64,[]byte)error{return failure}};_,e=write(w,arm,[]byte("a"));must(e);_,e=write(w,arm,[]byte("\nb\n"));must(e);if e=w.take(2);!errors.Is(e,failure)||w.at!=0||!bytes.Equal(w.pend,[]byte("a\nb\n")){t.Fatal("callback error unchanged")}}
 var actual []byte
 for _,n:=range []int{4096,256<<10}{p:=line(n,"whole");if n==256<<10{actual=p}
  for _,frag:=range []int{31,4096,65536}{if n>4096&&frag==31{continue}
   for rep:=0;rep<3;rep++{for j:=0;j<2;j++{arm:=(rep+j)%2;runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now()
    for range 8{var got int;w:=&consumeLines{fn:func(_ int64,x []byte)error{if sha256.Sum256(x)!=sha256.Sum256(p[:len(p)-1]){t.Fatal("exact line bytes")};got++;return nil}}
     for i:=0;i<len(p);i+=frag{_,e=write(w,arm,p[i:min(len(p),i+frag)]);must(e)};must(w.all());if got!=1||len(w.carry)!=0||len(w.pend)!=0{t.Fatal("complete line")}}
    wall:=time.Since(start);runtime.ReadMemStats(&b);t.Logf("record=%d frag=%d arm=%d rep=%d alloc=%d wall=%s",len(p),frag,arm,rep,b.TotalAlloc-a.TotalAlloc,wall)
   }}
  }
 }
 d:="/tmp/zs-resume/studies/2329";p,e:=os.ReadFile(filepath.Join(d,"small-manifest.json"));must(e);var mf struct{EventsSHA256 string `json:"events_sha256"`};must(json.Unmarshal(p,&mf));events,e:=os.ReadFile(filepath.Join(d,"small-events.jsonl"));must(e);if fmt.Sprintf("%x",sha256.Sum256(events))!=mf.EventsSHA256{t.Fatal("actual native source")}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();must(s.CreateBucket("events"));cred:=Credentials{AccessKeyID:"LOCAL2363",SecretAccessKey:"NativeFragmentedConsumer"};srv:=httptest.NewServer(NewServer(s,cred,"us-east-1"));defer srv.Close()
 cfg:=syncClientConfig{Endpoint:srv.URL,Creds:cred,Region:"us-east-1",HTTPClient:srv.Client(),Out:io.Discard};uri:="s3://events/source";sc,e:=newStreamClient(cfg,uri);must(e)
 events=append(events,actual...);_,e=sc.append(t.Context(),bytes.NewReader(events),StreamAppendConfig{Rule:streamRule{Time:"t",TimeFormat:"unix"},At:-1});must(e)
 tr:=newUUIDv7();r,e:=Consume(t.Context(),cfg,ConsumeConfig{Source:uri,Tree:tr,Shards:16,Rule:ConsumeRule{Key:"key",ID:"id"}});must(e);if r.Offset!=int64(len(events)){t.Fatal("complete native consumption")}
 ck,e:=CheckConsumer(t.Context(),cfg,tr,r.Generation);must(e);if !ck.Equal{t.Fatal("native exact replay")}
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
