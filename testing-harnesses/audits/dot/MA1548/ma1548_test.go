package main

import (
 "bytes"
 "compress/gzip"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "fmt"
 "net/http"
 "net/http/httptest"
 "slices"
 "testing"
 "time"
)

func TestMA1548RemotePageHoldout(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 old:=remotePageBytes
 t.Cleanup(func(){remotePageBytes=old})
 origin:=newDF22Remote(t)
 root:=os.Getenv("MA1548_WORKSPACE")
 inflate:=func(name string)[]byte{
  f,e:=os.Open(filepath.Join(root,name));mustOK(t,e);defer f.Close()
  r,e:=gzip.NewReader(f);mustOK(t,e);defer r.Close()
  out,e:=io.ReadAll(r);mustOK(t,e)
  return out
 }
 read:=func(name string)[]byte{b,e:=os.ReadFile(filepath.Join(root,name));mustOK(t,e);return b}
 nativeBodies:=map[string][]byte{"nginx":inflate("lr430/inputs/nginx-1.28.0.tar.gz"),"jq":inflate("lr442/inputs/jq-1.8.1.tar.gz")}
 native:=df23Native(t,nativeBodies)
 rawBodies:=map[string][]byte{"git":read("ma1510/corpus/git-2.51.3.tar.xz"),"ffmpeg":read("ma1510/corpus/ffmpeg-7.1.6.tar.xz")}
 raw:=df23Native(t,rawBodies)
 for _,x:=range []struct{name,dir string; bodies map[string][]byte}{
  {"native",native,nativeBodies},{"raw",raw,rawBodies},
 }{
  t.Run(x.name,func(t *testing.T){
   remotePageBytes=old
   st:=df23Offload(t,x.dir,origin,"")
   hasIndexedPack:=false
   kinds:=map[uint8]int{}
   for _,p:=range st.packSnap().packs {
    if b:=remoteBodyAt(p.path);b!=nil&&b.side.ReadIndexBytes>0{
     if read:=b.readIndex(p.path);read!=nil{
      hasIndexedPack=true
      for _,e:=range read.entries{kinds[e.kind]++}
     }
    }
   }
   if !hasIndexedPack||x.name=="native"&&kinds[remoteReadTable]==0||x.name=="raw"&&kinds[remoteReadRaw]==0 {
    t.Fatal("fixture did not hit expected remote read-index kind",x.name,kinds)
   }
   t.Logf("MA1548 index fixture=%s kinds=%v",x.name,kinds)
   mustOK(t,st.Close())
   keys:=slices.Sorted(func(y func(string)bool){for k:=range x.bodies{if !y(k){return}}})
   for pair:=range 3{for mode:=range 2{
    width:=int64(16<<10);if (mode+pair)%2!=0{width=8<<10}
    for _,typ:=range []struct{name string; n int; stride int}{
     {"scattered-4k",4096,60017},{"adjacent-64k",65536,65536},
    }{
     closeRemoteStore(x.dir)
     remotePageBytes=width
     s,e:=OpenStore(x.dir);mustOK(t,e)
     r,e:=remoteStoreFor(x.dir);mustOK(t,e)
     h,signer:=newTestServerAndSignerFor(t,s)
     rs:=make([]*http.Request,64);want:=make([][]byte,len(rs))
     for i:=range rs{
      k:=keys[i%len(keys)];data:=x.bodies[k]
      off:=(i*typ.stride+13)%(len(data)-typ.n)
      uri:="/b/"+k
      req:=httptest.NewRequest(http.MethodGet,uri,nil)
      req.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",off,off+typ.n-1))
      signTestRequest(t,req,signer,uri,"",nil,time.Now(),nil)
      rs[i],want[i]=req,data[off:off+typ.n]
     }
     for pass:=range 2{
      before:=r.snapshot()
      var mem0,mem1 runtime.MemStats
      runtime.ReadMemStats(&mem0)
      st:=time.Now()
      for i,q:=range rs{
       dst:=httptest.NewRecorder();h.ServeHTTP(dst,q)
       if dst.Code!=http.StatusPartialContent||!bytes.Equal(dst.Body.Bytes(),want[i]){t.Fatal("signed body differs",width,typ.name,pass,i,dst.Code)}
      }
      wall:=time.Since(st)
      runtime.ReadMemStats(&mem1)
      wait:=time.Now().Add(5*time.Second)
      for r.ahead.Load()!=0&&time.Now().Before(wait){time.Sleep(time.Millisecond)}
      if r.ahead.Load()!=0{t.Fatal("prefetch must finish before page width changes")}
      delta:=remoteStatsDelta(r.snapshot(),before)
      if pass==0&&delta.Gets==0{t.Fatal("cold lane did not query remote")}
      t.Logf("MA1548 exact fixture=%s trace=%s pair=%d page=%d pass=%d signed=%d get_calls=%d get_bytes=%d cache_bytes=%d wall_ns=%d alloc_bytes=%d",
       x.name,typ.name,pair,width,pass,len(rs),delta.Gets,delta.GetBytes,delta.CacheBytes,wall.Nanoseconds(),mem1.TotalAlloc-mem0.TotalAlloc)
     }
     mustOK(t,s.Close())
    }
   }}
  })
 }
}
