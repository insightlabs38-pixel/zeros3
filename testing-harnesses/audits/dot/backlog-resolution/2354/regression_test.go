package main
import(
 "bytes"
 "context"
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
func spoolState2354(ctx context.Context,c *streamStateClient,r stateRun,dir string,span int64)(ix *stateRunIndex,file *os.File,err error){
 if span<=0||r.Size<int64(len(stateRunMagic))||r.IndexAt<int64(len(stateRunMagic))||r.IndexAt>r.Size||r.IDs<0||r.IDs>0&&(r.SetAt<int64(len(stateRunMagic))||r.SetAt>r.IndexAt){return nil,nil,errStateRun}
 f,e:=os.CreateTemp(dir,"state-run-*");if e!=nil{return nil,nil,e}
 ok:=false;defer func(){if !ok{f.Close();os.Remove(f.Name())}}()
 h:=sha256.New()
 for off:=int64(0);off<r.Size;{
  n:=min(span,r.Size-off);p,_,found,e:=c.get(ctx,c.runKey(r),off,n);if e!=nil{return nil,nil,e};if !found||int64(len(p))!=n{return nil,nil,errStateRun}
  if off==0&&!bytes.HasPrefix(p,[]byte(stateRunMagic)){return nil,nil,errStateRun}
  if _,e=h.Write(p);e!=nil{return nil,nil,e}
  if m,e:=f.Write(p);e!=nil||m!=len(p){if e==nil{e=io.ErrShortWrite};return nil,nil,e};off+=n
 }
 if fmt.Sprintf("%x",h.Sum(nil))!=r.Sum{return nil,nil,errStateRun}
 x:=make([]byte,r.Size-r.IndexAt);if n,e:=f.ReadAt(x,r.IndexAt);e!=nil||n!=len(x){return nil,nil,errStateRun}
 ix,e=parseStateRunIndex(r,x);if e!=nil{return nil,nil,e}
 if r.IDs>0{y:=make([]byte,r.IndexAt-r.SetAt);if n,e:=f.ReadAt(y,r.SetAt);e!=nil||n!=len(y){return nil,nil,errStateRun};if e=ix.parseSet(y);e!=nil{return nil,nil,e}}
 c.cache[r.Sum]=ix;ok=true;return ix,f,nil
}
func TestBacklogNativeStateSpool2354(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e)
 if fmt.Sprintf("%x",sha256.Sum256(raw))!="83eb56a44ba0ebf9c3165ef94bf6343ba788b9ed236b9f558603864714831a2d"{t.Fatal("fixture")}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();must(s.CreateBucket("state"));hold:=s.maintRun.hold();defer hold()
 cred:=Credentials{AccessKeyID:"LOCAL2354",SecretAccessKey:"StateBoundedSpoolFixture"};srv:=httptest.NewServer(NewServer(s,cred,"us-east-1"));defer srv.Close()
 cfg:=syncClientConfig{Endpoint:srv.URL,Creds:cred,Region:"us-east-1",HTTPClient:srv.Client(),Out:io.Discard}
 client:=func()*streamStateClient{sc,e:=newStreamClient(cfg,"s3://state/actual");must(e);c,e:=newStreamStateClient(sc,"state");must(e);return c}
 type entry struct{k,v []byte}
 for _,n:=range []int{512,2048}{
  var runs []stateRun;var total int64;prep:=client();var last []byte
  for j:=range 6{
   w:=newStateRunWriter();var es []entry
   for i:=range n{
    id:=i+j*n/3;off:=(id*2791+j*7319)%(len(raw)-2048);p:=raw[off:off+2048]
    l:=stateLatest{off:int64(j*n+i),time:int64(n-j),del:i%19==0,val:p}
    es=append(es,entry{[]byte(fmt.Sprintf("k%08d",id)),l.encode()},entry{[]byte(fmt.Sprintf("i%08d",id)),[]byte(fmt.Sprint(off))})
    if i%8==0{var win stateWindow;win.count=1;v,ok:=parseStateDec([]byte(fmt.Sprint(bytes.Count(p,[]byte{'\n'}))));if !ok{t.Fatal("decimal")};win.addValue(&v);es=append(es,entry{stateWindowKey(int64(id/8*1000-500),[]byte("source")),win.encode()})}
   }
   slices.SortFunc(es,func(a,b entry)int{return bytes.Compare(a.k,b.k)})
   for _,r:=range es{must(w.add(r.k,r.v))}
   p,r:=w.finish();r.Written=uint64(j+1+n);must(prep.putRun(t.Context(),p,r));runs=append([]stateRun{r},runs...);total+=r.Size;last=p
  }
  prep=nil
  sp:=&StreamStateSpec{Kind:"latest",Key:"key",Order:"time"}
  var oracle stateRun;var expected []byte
  for rep:=0;rep<2;rep++{for lane:=0;lane<3;lane++{
   arm:=(rep+lane)%3;span:=int64(256<<10);if arm==2{span=1<<20}
   c:=client();runtime.GC();var before,mid,after runtime.MemStats;runtime.ReadMemStats(&before)
   observed:=func(){runtime.GC();runtime.ReadMemStats(&mid)}
   start:=time.Now();var out stateRun
   gen:=uint64(n*100+rep*3+lane)
   if arm==0{out,e=c.mergeStock2354(t.Context(),sp,runs,gen,observed)}else{out,e=c.mergeSpool2354(t.Context(),sp,runs,gen,t.TempDir(),span,observed)};must(e)
   wall:=time.Since(start);runtime.ReadMemStats(&after);stats:=c.stats
   _,p,e:=c.whole(t.Context(),out);must(e);out.Written=0
   if rep==0&&lane==0{oracle=out;expected=p}else if !reflect.DeepEqual(oracle,out)||!bytes.Equal(expected,p){t.Fatal("exact canonical merged row and bytes")}
   t.Logf("rows_per_run=%d arm=%d rep=%d source_bytes=%d requests=%d state_read=%d output=%d live_input_delta=%d total_alloc=%d wall=%s",n,arm,rep,total,stats.Requests,stats.StateBytes,len(p),int64(mid.HeapAlloc)-int64(before.HeapAlloc),after.TotalAlloc-before.TotalAlloc,wall)
  }}
  // One private owned corrupt-current run: source digest mismatch must precede any output.
  c:=client();bad:=runs[0];p:=bytes.Clone(last);p[len(p)-1]^=1
  _,e=s.PutObject("state",c.runKey(bad),p,"application/octet-stream",nil);must(e)
  if _,e=c.mergeSpool2354(t.Context(),sp,runs,uint64(n*100+99),t.TempDir(),256<<10,nil);e==nil||c.stats.RunsWritten!=0{t.Fatal("changed source must refuse before output")}
  // restore exact native bytes before final store proof
  _,e=s.PutObject("state",c.runKey(bad),last,"application/octet-stream",nil);must(e)
 }
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
