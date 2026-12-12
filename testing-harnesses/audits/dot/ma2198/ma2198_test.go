//go:build linux

package main

import (
 "bytes"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
)

func TestMA2198SignedBlockedPrefetchPlanning(t *testing.T) {
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 g1CDCSpecific(t,"layout")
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
 // First get touches cold remote pages. Signed whole and partial replays
 // then exercise the same store with its data pages resident.
 cold:=rs.snapshot()
 read("a",0,0);read("b",0,0)
 if coldReads:=remoteStatsDelta(rs.snapshot(),cold);coldReads.GetBytes==0{t.Fatal("cold pages were not exercised")}
 for _,lane:=range []string{"whole","partial","wide"}{
  for rep:=range 3{
   stat:=rs.snapshot()
   start:=time.Now()
   for j:=range 12{
    key:=[]string{"a","b"}[j%2]
    lo:=35703+j*6227
    switch lane{case "whole":read(key,0,0)
    case "partial":read(key,lo,lo+4096)
    default:read(key,lo,lo+(607<<10))}
   }
   net:=remoteStatsDelta(rs.snapshot(),stat)
   if net.GetBytes!=0{t.Fatal("expected resident remote pages",net.GetBytes)}
   t.Logf("MA2198 row lane=%s rep=%d signed=12 origin_bytes=%d wall=%d",lane,rep,net.GetBytes,time.Since(start).Nanoseconds())
  }
 }
}
