package main
import("bytes";"crypto/md5";"fmt";"net/http";"net/http/httptest";"net/url";"runtime";"slices";"strconv";"syscall";"testing";"time")
func ma1608CPU(t *testing.T)int64{var u syscall.Rusage;mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u));return u.Utime.Nano()+u.Stime.Nano()}
func TestMA1610BoundedPartProbe(t *testing.T){
 defer func(){ma1608Mode=0}()
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
 mustOK(t,s.CreateBucket("b"))
 handler,signer:=newTestServerAndSignerFor(t,s)
 for _,lane:=range []struct{name string; stride,domain,marker,limit int}{
  {"dense-first",1,10000,0,1000},{"dense-tail",1,10000,9000,250},{"dense-tiny-page",1,10000,0,16},
  {"sparse-first",19,10000,0,64},{"sparse-tail",19,10000,9000,16},{"small",113,1600,0,1000},
  {"at-end",1,10000,10000,1000},
 }{
  id,e:=s.CreateMultipartUpload("b","obj","application/octet-stream",nil);mustOK(t,e)
  s.mu.Lock()
  up,e:=s.lookupUploadLocked("b","obj",id);mustOK(t,e)
  for n:=1;n<=lane.domain;n+=lane.stride{
   up.parts[n]=&multipartPart{partNumber:n,size:int64(2000+n),etag:fmt.Sprintf("%x",md5.Sum([]byte(strconv.Itoa(n)))),uploadedAt:time.Unix(1600000000+int64(n),0).UTC()}
  }
  s.mu.Unlock()
  fetch:=func()[]byte{
   params:=url.Values{"uploadId":{id},"part-number-marker":{strconv.Itoa(lane.marker)},"max-parts":{strconv.Itoa(lane.limit)}}
   path,query:="/b/obj",params.Encode()
   q:=httptest.NewRequest(http.MethodGet,path+"?"+query,nil);signTestRequest(t,q,signer,path,query,nil,time.Now(),nil)
   w:=httptest.NewRecorder();handler.ServeHTTP(w,q)
   if w.Code!=http.StatusOK{t.Fatal("signed ListParts failed",lane.name,ma1608Mode,w.Code,w.Body.String())}
   return bytes.Clone(w.Body.Bytes())
  }
  ma1608Mode=0
  wm:=fetch()
  want,e:=s.ListPartsPage("b","obj",id,lane.marker,lane.limit);mustOK(t,e)
  for pair:=range 6{for a:=range 3{
   mode:=(a+pair)%3;ma1608Mode=mode
   if !bytes.Equal(fetch(),wm){t.Fatal("signed XML changed",lane.name,mode)}
   var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0);cpu,st:=ma1608CPU(t),time.Now()
   hits:=ma1610ProbeHits.Load()
   for range 36{
    got,e:=s.ListPartsPage("b","obj",id,lane.marker,lane.limit);mustOK(t,e)
    if !slices.Equal(got.parts,want.parts)||got.truncated!=want.truncated||got.nextPartNumberMarker!=want.nextPartNumberMarker{
     t.Fatal("page or pagination changed",lane.name,mode)
    }
   }
   w,c:=time.Since(st).Nanoseconds(),ma1608CPU(t)-cpu;runtime.ReadMemStats(&m1)
   t.Logf("MA1610 exact lane=%s pair=%d arm=%d total=%d page=%d signed=1 probe_hits=%d cpu_ns=%d wall_ns=%d alloc=%d nalloc=%d",lane.name,pair,mode,len(up.parts),len(want.parts),ma1610ProbeHits.Load()-hits,c,w,m1.TotalAlloc-m0.TotalAlloc,m1.Mallocs-m0.Mallocs)
  }}
 }
}
