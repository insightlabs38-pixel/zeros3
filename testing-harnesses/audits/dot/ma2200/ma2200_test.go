//go:build linux

package main

import (
 "bytes"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "slices"
 "testing"
 "time"
)

func TestMA2200SignedColdBlockedPlans(t *testing.T) {
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 g1CDCSpecific(t,"layout")
 defer ma2195Mode.Store(0)
 old:=smallObjectSegments
 smallObjectSegments=false
 defer func(){smallObjectSegments=old}()
 r:=newDF22Remote(t)
 dir:=t.TempDir()
 s,e:=OpenStore(dir);mustOK(t,e)
 objs:=map[string][]byte{"a":b5Text(31,3<<20),"b":b5Text(32,1<<20)}
 b5PutAll(t,s,objs)
 s.Close()
 b5Repack(t,dir,repackOptions{BlockLog:14})
 _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
 s=df23Offload(t,dir,r,"")
 defer s.Close()
 defer ma2200Track.Store(false)
 if blocked,_:=b5BlockedLocs(s);len(blocked)==0{t.Fatal("expected actual restartable pack records")}
 srv0,signer:=newTestServerAndSignerFor(t,s)
 srv:=httptest.NewServer(srv0);defer srv.Close()
 rs,e:=remoteStoreFor(s.root);mustOK(t,e)
 read:=func(key string,lo,hi int){
  raw:=objs[key];hdr:=map[string]string{}; status:=http.StatusOK
  if hi!=0{hdr["Range"]=fmt.Sprintf("bytes=%d-%d",lo,hi-1);raw=raw[lo:hi];status=http.StatusPartialContent}
  rsp:=doSignedRequest(t,srv.Client(),srv.URL,signer,http.MethodGet,"/b/"+key,nil,hdr)
  buf,e:=io.ReadAll(rsp.Body);rsp.Body.Close()
  if e!=nil||rsp.StatusCode!=status||!bytes.Equal(buf,raw){t.Fatal("exact signed blocked read",key,lo,hi,e)}
 }

 for _,lane:=range []string{"whole","partial","wide"}{
  var reference []ma2200Interval
  for rep:=range 7 {
   for i:=range 4{
    mode:=(rep+i)%4
    ma2195Mode.Store(int32(mode))
    ma2200Track.Store(false)
    closeRemoteStore(dir)
    df23ResetCachesMem()
    rs,e=remoteStoreFor(s.root);mustOK(t,e)
    ma2200Plan.Lock();ma2200Plan.items=nil;ma2200Plan.Unlock()
    ma2200Track.Store(true)
    stat:=rs.snapshot()
    start:=time.Now()
    for j:=range 4{
     key:=[]string{"a","b"}[j%2]
     lo:=35703+j*6227
     switch lane{case "whole":read(key,0,0)
     case "partial":read(key,lo,lo+4096)
     default:read(key,lo,lo+(607<<10))}
    }
    wall:=time.Since(start)
    ma2200Track.Store(false)
    deadline:=time.Now().Add(2*time.Second)
    for rs.ahead.Load()!=0&&time.Now().Before(deadline){time.Sleep(time.Millisecond)}
    if rs.ahead.Load()!=0{t.Fatal("prefetch did not quiesce")}
    ma2200Plan.Lock()
    got:=slices.Clone(ma2200Plan.items)
    ma2200Plan.Unlock()
    if rep==0&&i==0{reference=got}
    if len(got)==0||!slices.Equal(reference,got){t.Fatal("exact ordered origin plan failed",lane,rep,mode,len(got),len(reference))}
    net:=remoteStatsDelta(rs.snapshot(),stat)
    if net.GetBytes==0{t.Fatal("expected cold remote pages")}
    t.Logf("MA2200 row lane=%s rep=%d mode=%d signed=4 plan_intervals=%d origin_gets=%d origin_bytes=%d wall=%d",lane,rep,mode,len(got),net.Gets,net.GetBytes,wall.Nanoseconds())
   }
  }
 }
}
