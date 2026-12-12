package main

import (
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
)

func TestMA1741UncacheableBlockedRanges(t *testing.T) {
 g1CDCSpecific(t,"layout")
 df56Writer(t,false)
 old:=smallObjectSegments
 smallObjectSegments=false
 defer func(){smallObjectSegments=old;ma1741Guard=false}()
 dir:=t.TempDir()
 s,e:=OpenStore(dir);mustOK(t,e)
 mustOK(t,s.CreateBucket("b"))
 data:=b5Text(9,8<<20)
 _,e=s.PutObject("b","a",data,"application/octet-stream",nil);mustOK(t,e)
 mustOK(t,s.Close())
 b5Repack(t,dir,repackOptions{BlockLog:15})
 for _,mib:=range []int{1,8}{
  t.Run(fmt.Sprint(mib),func(t *testing.T){
   t.Setenv("ZEROS3_CHUNK_CACHE_MIB",fmt.Sprint(mib))
   s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   _,m,e:=s.HeadObject("b","a");mustOK(t,e)
   st:=s.packSnap()
   var start int64
   var offsets []int64
   for _,c:=range m.Chunks{
    d,e:=decodeHexSHA256(c.SHA256);mustOK(t,e)
    loc,ok:=st.lookup(d)
    if ok&&isBlockedCodec(loc.codec)&&c.Length>(1<<20)/chunkCacheShards-128&&c.Length<=(8<<20)/chunkCacheShards-128&&len(offsets)<12{
     offsets=append(offsets,start+12288)
    }
    start+=c.Length
   }
   if len(offsets)<4{t.Fatalf("native fixture blocked lengths did not exercise both fit cases: %d",len(offsets))}
   h,signer:=newTestServerAndSignerFor(t,s)
   for pair:=0;pair<7;pair++{for step:=0;step<2;step++{
    s.purgeReadCaches();arm:=(pair+step)%2;ma1741Guard=arm==1
    for burst:=0;burst<4;burst++{
     var nsec,called,stored int64
     for _,off:=range offsets{
      const uri="/b/a"
      q:=httptest.NewRequest(http.MethodGet,uri,nil)
      q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",off,off+4095))
      signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
      w:=httptest.NewRecorder()
      a,b:=lr564PackCalls.Load(),lr564PackBytes.Load()
      at:=time.Now();h.ServeHTTP(w,q);nsec+=time.Since(at).Nanoseconds()
      called+=lr564PackCalls.Load()-a;stored+=lr564PackBytes.Load()-b
      if w.Code!=206||!bytes.Equal(w.Body.Bytes(),data[off:off+4096]){t.Fatalf("status=%d, offset=%d",w.Code,off)}
     }
     if mib==8&&burst==3&&stored!=0{t.Fatalf("roomy-cache control did not become warm: %d",stored)}
     t.Logf("MA1741 row mib=%d pair=%d arm=%d burst=%d ns=%d calls=%d bytes=%d signed=%d",mib,pair,arm,burst,nsec,called,stored,len(offsets))
    }
   }}
  })
 }
}
