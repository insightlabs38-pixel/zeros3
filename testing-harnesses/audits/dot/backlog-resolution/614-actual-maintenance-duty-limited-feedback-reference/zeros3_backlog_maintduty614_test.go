package main
import("archive/tar";"bytes";"compress/gzip";"context";"fmt";"io";"net/http";"net/http/httptest";"os";"path/filepath";"slices";"strings";"sync";"sync/atomic";"testing";"time")
type arch614file struct{name string;body []byte}
func load614(t *testing.T,version string) []arch614file{
 f,e:=os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_614_TS"),version+".tgz"));if e!=nil{t.Fatal(e)};defer f.Close();g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer g.Close()
 r:=tar.NewReader(g);var files []arch614file;var total int64
 for{h,e:=r.Next();if e==io.EOF{break};if e!=nil{t.Fatal(e)};if h.Typeflag!=tar.TypeReg&&h.Typeflag!=tar.TypeRegA{continue};if h.Size<256||h.Size>8<<20||total+h.Size>10<<20{continue};if !strings.HasPrefix(h.Name,"package/"){t.Fatal("corpus path")};b,e:=io.ReadAll(r);if e!=nil||int64(len(b))!=h.Size{t.Fatal("source exact",e)};files=append(files,arch614file{strings.TrimPrefix(h.Name,"package/"),b});total+=h.Size}
 if total<2<<20{t.Fatal("inadequate native block scale",version,total)};slices.SortFunc(files,func(a,b arch614file)int{return strings.Compare(a.name,b.name)});t.Logf("source_version=%s files=%d logical=%d",version,len(files),total);return files
}


type duty614sample struct{at time.Time;dur time.Duration;whole bool}
type duty614log struct{mu sync.Mutex;rows []duty614sample;bad atomic.Int64}
func(l *duty614log)take(a,b time.Time)(int,int,time.Duration,time.Duration){l.mu.Lock();defer l.mu.Unlock();var whole,small []time.Duration;for _,x:=range l.rows{if x.at.Before(a)||x.at.After(b){continue};if x.whole{whole=append(whole,x.dur)}else{small=append(small,x.dur)}};p:=func(x []time.Duration)time.Duration{if len(x)==0{return 0};slices.Sort(x);return x[min(len(x)-1,len(x)*99/100)]};return len(whole),len(small),p(whole),p(small)}
func TestBacklogMaintDuty614(t *testing.T){
 versions:=[]string{"3.9.10","4.0.8","4.3.3"};var files []map[string][]byte
 for _,v:=range versions{m:=map[string][]byte{};for _,x:=range load614(t,v){if len(x.body)>=65536{m[x.name]=x.body[:min(len(x.body),2<<20)]}};files=append(files,m)}
 var shared []string;for k:=range files[0]{if files[1][k]!=nil&&files[2][k]!=nil&&!bytes.Equal(files[0][k],files[2][k]){shared=append(shared,k)}};slices.SortFunc(shared,func(a,b string)int{x,y:=len(files[0][a])+len(files[1][a])+len(files[2][a]),len(files[0][b])+len(files[1][b])+len(files[2][b]);if x!=y{return y-x};return strings.Compare(a,b)});if len(shared)<4{t.Fatal("insufficient actual shared files",len(shared))};shared=shared[:min(len(shared),12)]
 // Same legitimate sealed segment test geometry as published DF37 fixture.
 oldTarget,oldMin:=segTargetBytes,segMinSealBytes;segTargetBytes,segMinSealBytes=3<<20,1<<20;defer func(){segTargetBytes,segMinSealBytes=oldTarget,oldMin}()
 // Controlled 1MiB bodies assembled from genuine version bytes: a shared
 // 512KiB prefix from latest plus that version's own 512KiB source tail.
 // Repeat only to fill independently declared fixed slices.
 fill:=func(dst,src []byte){for off:=0;off<len(dst);{off+=copy(dst[off:],src)}}
 for _,readers:=range []int{2,8}{for _,arm:=range []int{25,50,75,0}{t.Run(fmt.Sprintf("readers%d-arm%d",readers,arm),func(t *testing.T){
  s,e:=openStoreWith(t.TempDir(),true,true,true);if e!=nil{t.Fatal(e)};defer s.Close();if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
  var keys []string;current:=map[string][]byte{};var logical int64
  for _,f:=range files{for j,name:=range shared{k:=fmt.Sprintf("key%03d",j);body:=make([]byte,1<<20);fill(body[:512<<10],files[2][name]);fill(body[512<<10:],f[name]);done:=s.beginOp();ing,e:=s.ingestStream(bytes.NewReader(body),true,ingestOptions{size:int64(len(body)),overlapFlush:true});if e==nil{_,e=s.commitIngested("b",k,ing,"application/octet-stream",nil,putCondition{})};done();if e!=nil{t.Fatal(e)};current[k]=body;logical+=int64(len(body))}}
  for j:=range shared{keys=append(keys,fmt.Sprintf("key%03d",j))}
  sealed:=len(s.packSnap().packs);t.Logf("fixture actual sealed packs=%d",sealed);if sealed==0{t.Fatal("no native sealed packs in controlled fixture")};keep:=0;pr,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&keep});if e!=nil{t.Fatal(e)};if e=s.ApplyHistoryPrune(&pr);e!=nil{t.Fatal(e)}
  cred:=Credentials{AccessKeyID:"LOCALTEST614ONLYKEY",SecretAccessKey:"local-test-only-not-a-real-credential-614"}
  svc:=httptest.NewServer(NewServer(s,cred,"us-east-1"));defer svc.Close();client:=svc.Client();client.Timeout=10*time.Second
  ctx,cancel:=context.WithCancel(context.Background());defer cancel();var wg sync.WaitGroup;log:=&duty614log{}
  for i:=0;i<readers;i++{wg.Add(1);go func(worker int){defer wg.Done();for seq:=0;ctx.Err()==nil;seq++{
   key:=keys[(seq+worker)%len(keys)];body:=current[key];whole:=(seq+worker)%4==0;off:=(seq*4093+worker*109)%(len(body)-4096)
   req,e:=http.NewRequestWithContext(ctx,"GET",svc.URL+"/b/"+key,nil);if e!=nil{log.bad.Add(1);return};want:=body;status:=200;if !whole{req.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",off,off+4095));want=body[off:off+4096];status=206}
   if e=signSigV4Request(req,cred,"us-east-1",emptySHA256Hex,time.Now());e!=nil{log.bad.Add(1);return}
   st:=time.Now();resp,e:=client.Do(req);if e!=nil{if ctx.Err()==nil{log.bad.Add(1)};return};got,e:=io.ReadAll(resp.Body);resp.Body.Close();at:=time.Now()
   if e!=nil||resp.StatusCode!=status||!bytes.Equal(got,want){if ctx.Err()==nil{log.bad.Add(1)};return}
   log.mu.Lock();log.rows=append(log.rows,duty614sample{at,at.Sub(st),whole});log.mu.Unlock()
  }}(i)}
  baseStart:=time.Now();time.Sleep(600*time.Millisecond);baseEnd:=time.Now();bw,br,pw,pr99:=log.take(baseStart,baseEnd);t.Logf("baseline readers=%d arm=%d keys=%d logical=%d pruned=%d whole_n=%d range_n=%d whole_p99=%s range_p99=%s",readers,arm,len(keys),logical,pr.VersionsPruned,bw,br,pw,pr99)
  duty:=arm;if duty==0{duty=50};deadline:=time.Now().Add(25*time.Second);begin:=time.Now();totalRetired,totalWritten:=0,0;var reclaimed int64;drained,confirming:=false,false;var passes int
  for passes<12&&time.Now().Before(deadline){
   opt:=defaultMaintOptions();opt.Wait=2*time.Second;opt.MaxSourcePacks=1;opt.MaxLivePercent=90;opt.DutyPercent=duty
   at:=time.Now();rep,e:=s.maintainOnline(ctx,opt);end:=time.Now();if e!=nil{cancel();wg.Wait();t.Fatal("maintenance",e)}
   passes++;totalRetired+=rep.PacksRetired;totalWritten+=rep.PacksWritten;reclaimed+=rep.PackBytesReclaimed
   nw,nr,w99,r99:=log.take(at,end);ratio:=0.;if nw>=64&&nr>=64&&pw>0&&pr99>0{ratio=max(float64(w99)/float64(pw),float64(r99)/float64(pr99))}
   t.Logf("pass readers=%d arm=%d pass=%d duty=%d wall=%s whole_n=%d range_n=%d whole_p99=%s range_p99=%s ratio=%.4f candidates=%d deferred=%d retired=%d written=%d reclaimed=%d reason=%q",readers,arm,passes,duty,end.Sub(at),nw,nr,w99,r99,ratio,rep.CandidatePacks,rep.PacksDeferred,rep.PacksRetired,rep.PacksWritten,rep.PackBytesReclaimed,rep.Deferred)
   if !rep.continuation(){
    if rep.foundNothing(){drained=true;break}
    if confirming||rep.Deferred!=""||rep.Error!=""||rep.Canceled||rep.PacksDeferred>0||rep.DeadDeferred||rep.LooseDeferred>0{break}
    // One separate confirmation after apparent completion, never infer drained from no continuation.
    confirming=true;continue
   }
   if arm==0&&ratio>0{if ratio>1.5{duty=max(25,duty-10)}else if ratio<1.15{duty=min(75,duty+5)}};runner:=maintRunner{opt:opt,every:15*time.Second};runner.opt.DutyPercent=duty;gap:=runner.continueGap(&rep);if left:=time.Until(deadline);left>0{time.Sleep(min(gap,left))}
  }
  end:=time.Now();cancel();wg.Wait();if log.bad.Load()!=0{t.Fatal("foreground exact reads",log.bad.Load())};nw,nr,w99,r99:=log.take(begin,end);t.Logf("summary readers=%d arm=%d drained=%v passes=%d wall=%s retired=%d written=%d reclaimed=%d whole_n=%d range_n=%d whole_p99=%s range_p99=%s",readers,arm,drained,passes,end.Sub(begin),totalRetired,totalWritten,reclaimed,nw,nr,w99,r99)
  // All current logical bytes must remain exact after every maintenance lane.
  ctx2,cancel2:=context.WithTimeout(context.Background(),20*time.Second);defer cancel2()
  for _,k:=range keys{req,e:=http.NewRequestWithContext(ctx2,"GET",svc.URL+"/b/"+k,nil);if e!=nil{t.Fatal(e)};if e=signSigV4Request(req,cred,"us-east-1",emptySHA256Hex,time.Now());e!=nil{t.Fatal(e)};resp,e:=client.Do(req);if e!=nil{t.Fatal(e)};body,e:=io.ReadAll(resp.Body);resp.Body.Close();if e!=nil||resp.StatusCode!=200||!bytes.Equal(body,current[k]){t.Fatal("final exact native read",k,e)}}
  deep,e:=s.Verify(true);if e!=nil||!deep.OK(){t.Fatal("native deep",e,deep.Issues)}
 })}}
}
