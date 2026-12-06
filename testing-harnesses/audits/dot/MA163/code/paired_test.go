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
func TestMA163Paired(t *testing.T){
 for _, c:=range []struct{name string; every,n int; loose, scatter, warm bool}{
  {"one",0,1040,false,true,false},
  {"four-interleaved",260,1040,false,true,false},
  {"thirty-two-interleaved",33,1056,false,true,false},
  {"thirty-two-monotonic",33,1056,false,false,false},
  {"loose",0,1040,true,true,false},
  {"hot",65,1040,false,true,true},
  {"ordered-head",33,1056,false,true,false},
  {"ordered-tail",33,1056,false,true,false},
  {"hot-head",33,1056,false,true,false},
 }{
  t.Run(c.name,func(t *testing.T){
   old:=smallObjectSegments; smallObjectSegments=!c.loose; defer func(){smallObjectSegments=old}()
   s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
   const bucket="catalog"
   if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
   rng:=rand.New(rand.NewSource(23319))
   perm:=make([]int,c.n);if c.scatter{perm=rng.Perm(c.n)}else{for i:=range perm{perm[i]=i}}
   if c.name=="ordered-head"||c.name=="ordered-tail" {
    const boundary=240
    front:=[]int{};back:=[]int{}
    for _,v:=range perm{
     if v<boundary{front=append(front,v)}else{back=append(back,v)}
    }
    if c.name=="ordered-head"{slices.Sort(front)}else{backFront:=front;front=back;back=backFront;for i,v:=range front{front[i]=v-boundary};for i,v:=range back{back[i]=v+(c.n-boundary)};slices.Sort(back)}
    perm=append(front,back...)
   }
   for i,j:=range perm{
    k:=fmt.Sprintf("target/unit-%05d",j)
    if _,e=s.PutObject(bucket,k,[]byte(k),"text/plain",nil);e!=nil{t.Fatal(e)}
    if c.every>0&&(i+1)%c.every==0{s.sealSegments()}
   }
   s.sealSegments()
   srv:=NewServer(s,Credentials{AccessKeyID:"unused",SecretAccessKey:"unused"},"us-east-1")
   query:="list-type=2&prefix=target%2F&max-keys=1000"
   pg,e:=s.ListObjectsV2(bucket,"target/","","",1000);if e!=nil||len(pg.contents)!=1000{t.Fatal(e,len(pg.contents))}
   if c.warm||c.name=="hot-head"{
    head:=len(pg.contents);if c.name=="hot-head"{head=224};for _,obj:=range pg.contents[:head]{if _,e=s.servedManifest(obj.entry.manifestUUID,obj.entry.manifestSHA256);e!=nil{t.Fatal(e)}}
   }
   packs:=map[int32]bool{}; loose,hot:=0,0
   state:=s.packSnap()
   for _,r:=range pg.contents{
    if loc,ok:=state.lookup(r.entry.manifestSHA256);ok{packs[loc.pack]=true}else{loose++}
    if s.mcache.peek(r.entry.manifestSHA256,r.entry.manifestUUID)!=nil{hot++}
   }
   fmt.Printf("MA163FIXTURE %s %d %d %d\n",c.name,len(packs),loose,hot)
   selected163.Store(0); ctrl:=httptest.NewRecorder(); srv.handleListObjectsV2(ctrl,bucket,query)
   expected:=sha256.Sum256(ctrl.Body.Bytes())
   if ctrl.Code!=200{t.Fatal(ctrl.Body.String())}
   for rep:=range 16{
    for offset:=range 2{
     mode:=(rep+rep/2+offset)%2
     selected163.Store(int32(mode))
     runtime.GC()
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     before:=openCount163.Load()
     w:=httptest.NewRecorder()
     now:=time.Now();srv.handleListObjectsV2(w,bucket,query)
     elapsed:=time.Since(now)
     opens:=openCount163.Load()-before
     runtime.ReadMemStats(&b)
     if w.Code!=200||sha256.Sum256(w.Body.Bytes())!=expected{t.Fatalf("response diverged %s mode=%d",c.name,mode)}
     fmt.Printf("MA163PAIR %s %d %d %d %d %d\n",c.name,rep,mode,elapsed.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,opens)
    }
   }
   if c.name=="thirty-two-interleaved"||c.name=="ordered-head"||c.name=="hot-head"{
    arms:=[]int32{0,1}
    for _,clients:=range []int{4,16}{
     for rep:=range 12 { for j:=range arms{
      mode:=arms[(j+rep)%len(arms)]
      selected163.Store(mode)
      runtime.GC()
      var a,b runtime.MemStats
      runtime.ReadMemStats(&a)
      before:=openCount163.Load()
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
      opens:=openCount163.Load()-before
      runtime.ReadMemStats(&b)
      for _,v:=range valid{if !v {t.Fatalf("concurrent response diverged %s mode=%d",c.name,mode)}}
      slices.Sort(spans)
      fmt.Printf("MA163BURST %s %d %d %d %d %d %d %d\n",c.name,clients,rep,mode,elapsed.Nanoseconds(),spans[(clients*95+99)/100-1],b.TotalAlloc-a.TotalAlloc,opens)
     }}
    }
   }
   selected163.Store(0)
  })
 }
}
