//go:build linux

package main

import (
 "bytes"
 "io"
 "net/http"
 "net/http/httptest"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)

func ma2191CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}

func TestMA2191RemoteLRUThroughSignedReads(t *testing.T) {
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
 defer ma2189Mode.Store(0)
 c:=&remoteReadIndexes
 clearIndexes:=func(){c.Lock();c.m,c.order,c.used=map[remoteReadIndexKey]*remoteReadIndex{},nil,0;c.Unlock()}
 defer clearIndexes()
 r:=newDF22Remote(t)
 dir,bodies:=df22Store(t,24,1_100_000)
 s:=df23Offload(t,dir,r,"")
 defer s.Close()
 svc,signer:=newTestServerAndSignerFor(t,s)
 srv:=httptest.NewServer(svc)
 defer srv.Close()
 rs,e:=remoteStoreFor(s.root);mustOK(t,e)
 all:=s.packSnap().packs
 var paths []string
 for _,p:=range all {b:=remoteBodyAt(p.path);if b!=nil&&b.side.ReadIndexBytes>0{paths=append(paths,p.path)}}
 slices.Sort(paths)
 if len(paths)<8 {t.Fatal("multiple actual indexed remote packs",len(paths))}
 var keys []string
 for k:=range bodies{keys=append(keys,k)}
 slices.Sort(keys)
 if len(keys)<4 {t.Fatal("varied exact signed bodies")}
 read:=func(k string){
   const off=8097
   res:=doSignedRequest(t,srv.Client(),srv.URL,signer,http.MethodGet,"/b/"+k,nil,map[string]string{"Range":"bytes=8097-12192"})
   v,e:=io.ReadAll(res.Body);res.Body.Close()
   if e!=nil||res.StatusCode!=http.StatusPartialContent||!bytes.Equal(v,bodies[k][off:off+4096]){t.Fatal("exact signed remote",k,e)}
 }
 for _,k:=range keys {read(k)}
 for _,shape:=range []string{"single","alternating","varied"}{
  for rep:=range 5{
   for arm:=range 3{
    mode:=(rep+arm)%3
    ma2189Mode.Store(int32(mode))
    clearIndexes()
    for _,p:=range paths{b:=remoteBodyAt(p);if b==nil||b.readIndex(p)==nil{t.Fatal("verified native index",p)}}
    switch shape{case "single":read(keys[0]);case "alternating":read(keys[0]);read(keys[1]);default:for _,k:=range keys{read(k)}}
    ma2191MRU.Store(0);ma2191Near.Store(0);ma2191Other.Store(0)
    before:=rs.snapshot()
    runtime.GC()
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a)
    ts,c0:=time.Now(),ma2191CPU(t)
    const count=128
    for i:=range count{
      switch shape {
      case "single":read(keys[0])
      case "alternating":read(keys[i%2])
      default:read(keys[(i*5+i/5)%len(keys)])
      }
    }
    wall,cpu:=time.Since(ts).Nanoseconds(),ma2191CPU(t)-c0
    runtime.ReadMemStats(&b)
    rr:=remoteStatsDelta(rs.snapshot(),before)
    if rr.GetBytes!=0{t.Fatal("all requested pages already warm",rr.GetBytes)}
    last,near,other:=ma2191MRU.Load(),ma2191Near.Load(),ma2191Other.Load()
    if last+near+other==0{t.Fatal("actual native index-cache lookup")}
    t.Logf("MA2191 row shape=%s packs=%d rep=%d mode=%d signed=%d mru=%d near=%d other=%d get_bytes=%d alloc=%d cpu=%d wall=%d",shape,len(paths),rep,mode,count,last,near,other,rr.GetBytes,b.TotalAlloc-a.TotalAlloc,cpu,wall)
   }
  }
 }
}
