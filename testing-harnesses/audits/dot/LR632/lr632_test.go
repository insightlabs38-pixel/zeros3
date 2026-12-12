package main

import (
 "bytes"
 "fmt"
 "maps"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "slices"
 "strings"
 "sync"
 "testing"
 "time"
)

type lr632Job struct{ m []lr630Member; w lr629Span }
func lr632Transport(rs *remoteStore, groups map[string][]lr630Member, out string, width,gap int64, workers int)(int64,int,error){
 const budget=4<<20
 if width*int64(workers)>budget{return 0,0,fmt.Errorf("window budget")}
 var jobs []lr632Job
 var wire int64
 for _,key:=range slices.Sorted(maps.Keys(groups)){
  m:=groups[key]
  for _,p:=range m{if e:=lr630Prepare(p);e!=nil{return 0,0,e}}
  for _,w:=range lr630Windows(m,width,gap){
   jobs=append(jobs,lr632Job{m,w});wire+=w.hi-w.lo
  }
 }
 jobq:=make(chan int)
 errs:=make([]error,len(jobs))
 var wg sync.WaitGroup
 run:=func(job lr632Job,buf []byte)error{
  w:=job.w;buf=buf[:w.hi-w.lo]; side:=job.m[0].side
  if e:=rs.readAt(side.Key,side.ObjectSize,buf,w.lo,false);e!=nil{return e}
  for _,p:=range job.m{
   x:=p.span();lo,hi:=max(x.lo,w.lo),min(x.hi,w.hi)
   if lo>=hi{continue}
   f,e:=os.OpenFile(p.out,os.O_WRONLY,0);if e!=nil{return e}
   n,e:=f.WriteAt(buf[lo-w.lo:hi-w.lo],lo-p.side.Offset)
   if cerr:=f.Close();e==nil{e=cerr}
   if e!=nil||int64(n)!=hi-lo{return fmt.Errorf("range write got %d, expected %d: %v",n,hi-lo,e)}
  }
  return nil
 }
 for range workers{
  wg.Add(1);go func(){defer wg.Done();buf:=make([]byte,width);for i:=range jobq{errs[i]=run(jobs[i],buf)}}()
 }
 for i:=range jobs{jobq<-i};close(jobq);wg.Wait()
 for _,e:=range errs{if e!=nil{return wire,len(jobs),e}}
 for _,m:=range groups{
  for _,p:=range m{
   f,e:=os.OpenFile(p.out,os.O_RDWR,0);if e!=nil{return wire,len(jobs),e}
   e=f.Sync();if cerr:=f.Close();e==nil{e=cerr};if e!=nil{return wire,len(jobs),e}
   info,_,e:=verifyPackFile(p.out);if e!=nil||info.id!=p.side.ID{return wire,len(jobs),fmt.Errorf("pack proof %v id=%s",e,info.id)}
   if e=syncDir(out);e!=nil{return wire,len(jobs),e}
  }
 }
 return wire,len(jobs),nil
}
func TestLR632RecallEqualWindowBudget(t *testing.T){
 r:=newDF22Remote(t)
 for _,lane:=range []string{"curl","zstd"}{
  for _,delay:=range []time.Duration{0,15*time.Millisecond}{
   n:=fmt.Sprintf("%s-budget-%d",lane,delay/time.Millisecond)
   t.Run(n,func(t *testing.T){
    dir,_:=lr631SourceFixture(t,r,lane,n,4<<20)
    proxy:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,q *http.Request){
     if q.Method==http.MethodGet&&q.Header.Get("Range")!=""{time.Sleep(delay)}
     df38Forward(w,q,r.url)
    }))
    defer proxy.Close()
    df38Repoint(t,dir,proxy.URL)
    s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
    defer s.Close()
    rs,e:=remoteStoreFor(dir);if e!=nil{t.Fatal(e)}
    dirOut:=t.TempDir()
    var retained map[string][]byte
    plans:=[]struct{mode string; width,gap int64; workers int}{
     {"exact serial",4<<20,-1,1},{"group serial",4<<20,4<<10,1},
     {"exact four",1<<20,-1,4},{"group two",2<<20,4<<10,2},
    }
    for rep:=range 4{
     for step:=range plans{
      p:=plans[(rep+step)%len(plans)]
      out,e:=os.MkdirTemp(dirOut,"round-");if e!=nil{t.Fatal(e)}
      groups:=map[string][]lr630Member{}
      for _,pack:=range s.packSnap().packs{
       b:=remoteBodyAt(pack.path);if b!=nil&&b.side.IndexOffset>packHeaderSize{
        groups[b.side.Key]=append(groups[b.side.Key],lr630Member{pack.path,filepath.Join(out,pack.id+packFileSuffix),b.side})
       }
      }
      for key,m:=range groups{
       slices.SortFunc(m,func(a,b lr630Member)int{
        if a.side.Offset<b.side.Offset{return -1};if a.side.Offset>b.side.Offset{return 1};return strings.Compare(a.side.ID,b.side.ID)
       });groups[key]=m
      }
      before:=rs.snapshot();start:=time.Now()
      wire,gets,e:=lr632Transport(rs,groups,out,p.width,p.gap,p.workers)
      elapsed:=time.Since(start);after:=rs.snapshot()
      if e!=nil||after.Gets-before.Gets!=int64(gets)||after.GetBytes-before.GetBytes!=wire{t.Fatalf("actual request counts mismatch: %v",e)}
      if retained==nil{retained=map[string][]byte{}}
      for _,gg:=range groups{for _,m:=range gg{
       b,e:=os.ReadFile(m.out);if e!=nil{t.Fatal(e)}
       if rep==0&&step==0{retained[m.side.ID]=b
       }else if !bytes.Equal(retained[m.side.ID],b){t.Fatalf("exact pack mismatch %s",m.side.ID)}
      }}
      if e=os.RemoveAll(out);e!=nil{t.Fatal(e)}
      t.Logf("LR632 row %s mode=%q rep=%d gets=%d wire=%d scratch=%d latency_ns=%d",n,p.mode,rep,gets,wire,p.width*int64(p.workers),elapsed.Nanoseconds())
     }
    }
   })
  }
 }
}
