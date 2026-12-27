package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "net/http/httptest"
 "os"
 "reflect"
 "runtime"
 "slices"
 "testing"
 "time"
)
func TestBacklogNativeStateRunCache2353(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e)
 if fmt.Sprintf("%x",sha256.Sum256(raw))!="83eb56a44ba0ebf9c3165ef94bf6343ba788b9ed236b9f558603864714831a2d"{t.Fatal("owner fixture")}
 store,e:=OpenStore(t.TempDir());must(e);defer store.Close();must(store.CreateBucket("state"))
 hold:=store.maintRun.hold();defer hold()
 cred:=Credentials{AccessKeyID:"LOCAL2353",SecretAccessKey:"NativeStateCacheStudy"}
 srv:=httptest.NewServer(NewServer(store,cred,"us-east-1"));defer srv.Close()
 cfg:=syncClientConfig{Endpoint:srv.URL,Creds:cred,Region:"us-east-1",HTTPClient:srv.Client(),Out:io.Discard}
 client:=func()*streamStateClient{sc,e:=newStreamClient(cfg,"s3://state/local");must(e);c,e:=newStreamStateClient(sc,"latest");must(e);return c}
 type entry struct{k,v []byte}
 build:=func(run,n int)([]byte,stateRun){w:=newStateRunWriter();es:=make([]entry,0,n*2)
  for i:=range n{off:=(i*2771+run*113983)%(len(raw)-4096);p:=raw[off:off+4096];sum:=sha256.Sum256(p);k:=[]byte(fmt.Sprintf("k%08d-%x",i,sum[:8]));id:=[]byte(fmt.Sprintf("i%08d-%x",i,sum[:8]));l:=stateLatest{off:int64(off),time:int64(run),del:i%17==0,val:p};es=append(es,entry{k,l.encode()},entry{id,[]byte(fmt.Sprint(off))})}
  slices.SortFunc(es,func(a,b entry)int{return bytes.Compare(a.k,b.k)})
  for _,r:=range es{must(w.add(r.k,r.v))}
  p,r:=w.finish();r.Written=uint64(run+1);return p,r
 }
 // Verify writer-side ownership against the exact stock method. Alter only our private caller buffer
 // after native publication has completed; persisted bytes are independently checked afterwards.
 for arm:=0;arm<2;arm++{c:=client();p,r:=build(arm,48);if arm==0{must(c.stockPutRun2353(t.Context(),p,r))}else{must(c.putRun(t.Context(),p,r))}
  ix:=c.cache[r.Sum];if len(ix.blocks)==0{t.Fatal("missing actual index")}
  want:=bytes.Clone(ix.blocks[0].first);j:=bytes.Index(p[r.IndexAt:],want);if j<0{t.Fatal("first key position")};p[r.IndexAt+int64(j)]^=1
  if bytes.Equal(ix.blocks[0].first,want)!=(arm==1){t.Fatal("writer backing ownership",arm)}
  fresh:=client();proof,b,e:=fresh.whole(t.Context(),r);must(e)
  if !bytes.Equal(proof.blocks[0].first,want)||fmt.Sprintf("%x",sha256.Sum256(b))!=r.Sum{t.Fatal("actual persisted proof")}
 }
 // Prepare real signed native input runs, one at a time, before heap panels.
 for _,n:=range []int{64,1024}{
  var runs []stateRun
  prep:=client()
  for i:=range 6{p,r:=build(i+10+n,n);must(prep.putRun(t.Context(),p,r));runs=append(runs,r)}
  prep=nil;runtime.GC()
  for _,r:=range runs{
   a,b,e:=client().stockWhole2353(t.Context(),r);must(e)
   c,p,e:=client().whole(t.Context(),r);must(e)
   if !reflect.DeepEqual(a,c)||!bytes.Equal(b,p)||fmt.Sprintf("%x",sha256.Sum256(p))!=r.Sum{t.Fatal("exact whole/metadata")}
   // Same complete native proof before and after the private whole-buffer lifetime boundary.
   want:=bytes.Clone(c.blocks[0].first);at:=bytes.Index(p[r.IndexAt:],want);if at<0{t.Fatal("whole index locate")};p[r.IndexAt+int64(at)]^=1
   if !bytes.Equal(c.blocks[0].first,want){t.Fatal("whole retained index aliases payload")}
  }
  var total,index int64;for _,r:=range runs{total+=r.Size;index+=r.Size-r.IndexAt}
  for rep:=0;rep<3;rep++{for k:=0;k<2;k++{arm:=(rep+k)%2
   c:=client();runtime.GC();var a,b,z runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now()
   for _,r:=range runs{if arm==0{_,_,e=c.stockWhole2353(t.Context(),r)}else{_,_,e=c.whole(t.Context(),r)};must(e)}
   wall:=time.Since(start);runtime.ReadMemStats(&b);runtime.GC();runtime.ReadMemStats(&z)
   if len(c.cache)!=len(runs){t.Fatal("cache coverage")}
   for _,r:=range runs{ix,e:=c.index(t.Context(),r);must(e);if ix.run!=r||len(ix.idVals)==0{t.Fatal("cache decode")}
    block,e:=c.block(t.Context(),ix,0);must(e);var first []byte;must(stateBlockEntries(block,func(k,v []byte)error{if first==nil{first=k};return nil}));if !bytes.Equal(first,ix.blocks[0].first){t.Fatal("actual block proof")}
   }
   runtime.KeepAlive(c)
   t.Logf("rows_per_run=%d arm=%d rep=%d native_input=%d exact_index_bytes=%d live_delta=%d total_alloc=%d wall=%s",n,arm,rep,total,index,int64(z.HeapAlloc)-int64(a.HeapAlloc),b.TotalAlloc-a.TotalAlloc,wall)
  }}
 }
 v,e:=store.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
