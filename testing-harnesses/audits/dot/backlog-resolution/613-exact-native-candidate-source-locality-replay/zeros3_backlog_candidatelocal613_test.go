package main
import("archive/tar";"bytes";"compress/gzip";"encoding/hex";"encoding/json";"crypto/sha256";"io";"math";"os";"path/filepath";"runtime/debug";"slices";"strings";"testing")
type arch613file struct{name string;body []byte}
func load613(t *testing.T,version string) []arch613file{
 f,e:=os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_613_TS"),version+".tgz"));if e!=nil{t.Fatal(e)};defer f.Close();g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer g.Close()
 r:=tar.NewReader(g);var files []arch613file;var total int64
 for{h,e:=r.Next();if e==io.EOF{break};if e!=nil{t.Fatal(e)};if h.Typeflag!=tar.TypeReg&&h.Typeflag!=tar.TypeRegA{continue};if h.Size<256||h.Size>8<<20||total+h.Size>10<<20{continue};if !strings.HasPrefix(h.Name,"package/"){t.Fatal("corpus path")};b,e:=io.ReadAll(r);if e!=nil||int64(len(b))!=h.Size{t.Fatal("source exact",e)};files=append(files,arch613file{strings.TrimPrefix(h.Name,"package/"),b});total+=h.Size}
 if total<2<<20{t.Fatal("inadequate native block scale",version,total)};slices.SortFunc(files,func(a,b arch613file)int{return strings.Compare(a.name,b.name)});t.Logf("source_version=%s files=%d logical=%d",version,len(files),total);return files
}


var trace613Active bool
type event613 struct{Group int;Target bool;ID [32]byte;N int64}
var trace613 []event613
var trace613Budget,trace613Hits,trace613Misses,trace613Bytes int64
func trace613Append(c *authWinCache,i int,target bool,id [32]byte,n int){
 trace613=append(trace613,event613{i,target,id,int64(n)});c.mu.Lock();trace613Budget=c.budget;c.mu.Unlock();trace613Hits=c.hits.Load();trace613Misses=c.misses.Load();trace613Bytes=c.bytes.Load()
}
type lru613 struct{limit,used,hits,misses,read int64;order []event613}
func(c *lru613)contains(id [32]byte)bool{for _,v:=range c.order{if v.ID==id{return true}};return false}
func(c *lru613)access(e event613){for i,v:=range c.order{if v.ID==e.ID{c.hits++;copy(c.order[i:],c.order[i+1:]);c.order[len(c.order)-1]=v;return}};c.misses++;c.read+=e.N;if e.N>c.limit/2{return};for c.used+e.N>c.limit&&len(c.order)>0{c.used-=c.order[0].N;c.order=c.order[1:]};c.used+=e.N;c.order=append(c.order,e)}
func replay613(events []event613,limit int64,mode string)lru613{c:=lru613{limit:limit};for lo:=0;lo<len(events);{
  hi:=lo+1;for hi<len(events)&&events[hi].Group==events[lo].Group{hi++};group:=events[lo:hi]
  if !group[0].Target{panic("trace group target missing")};c.access(group[0]);switch mode{case "resident-first":var resident,miss []event613;for _,e:=range group[1:]{if c.contains(e.ID){resident=append(resident,e)}else{miss=append(miss,e)}};for _,e:=range resident{c.access(e)};for _,e:=range miss{c.access(e)}
  case "reverse":for j:=len(group)-1;j>=1;j--{c.access(group[j])}
  default:for _,e:=range group[1:]{c.access(e)}
  };lo=hi};return c}
func TestBacklogCandidateLocal613(t *testing.T){
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close();if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 versions:=[]string{"2.0.9","2.0.10","2.1.4","3.9.10","4.0.8","4.3.3"}
 var manifests []manifestV1;var logical int64
 for _,v:=range versions{for _,f:=range load613(t,v){if len(f.body)<16<<10{continue}; // retain natural logical key across releases; all source bodies remain exact
  key:=f.name;done:=s.beginOp();ing,e:=s.ingestStream(bytes.NewReader(f.body),true,ingestOptions{size:int64(len(f.body)),overlapFlush:true});if e==nil{_,e=s.commitIngested("b",key,ing,"application/octet-stream",nil,putCondition{})};done();if e!=nil{t.Fatal(e)};ent,e:=s.lookupObject("b",key);if e!=nil{t.Fatal(e)};m,e:=s.readVerifiedManifest(ent.manifestUUID,ent.manifestSHA256);if e!=nil{t.Fatal(e)};manifests=append(manifests,m);logical+=int64(len(f.body))
 }}
 if logical<32<<20{t.Fatal("need real source working set",logical)};t.Logf("actual source logical=%d roots=%d",logical,len(manifests))
 prior:=debug.SetMemoryLimit(256<<20);defer debug.SetMemoryLimit(prior)
 for _,arm:=range []struct{name,order string;limit int64}{{"bounded-newest","newest",256<<20},{"unlimited-newest","newest",math.MaxInt64}}{t.Run(arm.name,func(t *testing.T){
  debug.SetMemoryLimit(arm.limit);trace613=nil;trace613Active=true;rep,e:=s.AuthorityMigrate(AuthPolicy{Order:arm.order,AllowDelta:true,AllowRep:false,Strategy:"forced",NoZN7:true,MaxBases:1,Candidates:4,MaxDepth:2,MinSaving:.10,Apply:false,Workers:1});trace613Active=false;if e!=nil{t.Fatal(e)};if len(trace613)==0{t.Fatal("no actual source access trace")}
  old:=replay613(trace613,trace613Budget,"canonical");if old.hits!=trace613Hits||old.misses!=trace613Misses||old.read!=trace613Bytes||rep.CacheHits!=trace613Hits||rep.CacheMisses!=trace613Misses||rep.DecodedBytes!=trace613Bytes{t.Fatalf("original replay disagrees with native cache: %d/%d/%d vs %d/%d/%d report %+v",old.hits,old.misses,old.read,trace613Hits,trace613Misses,trace613Bytes,rep)}
  var groups,withCand int;for i,e:=range trace613{if e.Target{groups++;if i+1<len(trace613)&&trace613[i+1].Group==e.Group{withCand++}}}
  plan,e:=json.Marshal(rep.Plans);if e!=nil{t.Fatal(e)};t.Logf("observed budget=%d events=%d groups=%d candidate_groups=%d actual_hits=%d misses=%d decoded_bytes=%d plans=%d plan_sha=%x",trace613Budget,len(trace613),groups,withCand,old.hits,old.misses,old.read,len(rep.Plans),sha256.Sum256(plan))
  for _,limit:=range []int64{trace613Budget,16<<20,32<<20,64<<20,96<<20}{for _,mode:=range []string{"canonical","resident-first","reverse"}{v:=replay613(trace613,limit,mode);t.Logf("replay actual_trace budget=%d mode=%s hits=%d misses=%d decoded_bytes=%d",limit,mode,v.hits,v.misses,v.read)}}
 })}
 trace613Active=false;debug.SetMemoryLimit(prior)
 for _,m:=range manifests{raw,e:=s.manifestBytes(m);if e!=nil{t.Fatal(e)};h:=sha256.Sum256(raw);if hex.EncodeToString(h[:])!=m.ObjectSHA256{t.Fatal("native original SHA")}}
 deep,e:=s.Verify(true);if e!=nil||!deep.OK(){t.Fatal("native deep",e,deep.Issues)}
}
