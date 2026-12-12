package main

import (
 "bytes"
 "fmt"
 "io"
 "maps"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)

func ma2003CPU()time.Duration{var r syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)};return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
func TestMA2003SignedWarmStockStockCalibration(t *testing.T){
 rem:=newDF22Remote(t)
 dir,want:=df38Setup(t,rem,"signed-index-latency",12,0)
 s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
 defer s.Close()
 front,signer:=newTestServerAndSignerFor(t,s)
 ts:=httptest.NewServer(front);defer ts.Close()
 rs,e:=remoteStoreFor(dir);if e!=nil{t.Fatal(e)}
 keys:=slices.Sorted(maps.Keys(want))
 type template struct{body *remoteBody; data []byte; dst string}
 var src []template
 for _,p:=range s.packSnap().packs{
  b:=remoteBodyAt(p.path);if b==nil||b.side.ReadIndexBytes<=0{continue}
  f,e:=os.Open(p.path);if e!=nil{t.Fatal(e)}
  bs:=make([]byte,packHeaderSize+b.side.ReadIndexBytes)
  _,e=f.ReadAt(bs,0);f.Close();if e!=nil{t.Fatal(e)}
  src=append(src,template{body:b,data:bs})
 }
 if len(src)<2{t.Fatal("ordinary offloaded index fixtures required",len(src))}
 temp:=t.TempDir()
 alias:=make([]template,4096)
 for i:=range alias{
  x:=src[i%len(src)];x.dst=filepath.Join(temp,fmt.Sprintf("valid-stub-%06d",i))
  if e:=os.WriteFile(x.dst,x.data,0600);e!=nil{t.Fatal(e)}
  alias[i]=x
 }
 one:=func(t *testing.T,p int){
  k:=keys[p%len(keys)]
  b:=want[k]
  off:=4096+(p%13)*4096
  hdr:=map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",off,off+4095)}
  // Keep the backend page cache warm; prevent reuse of entire decoded
  // chunk bodies from hiding the per-GET index lookup under test.
  s.ccache.purge()
  resp:=doSignedRequest(t,ts.Client(),ts.URL,signer,http.MethodGet,"/b/"+k,nil,hdr)
  body,e:=io.ReadAll(resp.Body);resp.Body.Close()
  if e!=nil||resp.StatusCode!=http.StatusPartialContent||!bytes.Equal(body,b[off:off+4096]){t.Fatalf("signed parity %d %v",resp.StatusCode,e)}
 }
 for _,n:=range []int{32,4096}{
  for r:=range 8{for k:=range 2{
   next:=(r+k)%2!=0
   c:=&remoteReadIndexes
   c.Lock();c.m,c.order,c.used=map[remoteReadIndexKey]*remoteReadIndex{},nil,0;c.Unlock()
   ma2001IndexChoice.Store(nil)
   for _,x:=range alias[:n]{if x.body.readIndex(x.dst)==nil{t.Fatal("real index alias failed")}}
   for p:=range 156{one(t,p)}
   before:=rs.snapshot();idx:=ma2001IndexDemand.Load()
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a)
   start:=time.Now();cpu:=ma2003CPU()
   for p:=range 312{one(t,p)}
   ns,proc:=time.Since(start).Nanoseconds(),(ma2003CPU()-cpu).Nanoseconds()
   runtime.ReadMemStats(&b)
   after:=rs.snapshot();calls:=ma2001IndexDemand.Load()-idx
   if calls<=0{t.Fatal("public range path did not use cached index")}
   t.Logf("MA2003 row aliases=%d rep=%d next=%t exact=312 index_calls=%d backend_gets=%d backend_wire=%d wall_ns=%d cpu_ns=%d gc=%d alloc=%d",n,r,next,calls,after.Gets-before.Gets,after.GetBytes-before.GetBytes,ns,proc,b.NumGC-a.NumGC,b.TotalAlloc-a.TotalAlloc)
  }}
 }
 ma2001IndexChoice.Store(nil)
}
