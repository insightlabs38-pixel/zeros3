package main

import (
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "slices"
 "testing"
 "time"
)

func TestMA1547RemotePageGranularity(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 old:=remotePageBytes
 t.Cleanup(func(){remotePageBytes=old})
 origin:=newDF22Remote(t)
 nativeBodies:=map[string][]byte{"source-release":b5Text(15471,4<<20),"manpages":b5Text(15477,3<<20)}
 native:=df23Native(t,nativeBodies)
 raw,rawBodies:=df22Store(t,8,1_200_000)
 for _,x:=range []struct{name,dir string; bodies map[string][]byte}{
  {"native",native,nativeBodies},{"raw",raw,rawBodies},
 }{
  t.Run(x.name,func(t *testing.T){
   remotePageBytes=old
   st:=df23Offload(t,x.dir,origin,"")
   hasIndexedPack:=false
   for _,p:=range st.packSnap().packs {
    if b:=remoteBodyAt(p.path);b!=nil&&b.side.ReadIndexBytes>0{hasIndexedPack=true}
   }
   if !hasIndexedPack{t.Fatal("fixture did not produce authenticated remote read index")}
   mustOK(t,st.Close())
   keys:=slices.Sorted(func(y func(string)bool){for k:=range x.bodies{if !y(k){return}}})
   for _,width:=range []int64{8<<10,16<<10,32<<10}{
    for _,typ:=range []struct{name string; n int; stride int}{
     {"scattered-4k",4096,60017},{"adjacent-64k",65536,65536},
    }{
     closeRemoteStore(x.dir)
     remotePageBytes=width
     s,e:=OpenStore(x.dir);mustOK(t,e)
     r,e:=remoteStoreFor(x.dir);mustOK(t,e)
     h,signer:=newTestServerAndSignerFor(t,s)
     rs:=make([]*http.Request,96);want:=make([][]byte,len(rs))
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
      st:=time.Now()
      for i,q:=range rs{
       dst:=httptest.NewRecorder();h.ServeHTTP(dst,q)
       if dst.Code!=http.StatusPartialContent||!bytes.Equal(dst.Body.Bytes(),want[i]){t.Fatal("signed body differs",width,typ.name,pass,i,dst.Code)}
      }
      wall:=time.Since(st)
      wait:=time.Now().Add(5*time.Second)
      for r.ahead.Load()!=0&&time.Now().Before(wait){time.Sleep(time.Millisecond)}
      if r.ahead.Load()!=0{t.Fatal("prefetch must finish before page width changes")}
      delta:=remoteStatsDelta(r.snapshot(),before)
      if pass==0&&delta.Gets==0{t.Fatal("cold lane did not query remote")}
      t.Logf("MA1547 exact fixture=%s trace=%s page=%d pass=%d signed=%d get_calls=%d get_bytes=%d cache_bytes=%d wall_ns=%d",
       x.name,typ.name,width,pass,len(rs),delta.Gets,delta.GetBytes,delta.CacheBytes,wall.Nanoseconds())
     }
     mustOK(t,s.Close())
    }
   }
  })
 }
}
