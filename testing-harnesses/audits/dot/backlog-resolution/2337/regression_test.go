package main
import(
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/binary"
 "encoding/json"
 "fmt"
 "io"
 "math"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "slices"
 "sort"
 "sync/atomic"
 "testing"
 "time"
)
type vectorQuery2337 struct { Route []int; Top map[string][]int; Truth []int }
type vectorLayout2337 struct { Name,SHA string; PageSHA []string `json:"page_sha"`; Results []vectorQuery2337 }
type vectorManifest2337 struct { Page int; BaseSHA string `json:"base_sha"`; QuerySHA string `json:"query_sha"`; Queries []int; Layouts []vectorLayout2337 }
type vectorScore2337 struct { id int; score float64 }
func TestBacklogNativeVectorPages2337(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 sha:=func(b []byte)string{return fmt.Sprintf("%x",sha256.Sum256(b))}
 fdir:="/tmp/zs-resume/studies/2337/fixtures"
 read:=func(n string)[]byte{p,e:=os.ReadFile(filepath.Join(fdir,n));must(e);return p}
 mraw:=read("manifest.json");if sha(mraw)!="c6aa946ded1df6ec8cef4ff17aca55c7155ff0bd7f334508abe5d5535b9de0c7"{t.Fatal("manifest fixture identity")}
 var m vectorManifest2337;must(json.Unmarshal(mraw,&m))
 base,queries:=read("base.bin"),read("queries.bin")
 if sha(base)!=m.BaseSHA||sha(queries)!=m.QuerySHA||len(base)!=10000*512||len(queries)!=25*512||m.Page!=16384{t.Fatal("fixture identities")}
 for _,l:=range m.Layouts{
  data:=read(l.Name+".bin");if sha(data)!=l.SHA||len(data)!=len(l.PageSHA)*m.Page{t.Fatal("layout source identity")}
  seen:=make([]bool,10000)
  for j,h:=range l.PageSHA{p:=data[j*m.Page:(j+1)*m.Page];if sha(p)!=h{t.Fatal("page identity")}
   n:=int(binary.LittleEndian.Uint32(p));if n<=0||n>(len(p)-4)/516{t.Fatal("page count")}
   for k:=range n{r:=p[4+k*516:4+(k+1)*516];id:=int(binary.LittleEndian.Uint32(r));if id>=len(seen)||seen[id]||!bytes.Equal(r[4:],base[id*512:(id+1)*512]){t.Fatal("exact full original vector order")};seen[id]=true}
  }
  for _,yes:=range seen{if !yes{t.Fatal("missing row")}}
  for _,cut:=range []bool{false,true}{
   dir:=t.TempDir();s,e:=OpenStore(dir);must(e);must(s.CreateBucket("vector"))
   if !cut{_,e=s.PutObject("vector","data",data,"application/octet-stream",nil);must(e)}else{
    en,e:=s.PutObject("vector","scratch",data,"application/octet-stream",nil);must(e)
    src:=ComposeSource{Bucket:"vector",Key:"scratch",Version:en.manifestUUID,ETag:en.etag};zero:=0
    var ranges []ComposeRange
    for j:=range l.PageSHA{n:=int64(m.Page);ranges=append(ranges,ComposeRange{Source:&zero,Offset:int64(j*m.Page),Length:&n})}
    n:=int64(len(data));res,e:=s.Compose(context.Background(),ComposeRequest{Version:2,Bucket:"vector",Key:"data",Sources:[]ComposeSource{src},Ranges:ranges,CutAtRanges:true,Size:&n,SHA256:l.SHA});must(e);if res.Size!=n{t.Fatal("native compose size")};must(s.DeleteObject("vector","scratch"))
   }
   // Persist the exact source and independent route manifest as ordinary objects.
   _,e=s.PutObject("vector","source",base,"application/octet-stream",nil);must(e)
   _,e=s.PutObject("vector","route",mraw,"application/json",nil);must(e)
   s.sealSegments();must(s.Close())
   _,e=gcCollect(dir,true);must(e)
   rep,e:=repackStore(dir,repackOptions{TargetBytes:4<<20,MaxLivePercent:100,Compress:true,KeepUnchanged:false,Layout:layoutLocality});must(e);if !rep.LiveSetOK{t.Fatal(rep.Issues)}
   s,e=OpenStore(dir);must(e);v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
   var pb,ps int64;for _,p:=range s.packSnap().packs{pb+=p.size;ps+=p.stored}
   t.Logf("layout=%s cut=%v allocated=%d packs=%d pack_bytes=%d stored_payload=%d",l.Name,cut,s.allocatedBytes(),len(s.packSnap().packs),pb,ps)
   must(s.Close())
   for repeat:=0;repeat<2;repeat++{
    s,e=OpenStore(dir);must(e);release:=s.maintRun.hold()
    _,p,e:=s.GetObject("vector","route");must(e);if !bytes.Equal(p,mraw){t.Fatal("stored route identity")}
    var single atomic.Int64;var trace packTrace;trace.OnRecord=func(_ *[32]byte,_ int32,_ int64,_ uint32,_ uint32,_ byte,_,_ int64){single.Add(1)}
    s.packTrace=&trace;heat:=func()int64{var n int64;for _,p:=range s.packSnap().packs{if p.heat!=nil{n+=p.heat.Load()}};return n}
    h0:=heat();cred:=Credentials{AccessKeyID:"LOCAL2337",SecretAccessKey:"NativeVectorLocalFixture"}
    srv:=httptest.NewServer(NewServer(s,cred,"us-east-1"))
    cfg:=syncClientConfig{Endpoint:srv.URL,Creds:cred,Region:"us-east-1",HTTPClient:srv.Client(),Out:io.Discard}
    start:=time.Now();var requests,returned int;recall:=map[int]int{}
    for qi,q:=range l.Results{
     input:=queries[qi*512:(qi+1)*512];var scores []vectorScore2337
     for j,page:=range q.Route{
      off:=page*m.Page
      resp,b,e:=cfg.signAndDo(t.Context(),http.MethodGet,syncObjectPath("vector","data"),nil,map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",off,off+m.Page-1)});must(e)
      if resp.StatusCode!=206||len(b)!=m.Page||sha(b)!=l.PageSHA[page]{t.Fatal("exact signed vector page",l.Name,cut,page)}
      requests++;returned+=len(b)
      n:=int(binary.LittleEndian.Uint32(b));for k:=range n{r:=b[4+k*516:4+(k+1)*516];id:=int(binary.LittleEndian.Uint32(r));if !bytes.Equal(r[4:],base[id*512:(id+1)*512]){t.Fatal("exact source vector")}
       var dist float64;for col:=range 128{a:=float64(math.Float32frombits(binary.LittleEndian.Uint32(r[4+4*col:])));x:=float64(math.Float32frombits(binary.LittleEndian.Uint32(input[4*col:])));d:=a-x;dist+=d*d};scores=append(scores,vectorScore2337{id,dist})
      }
      k:=j+1;if k==8||k==16||k==32{
       choice:=slices.Clone(scores);sort.Slice(choice,func(a,b int)bool{if choice[a].score==choice[b].score{return choice[a].id<choice[b].id};return choice[a].score<choice[b].score})
       got:=make([]int,10);for i:=range got{got[i]=choice[i].id;if slices.Contains(q.Truth,got[i]){recall[k]++}}
       if !slices.Equal(got,q.Top[fmt.Sprint(k)]){t.Fatal("independent exact selected page score order",qi,k,got,q.Top[fmt.Sprint(k)])}
      }
     }
    }
    wall:=time.Since(start);srv.Close()
    t.Logf("layout=%s cut=%v rep=%d requests=%d returned=%d heat_delta=%d single_calls=%d run_readats=%d stored_read=%d recall_counts=%v nqueries=%d wall=%s",l.Name,cut,repeat,requests,returned,heat()-h0,single.Load(),trace.ReadAts.Load(),trace.StoredBytes.Load(),recall,len(l.Results),wall)
    _,p,e=s.GetObject("vector","data");must(e);if sha(p)!=l.SHA{t.Fatal("full exact layout")}
    _,p,e=s.GetObject("vector","source");must(e);if sha(p)!=m.BaseSHA{t.Fatal("full original source")}
    release();must(s.Close())
   }
  }
 }
}
