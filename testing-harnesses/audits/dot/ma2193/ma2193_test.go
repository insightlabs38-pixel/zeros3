//go:build linux

package main

import (
 "bytes"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)
func ma2193CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil {t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}
func ma2193ResetIndexes(){
 c:=&remoteReadIndexes
 c.Lock()
 c.m,c.order,c.used=map[remoteReadIndexKey]*remoteReadIndex{},nil,0
 c.Unlock()
}
func TestMA2193SignedRemoteCompactIndexHoldout(t *testing.T){
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
 
 defer ma2193ResetIndexes()
 r:=newDF22Remote(t)
 dir,bodies:=df22Store(t,10,1_450_000)
 s:=df23Offload(t,dir,r,"")
 defer s.Close()
 svc,signer:=newTestServerAndSignerFor(t,s)
 srv:=httptest.NewServer(svc)
 defer srv.Close()
 rs,e:=remoteStoreFor(s.root);mustOK(t,e)
 var keys []string
 for k:=range bodies{keys=append(keys,k)}
 slices.Sort(keys)
 type trial struct{key string; off int}
 var reads []trial
 for j:=range 7{for i,k:=range keys{
   off:=65536+15437*j+8129*i
   reads=append(reads,trial{k,off})
 }}
 readOne:=func(r trial){
   h:=map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",r.off,r.off+4095)}
   rsp:=doSignedRequest(t,srv.Client(),srv.URL,signer,http.MethodGet,"/b/"+r.key,nil,h)
   payload,e:=io.ReadAll(rsp.Body);rsp.Body.Close()
   if e!=nil||rsp.StatusCode!=http.StatusPartialContent||!bytes.Equal(payload,bodies[r.key][r.off:r.off+4096]) {t.Fatal("exact signed remote response",r.key,r.off,e)}
 }
 for _,r:=range reads{readOne(r)}
 for _,perRead:=range []bool{false,true}{
  for rep:=range 3{
    ma2193ResetIndexes()
    if !perRead {for _,r:=range reads{readOne(r)}}
    runtime.GC()
    prior:=rs.snapshot()
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a)
    ts,c0:=time.Now(),ma2193CPU(t)
    for _,r:=range reads{
     if perRead {ma2193ResetIndexes()}
     readOne(r)
    }
    wall,cpu:=time.Since(ts).Nanoseconds(),ma2193CPU(t)-c0
    runtime.ReadMemStats(&b)
    fetched:=remoteStatsDelta(rs.snapshot(),prior).GetBytes
    count,raw:=0,0
    remoteReadIndexes.Lock()
    for _,ri:=range remoteReadIndexes.m{
      count++
      if ri.raw!=nil{raw++}
    }
    remoteReadIndexes.Unlock()
    if count==0 || raw!=count {t.Fatal("actual compact read-index path",count,raw)}
    if fetched!=0{t.Fatal("remote pages were not held for the warm replay",fetched)}
    t.Logf("MA2193 row index_reload=%t rep=%d signed=%d indexes=%d compact=%d remote_bytes=%d alloc=%d cpu=%d wall=%d",perRead,rep,len(reads),count,raw,fetched,b.TotalAlloc-a.TotalAlloc,cpu,wall)
  }
 }
}
