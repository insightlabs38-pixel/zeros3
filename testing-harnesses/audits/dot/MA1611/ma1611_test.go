package main
import("bytes";"fmt";"net/http";"net/http/httptest";"net/url";"runtime";"slices";"strconv";"syscall";"testing";"time")
func ma1609CPU(t *testing.T)int64{var u syscall.Rusage;mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u));return u.Utime.Nano()+u.Stime.Nano()}
func TestMA1611GroupedUploadWindow(t *testing.T){
 defer func(){ma1609Mode=0}()
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
 mustOK(t,s.CreateBucket("b"));mustOK(t,s.CreateBucket("c"))
 now:=time.Unix(1600000000,0).UTC()
 id:=func(i int)string{return fmt.Sprintf("01850000-0000-7000-8000-%012x",i)}
 key:=func(i int)string{if i%13==0{return fmt.Sprintf("all-%05d",i/13)};return fmt.Sprintf("group-%03d/item-%03d",i/200,i%200/3)}
 s.mu.Lock()
 for i:=1;i<=22000;i++{
  b:="b";if i%7==0{b="c"}
  u:=id(i)
  s.uploads[u]=&multipartUpload{bucket:b,key:key(i),uploadID:u,createdAt:now.Add(time.Duration(i)*time.Second),parts:map[int]*multipartPart{}}
 }
 s.mu.Unlock()
 handler,signer:=newTestServerAndSignerFor(t,s)
 for _,lane:=range []struct{name,prefix,delim,keyMark,idMark string; lim int}{
  {"full-first","","","","",1000},
  {"flat-late","","",key(20551),"",500},
  {"duplicate-key","","",key(18755),id(18755),35},
  {"groups-first","","/","","",18},
  {"groups-late","group-","/",key(20002),id(20002),4},
  {"prefix-late","group-08","",key(17178),id(17178),100},
  {"subset-delim-mid","group-0","/",key(16002),id(16002),21},
  {"zero","","","","",0},
 }{
  get:=func()[]byte{
   p:=url.Values{"uploads":{""},"max-uploads":{strconv.Itoa(lane.lim)}}
   for k,v:=range map[string]string{"prefix":lane.prefix,"delimiter":lane.delim,"key-marker":lane.keyMark,"upload-id-marker":lane.idMark}{if v!=""{p.Set(k,v)}}
   q:=p.Encode()
   r:=httptest.NewRequest(http.MethodGet,"/b?"+q,nil);signTestRequest(t,r,signer,"/b",q,nil,time.Now(),nil)
   w:=httptest.NewRecorder();handler.ServeHTTP(w,r)
   if w.Code!=http.StatusOK{t.Fatal("signed listing failed",lane.name,ma1609Mode,w.Code,w.Body.String())}
   return bytes.Clone(w.Body.Bytes())
  }
  call:=func()listMultipartUploadsPage{
   x,e:=s.ListMultipartUploads("b",lane.prefix,lane.delim,lane.keyMark,lane.idMark,lane.lim);mustOK(t,e);return x
  }
  ma1609Mode=0
  gotXML,want:=get(),call()
  for pair:=range 5{for a:=range 4{
   mode:=[]int{0,3,4,7}[(pair+a)%4];ma1609Mode=mode
   if !bytes.Equal(get(),gotXML){t.Fatal("signed upload page changed",lane.name,mode)}
   var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0)
   cpu,st:=ma1609CPU(t),time.Now()
   for range 10{
    p:=call()
    if !slices.Equal(want.uploads,p.uploads)||!slices.Equal(want.commonPrefixes,p.commonPrefixes)||want.truncated!=p.truncated||want.nextKeyMarker!=p.nextKeyMarker||want.nextUploadIDMarker!=p.nextUploadIDMarker{
     t.Fatal("upload page changed",lane.name,mode)
    }
   }
   w,c:=time.Since(st).Nanoseconds(),ma1609CPU(t)-cpu;runtime.ReadMemStats(&m1)
   t.Logf("MA1611 exact lane=%s pair=%d arm=%d page=%d signed=1 alloc=%d nalloc=%d cpu_ns=%d wall_ns=%d",lane.name,pair,mode,len(want.uploads)+len(want.commonPrefixes),m1.TotalAlloc-m0.TotalAlloc,m1.Mallocs-m0.Mallocs,c,w)
  }}
 }
}
