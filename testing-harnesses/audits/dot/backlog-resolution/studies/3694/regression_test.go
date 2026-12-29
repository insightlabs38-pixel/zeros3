package main
import("bytes";"crypto/sha256";"encoding/hex";"fmt";"io";"net/http/httptest";"os";"path/filepath";"sort";"strings";"sync";"sync/atomic";"testing";"time")
var sched3694 struct{nextCalls,nextNS,rows,noteCalls,noteNS,wakeSent,wakeCoalesced,takeCalls,takeNS,takes atomic.Uint64}
func TestBacklogActualOptimizerWake3694(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 source:="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
 var paths []string
 must(filepath.WalkDir(source,func(p string,d os.DirEntry,e error)error{if e!=nil{return e};if !d.IsDir()&&strings.HasSuffix(p,".go"){paths=append(paths,p)};return nil}));sort.Strings(paths)
 // Actual installed Go source directories, one sample per family.
 var dirs []string;by:=map[string]string{}
 for _,p:=range paths{d:=filepath.Dir(p);if _,ok:=by[d];!ok{by[d]=p;dirs=append(dirs,d)}}
 for _,arm:=range []struct{name string;n int;settle,max time.Duration;repeat int}{{"steady-128",128,time.Hour,2*time.Hour,2},{"overflow-1025",1025,time.Hour,2*time.Hour,1},{"active-64",64,40*time.Millisecond,200*time.Millisecond,2}}{
  t.Run(arm.name,func(t *testing.T){
   counters:=[]*atomic.Uint64{&sched3694.nextCalls,&sched3694.nextNS,&sched3694.rows,&sched3694.noteCalls,&sched3694.noteNS,&sched3694.wakeSent,&sched3694.wakeCoalesced,&sched3694.takeCalls,&sched3694.takeNS,&sched3694.takes}
   for _,v:=range counters{v.Store(0)}
   if len(dirs)<arm.n{t.Fatalf("insufficient actual source directories: %d",len(dirs))}
   s,e:=openStoreWith(t.TempDir(),true,true,true);must(e)
   closed:=false;defer func(){if !closed{s.Close()}}();must(s.CreateBucket("bench"))
   q:=newOptSched(defaultServeOptimizePolicy(),arm.settle,arm.max,50)
   must(s.startMaintenanceWith(MaintOptions{},0,-1,q))
   creds:=Credentials{AccessKeyID:"local-fixture",SecretAccessKey:"local-fixture-only"};srv:=NewServer(s,creds,"us-east-1")
   call:=func(method,key string,data []byte)(int,[]byte,time.Duration,error){
    req:=httptest.NewRequest(method,"http://local-fixture/bench/"+key,bytes.NewReader(data))
    v:=sha256.Sum256(data);if e:=signSigV4Request(req,creds,"us-east-1",hex.EncodeToString(v[:]),time.Now());e!=nil{return 0,nil,0,e}
    wr:=httptest.NewRecorder();start:=time.Now();srv.ServeHTTP(wr,req);elapsed:=time.Since(start);res:=wr.Result();defer res.Body.Close();raw,e:=io.ReadAll(res.Body);return res.StatusCode,raw,elapsed,e
   }
   data:=make([][]byte,arm.n);keys:=make([]string,arm.n)
   for i:=0;i<arm.n;i++{idx:=i*len(dirs)/arm.n;p:=by[dirs[idx]];b,e:=os.ReadFile(p);must(e);data[i]=b[:min(len(b),8192)];keys[i]=fmt.Sprintf("source-%05d/item.go",idx)}
   // Seed one known object; concurrent reads target immutable seed only.
   code,_,_,e:=call("PUT","control/seed.go",data[0]);must(e);if code!=200{t.Fatal("seed",code)}
   var loads atomic.Uint64;var readBad atomic.Bool;stop:=make(chan struct{});var wg sync.WaitGroup
   for i:=0;i<2;i++{wg.Add(1);go func(){defer wg.Done();for{select{case<-stop:return;default:};code,b,_,e:=call("GET","control/seed.go",nil);if e!=nil||code!=200||!bytes.Equal(b,data[0]){readBad.Store(true);return};loads.Add(1);time.Sleep(time.Millisecond)}}()}
   started:=time.Now();var lat []int64
   for k:=0;k<arm.repeat;k++{for i:=range keys{code,b,dt,e:=call("PUT",keys[i],data[i]);if e!=nil||code!=200{close(stop);wg.Wait();t.Fatal("put",i,code,e,string(b))};lat=append(lat,dt.Nanoseconds())}}
   elapsed:=time.Since(started);close(stop);wg.Wait();if readBad.Load()||loads.Load()==0{t.Fatal("reader verification",loads.Load())}
   for i:=range keys{code,b,_,e:=call("GET",keys[i],nil);must(e);if code!=200||!bytes.Equal(b,data[i]){t.Fatal("final exact read",i,code)}}
   st:=q.status();must(s.Close());closed=true
   if sched3694.noteCalls.Load()==0||sched3694.nextCalls.Load()==0{t.Fatal("no actual scheduler observations")}
   sort.Slice(lat,func(i,j int)bool{return lat[i]<lat[j]});t.Logf("actual local signed handler %s PUT=%d concurrentGET=%d wall=%s p50ns=%d p95ns=%d next=%d nextElapsedNS=%d scannedRows=%d note=%d noteElapsedNS=%d pokeSent=%d pokeCoalesced=%d take=%d started=%d takeElapsedNS=%d pending=%d overflow=%d slices=%d",arm.name,len(lat),loads.Load(),elapsed,lat[len(lat)/2],lat[(len(lat)-1)*95/100],sched3694.nextCalls.Load(),sched3694.nextNS.Load(),sched3694.rows.Load(),sched3694.noteCalls.Load(),sched3694.noteNS.Load(),sched3694.wakeSent.Load(),sched3694.wakeCoalesced.Load(),sched3694.takeCalls.Load(),sched3694.takes.Load(),sched3694.takeNS.Load(),st.PendingFams,st.Overflows,st.Slices)
  })
 }
}
