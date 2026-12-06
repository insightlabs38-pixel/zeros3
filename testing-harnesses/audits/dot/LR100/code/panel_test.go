package main
import (
 "crypto/sha256"
 "fmt"
 "math/rand"
 "net/http/httptest"
 "runtime"
 "sync"
 "slices"
 "testing"
 "time"
)
func TestLR100MetadataPanel(t *testing.T){
 for _, c:=range []struct{name string; every,n int; loose, scatter, warm bool}{
  {"one",0,1040,false,true,false},
  {"four-interleaved",260,1040,false,true,false},
  {"thirty-two-interleaved",33,1056,false,true,false},
  {"thirty-two-monotonic",33,1056,false,false,false},
  {"loose",0,1040,true,true,false},
  {"hot",65,1040,false,true,true},
 }{
  t.Run(c.name,func(t *testing.T){
   old:=smallObjectSegments; smallObjectSegments=!c.loose; defer func(){smallObjectSegments=old}()
   s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
   const bucket="catalog"
   if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
   rng:=rand.New(rand.NewSource(23319))
   perm:=make([]int,c.n);if c.scatter{perm=rng.Perm(c.n)}else{for i:=range perm{perm[i]=i}}
   for i,j:=range perm{
    k:=fmt.Sprintf("target/unit-%05d",j)
    if _,e=s.PutObject(bucket,k,[]byte(k),"text/plain",nil);e!=nil{t.Fatal(e)}
    if c.every>0&&(i+1)%c.every==0{s.sealSegments()}
   }
   s.sealSegments()
   srv:=NewServer(s,Credentials{AccessKeyID:"unused",SecretAccessKey:"unused"},"us-east-1")
   query:="list-type=2&prefix=target%2F&max-keys=1000"
   pg,e:=s.ListObjectsV2(bucket,"target/","","",1000);if e!=nil||len(pg.contents)!=1000{t.Fatal(e,len(pg.contents))}
   if c.warm{
    for _,obj:=range pg.contents{if _,e=s.servedManifest(obj.entry.manifestUUID,obj.entry.manifestSHA256);e!=nil{t.Fatal(e)}}
   }
   packs:=map[int32]bool{}; loose,hot:=0,0
   state:=s.packSnap()
   for _,r:=range pg.contents{
    if loc,ok:=state.lookup(r.entry.manifestSHA256);ok{packs[loc.pack]=true}else{loose++}
    if s.mcache.peek(r.entry.manifestSHA256,r.entry.manifestUUID)!=nil{hot++}
   }
   fmt.Printf("LR100FIXTURE %s %d %d %d\n",c.name,len(packs),loose,hot)
   mode100.Store(0); ctrl:=httptest.NewRecorder(); srv.handleListObjectsV2(ctrl,bucket,query)
   expected:=sha256.Sum256(ctrl.Body.Bytes())
   if ctrl.Code!=200{t.Fatal(ctrl.Body.String())}
   for rep:=range 9{
    for offset:=range 6{
     mode:=(rep+offset)%6
     mode100.Store(int32(mode))
     runtime.GC()
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     before:=packOpens100.Load()
     w:=httptest.NewRecorder()
     now:=time.Now();srv.handleListObjectsV2(w,bucket,query)
     elapsed:=time.Since(now)
     opens:=packOpens100.Load()-before
     runtime.ReadMemStats(&b)
     if w.Code!=200||sha256.Sum256(w.Body.Bytes())!=expected{t.Fatalf("response diverged %s mode=%d",c.name,mode)}
     fmt.Printf("LR100HTTP %s %d %d %d %d %d\n",c.name,rep,mode,elapsed.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,opens)
    }
   }
   if c.name=="thirty-two-interleaved"||c.name=="thirty-two-monotonic"||c.name=="one"||c.name=="hot"{
    arms:=[]int32{0,2,4,5}
    for _,clients:=range []int{4,12}{
     for rep:=range 7 { for j:=range arms{
      mode:=arms[(j+rep)%len(arms)]
      mode100.Store(mode)
      runtime.GC()
      var a,b runtime.MemStats
      runtime.ReadMemStats(&a)
      before:=packOpens100.Load()
      start:=make(chan struct{})
      var wg sync.WaitGroup
      spans:=make([]int64,clients)
      valid:=make([]bool,clients)
      for i:=range clients{
       wg.Go(func(){
        w:=httptest.NewRecorder()
        <-start
        now:=time.Now();srv.handleListObjectsV2(w,bucket,query)
        spans[i]=time.Since(now).Nanoseconds()
        valid[i]=w.Code==200&&sha256.Sum256(w.Body.Bytes())==expected
       })
      }
      now:=time.Now();close(start);wg.Wait()
      elapsed:=time.Since(now)
      opens:=packOpens100.Load()-before
      runtime.ReadMemStats(&b)
      for _,v:=range valid{if !v {t.Fatalf("concurrent response diverged %s mode=%d",c.name,mode)}}
      slices.Sort(spans)
      fmt.Printf("LR100GROUP %s %d %d %d %d %d %d %d\n",c.name,clients,rep,mode,elapsed.Nanoseconds(),spans[(clients*95+99)/100-1],b.TotalAlloc-a.TotalAlloc,opens)
     }}
    }
   }
   mode100.Store(0)
  })
 }
}
