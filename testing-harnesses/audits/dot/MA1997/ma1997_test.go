package main

import (
 "fmt"
 "math/rand/v2"
 "os"
 "path/filepath"
 "runtime"
 "syscall"
 "testing"
 "time"
)
func ma1997CPU()time.Duration{var r syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)};return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
func TestMA1997ParsedRemoteIndexCacheReplay(t *testing.T){
 remote:=newDF22Remote(t)
 dir,_:=df38Setup(t,remote,"valid-index-replay",12,0)
 s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
 defer s.Close()
 type alias struct{body *remoteBody; source []byte; path string}
 var samples []alias
 for _,p:=range s.packSnap().packs{
  b:=remoteBodyAt(p.path);if b==nil||b.side.ReadIndexBytes<=0{continue}
  f,e:=os.Open(p.path);if e!=nil{t.Fatal(e)}
  snapshot:=make([]byte,packHeaderSize+b.side.ReadIndexBytes)
  _,e=f.ReadAt(snapshot,0);f.Close();if e!=nil{t.Fatal(e)}
  samples=append(samples,alias{b,snapshot,p.path})
 }
 if len(samples)<2{t.Fatal("valid stubs with read indexes required",len(samples))}
 // Aliases retain real verified blob geometry under distinct path keys.
 out:=t.TempDir()
 const maxN=4096
 v:=make([]alias,maxN)
 for i:=range v{
  item:=samples[i%len(samples)]
  item.path=filepath.Join(out,fmt.Sprintf("stub-%05d",i))
  if e:=os.WriteFile(item.path,item.source,0600);e!=nil{t.Fatal(e)}
  v[i]=item
 }
 for _,n:=range []int{32,512,4096}{
  trace:=make([]int,32768)
  rng:=rand.New(rand.NewPCG(uint64(n),758113))
  for i:=range trace{if i%3==0{trace[i]=rng.IntN(n)}else{trace[i]=i%max(1,n/8)}}
  for rep:=range 4{for step:=range 2{
   next:=(rep+step)%2!=0
   remoteReadIndexes.Lock()
   remoteReadIndexes.m,remoteReadIndexes.order,remoteReadIndexes.used=map[remoteReadIndexKey]*remoteReadIndex{},nil,0
   remoteReadIndexes.Unlock()
   candidate:=&ma1997IndexCache{}
   get:=func(a alias)*remoteReadIndex{
    if next{return a.body.ma1997ReadIndex(a.path,candidate)}
    return a.body.readIndex(a.path)
   }
   expected:=make([]*remoteReadIndex,n)
   var retained int64
   for i,a:=range v[:n]{
    idx:=get(a);if idx==nil||len(idx.entries)==0{t.Fatal("a copied ordinary index failed verified parsing",i)}
    expected[i]=idx;retained+=idx.bytes
   }
   if retained>remoteReadIndexCacheBytes{
    t.Fatalf("warm valid cache fixture exceeds byte budget %d > %d",retained,remoteReadIndexCacheBytes)
   }
   runtime.GC()
   var a,b runtime.MemStats;runtime.ReadMemStats(&a);c:=ma1997CPU()
   var sum int64
   for _,i:=range trace{
    ri:=get(v[i])
    if ri!=expected[i]{t.Fatal("expected exact already parsed index identity")}
    sum+=int64(ri.entries[0].off)
   }
   cpu:=ma1997CPU()-c;runtime.ReadMemStats(&b)
   t.Logf("MA1997 row n=%d rep=%d next=%t touches=%d parsed_bytes=%d cpu_ns=%d alloc=%d member_proof=%d",n,rep,next,len(trace),retained,cpu.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,sum)
  }}
 }
}
