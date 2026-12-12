//go:build linux

package main

import (
 "bytes"
 "compress/gzip"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
 "time"
)

func ma2372Clear(){
 c:=&remoteReadIndexes;c.Lock();clear(c.m);c.order=nil;c.used=0;c.Unlock()
 packDicts.Lock();clear(packDicts.m);packDicts.order=nil;packDicts.Unlock()
}
func ma2372Charge(root string)(int,int64){
 c:=&remoteReadIndexes;c.Lock();defer c.Unlock()
 var slots int;var used int64
 for key,r:=range c.m{if strings.HasPrefix(key.path,root+string(os.PathSeparator)){slots++;used+=r.bytes}}
 return slots,used
}
func TestMA2372SignedCrossStoreAdmission(t *testing.T){
 g1CDCSpecific(t,"layout")
 oldSeg,oldCap,oldChunk,oldDisk:=smallObjectSegments,remoteReadIndexCacheBytes,chunkCacheDefaultBytes,remoteDiskCacheBytes
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","")
 smallObjectSegments=false;chunkCacheDefaultBytes=0;remoteDiskCacheBytes=0
 defer func(){smallObjectSegments=oldSeg;remoteReadIndexCacheBytes=oldCap;chunkCacheDefaultBytes=oldChunk;remoteDiskCacheBytes=oldDisk;ma2372Mode.Store(0);ma2372Clear()}()
 creds:=Credentials{AccessKeyID:"AKIAMA2372TESTONLY000",SecretAccessKey:"MA2372SyntheticLoopbackSigningKeyOnly012345"}
 signer:=testSigner{accessKey:creds.AccessKeyID,secretKey:creds.SecretAccessKey,region:"us-east-1"}
 type fixture struct{s *Store; ts *httptest.Server; objs map[string][]byte}
 makeFixture:=func(t *testing.T,name string,shift int)fixture{
  t.Helper()
  f,e:=os.Open(filepath.Join(os.Getenv("LR631_CORPUS"),name));mustOK(t,e)
  gz,e:=gzip.NewReader(f);mustOK(t,e)
  raw,e:=io.ReadAll(io.LimitReader(gz,8<<20));mustOK(t,e);mustOK(t,gz.Close());mustOK(t,f.Close())
  obj:=map[string][]byte{}
  for i:=range 12{lo:=(i*(len(raw)-(440<<10))/12+shift)%(len(raw)-(440<<10));obj[fmt.Sprintf("k%02d",i)]=raw[lo:lo+(440<<10)]}
  r:=newDF22Remote(t)
  dir:=df23Native(t,obj)
  s:=df23Offload(t,dir,r,"")
  t.Cleanup(func(){s.Close()})
  ts:=httptest.NewServer(NewServer(s,creds,"us-east-1"));t.Cleanup(ts.Close)
  return fixture{s,ts,obj}
 }
 for _,name:=range []string{"nginx-1.28.3.tar.gz","zstd-1.5.7.tar.gz"}{
  t.Run(name,func(t *testing.T){
   hot,cold:=makeFixture(t,name,0),makeFixture(t,name,898133)
   c:=&http.Client{Transport:&http.Transport{MaxIdleConnsPerHost:4},Timeout:20*time.Second};defer c.CloseIdleConnections()
   buf:=make([]byte,440<<10)
   sweep:=func(f fixture,whole bool){
    for i:=range 12{
     key:=fmt.Sprintf("k%02d",i)
     times:=8;if whole{times=1}
     for g:=range times{
      want:=f.objs[key]
      q:=mustSignedRequest(t,signer,http.MethodGet,f.ts.URL+"/b/"+key,nil)
      code:=http.StatusOK
      if !whole{lo:=(g*52733+i*12347)%(len(want)-4096);q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",lo,lo+4095));want=want[lo:lo+4096];code=http.StatusPartialContent}
      resp,e:=c.Do(q);mustOK(t,e)
      b:=buf[:len(want)]
      _,e=io.ReadFull(resp.Body,b);mustOK(t,e)
      if _,e=io.ReadFull(resp.Body,buf[:1]);e!=io.EOF{t.Fatal("incorrect signed response tail",e)}
      resp.Body.Close()
      if resp.StatusCode!=code||!bytes.Equal(b,want){t.Fatal("signed response mismatch",name,i,g)}
     }
    }
   }
   // Calibrate against actual charged hot directories under a generous cap.
   ma2372Clear();remoteReadIndexCacheBytes=oldCap
   sweep(hot,false)
   ns,cap:=ma2372Charge(hot.s.root)
   if ns<1||cap<1{t.Fatal("hot short reads did not exercise sidecars")}
   for _,convert:=range []bool{false,true}{
    for rep:=range 5{
     for arm:=range 3{
      mode:=(rep+arm)%3;ma2372Mode.Store(uint32(mode))
      ma2372Clear();remoteReadIndexCacheBytes=cap
      sweep(hot,false)
      initSlots,_:=ma2372Charge(hot.s.root)
      before:=ma2369ParseCalls.Load()
      sweep(cold,true)
      pressure:=ma2369ParseCalls.Load()
      keepSlots,keepBytes:=ma2372Charge(hot.s.root)
      coldSlots,_:=ma2372Charge(cold.s.root)
      if pressure==before{t.Fatal("cold whole pass did not actually need an index")}
      dst:=hot;if convert{dst=cold}
      var a,b runtime.MemStats;runtime.ReadMemStats(&a)
      t0:=df72CPU();sweep(dst,false);cpu:=df72CPU()-t0
      runtime.ReadMemStats(&b)
      t.Logf("MA2372 row file=%s convert=%t rep=%d mode=%d capacity=%d hot_before=%d hot_after=%d kept_bytes=%d cold_after=%d pressure_parses=%d return_parses=%d cpu=%d alloc=%d allocs=%d",name,convert,rep,mode,cap,initSlots,keepSlots,keepBytes,coldSlots,pressure-before,ma2369ParseCalls.Load()-pressure,cpu,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
     }
    }
   }
  })
 }
}
