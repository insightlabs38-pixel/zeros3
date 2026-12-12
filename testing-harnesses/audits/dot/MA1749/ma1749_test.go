package main

import (
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "runtime"
 "testing"
 "time"
)

func TestMA1749BlockedHeaderPayloadReuse(t *testing.T) {
 g1CDCSpecific(t,"layout")
 df56Writer(t,false)
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 old:=smallObjectSegments
 smallObjectSegments=false
 defer func(){smallObjectSegments=old;ma1749Reuse=0}()
 for _,fixture:=range []string{"b5-text","source-a","source-b"}{
  t.Run(fixture,func(t *testing.T){
   dir:=t.TempDir()
   var body []byte
   if fixture=="b5-text"{body=b5Text(9,8<<20)}else{
    var e error;body,e=os.ReadFile("../tmp/"+fixture);mustOK(t,e)
   }
   s,e:=OpenStore(dir);mustOK(t,e)
   mustOK(t,s.CreateBucket("b"))
   _,e=s.PutObject("b","a",body,"application/octet-stream",nil);mustOK(t,e)
   mustOK(t,s.Close())
   b5Repack(t,dir,repackOptions{BlockLog:15})
   s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
   _,m,e:=s.HeadObject("b","a");mustOK(t,e)
   st:=s.packSnap()
   var pos int64
   var starts []int64
   for _,ref:=range m.Chunks{
    d,e:=decodeHexSHA256(ref.SHA256);mustOK(t,e)
    loc,ok:=st.lookup(d)
    if ok&&isBlockedCodec(loc.codec)&&ref.Length>=64<<10&&len(starts)<12{starts=append(starts,pos)}
    pos+=ref.Length
   }
   if len(starts)<4{t.Fatal("not enough normally packed large restartable chunks")}
   h,signer:=newTestServerAndSignerFor(t,s)
   for _,pattern:=range [][2]int64{{7,4096},{44131,4096},{12386,48<<10}}{
    for pair:=range 5{for step:=range 3{
     var nsec,calls,fileBytes,allocated int64
     arm:=(pair+step)%3;ma1749Reuse=arm
     for _,begin:=range starts{
      off,n:=begin+pattern[0],pattern[1]
      const uri="/b/a"
      q:=httptest.NewRequest(http.MethodGet,uri,nil)
      q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",off,off+n-1))
      signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
      w:=httptest.NewRecorder()
      var ms0,ms1 runtime.MemStats
      a,b:=lr564PackCalls.Load(),lr564PackBytes.Load()
      runtime.ReadMemStats(&ms0);ts:=time.Now()
      h.ServeHTTP(w,q);nsec+=time.Since(ts).Nanoseconds()
      runtime.ReadMemStats(&ms1)
      allocated+=int64(ms1.TotalAlloc-ms0.TotalAlloc)
      fileBytes+=lr564PackBytes.Load()-b;calls+=lr564PackCalls.Load()-a
      if w.Code!=206||!bytes.Equal(w.Body.Bytes(),body[off:off+n]){t.Fatalf("inexact range: %d",w.Code)}
     }
     t.Logf("MA1749 row source=%s off=%d width=%d pair=%d arm=%d ns=%d bytes=%d calls=%d alloc=%d signed=%d",fixture,pattern[0],pattern[1],pair,arm,nsec,fileBytes,calls,allocated,len(starts))
    }}
   }
  })
 }
}
