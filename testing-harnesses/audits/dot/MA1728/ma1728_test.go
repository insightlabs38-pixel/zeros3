package main
import(
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
)
func TestMA1728PackHeaderSizingCodecHoldout(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 oldWin,oldLog:=authPackWindows,ma1727HeaderLog
 authPackWindows=false
 defer func(){authPackWindows,ma1727HeaderLog=oldWin,oldLog}()
 want:=b5Text(43,3<<20)
 for _,enc:=range []uint8{12,13,15,255}{
  t.Run(fmt.Sprint(enc),func(t *testing.T){
   dir:=t.TempDir()
   if enc==255{
    dir=df23Native(t,map[string][]byte{"text":want})
   }else{
    s,e:=OpenStore(dir);mustOK(t,e);b5PutAll(t,s,map[string][]byte{"text":want});mustOK(t,s.Close())
    b5Repack(t,dir,repackOptions{BlockLog:enc})
   }
   s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   code:=packCodecBlocked;if enc==255{code=packCodecNative}
   if df23Codecs(s)[code]==0{t.Fatal("holdout did not write the selected codec")}
   h,signer:=newTestServerAndSignerFor(t,s)
   for _,n:=range []int64{4096,64<<10}{
    for _,guess:=range []int{0,14,15}{
     ma1727HeaderLog=guess
     var calls,stored,tail int64
     for k:=range 24{
      off:=int64(k*19107+34719)*(int64(len(want))-n)/493242
      if off+n>int64(len(want)){t.Fatal("unexpected range fixture")}
      s.purgeReadCaches()
      q:=httptest.NewRequest(http.MethodGet,"/b/text",nil)
      q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",off,off+n-1))
      signTestRequest(t,q,signer,"/b/text","",nil,time.Now(),nil)
      w:=httptest.NewRecorder()
      a,b,c:=lr564PackCalls.Load(),lr564PackBytes.Load(),ma1728TailReads.Load()
      h.ServeHTTP(w,q)
      calls+=lr564PackCalls.Load()-a;stored+=lr564PackBytes.Load()-b;tail+=ma1728TailReads.Load()-c
      if w.Code!=206||!bytes.Equal(w.Body.Bytes(),want[off:off+n]){t.Fatalf("signed byte replay differs for encoding %d: %d",enc,w.Code)}
     }
     if calls==0||stored==0{t.Fatal("holdout did not issue native file reads")}
     t.Logf("MA1728 row encoding=%d guess=%d size=%d calls=%d bytes=%d second_header_reads=%d signed=24",enc,guess,n,calls,stored,tail)
    }
   }
  })
 }
}
