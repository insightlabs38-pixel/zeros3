//go:build linux

package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "runtime"
 "slices"
 "testing"
 "time"
)

func TestMA2107ProjectionCuts(t *testing.T) {
 defer ma2107Reuse.Store(false)
 // An ordinary bounded Zstandard frame with a genuine checksum and
 // intentionally large declared window, using mixed source bytes.
 raw:=df6RawFrame(b5Text(7309,117<<10),120,true)
 for _,span:=range []int64{4<<10,32<<10} {
   t.Run(fmt.Sprint(span),func(t *testing.T){
     var first []authPiece
     var basis [32]byte
     var cuts [2]int64
     for rep:=0;rep<5;rep++ {
      for arm:=0;arm<2;arm++ {
       use:=(arm+rep)%2==1
       t.Run(fmt.Sprintf("rep=%d/reuse=%v",rep,use),func(t *testing.T){
        l:=newAuthLab(t)
        l.put("target",raw)
        mustOK(t,l.s.ensureFeature(agFeature))
        ma2107Reuse.Store(use)
        ma2107Cuts.Store(0)
        runtime.GC()
        var a,b runtime.MemStats
        runtime.ReadMemStats(&a)
        start:=time.Now()
        out,e:=l.s.publishZstdWindowProjection(t.Context(),l.man("target"),raw,0,span,false)
        ns:=time.Since(start).Nanoseconds()
        mustOK(t,e)
        runtime.ReadMemStats(&b)
        count:=ma2107Cuts.Load()
        cuts[(arm+rep)%2]=count
        record:=mustLoad(t,l.s,sha256.Sum256(raw))
        if record.Form!=authFormDelta || len(record.Bases)!=1 || record.Bases[0].SHA!=sha256.Sum256(out.wire){t.Fatal("exact representation route")}
        if first==nil {first=slices.Clone(record.Pieces);basis=record.Bases[0].SHA}
        if !slices.Equal(first,record.Pieces)||basis!=record.Bases[0].SHA{t.Fatal("changed exact cut roster or basis")}
        l.close()
        l.open()
        l.verifyOK("reopened projection")
        if !bytes.Equal(l.want["target"],raw) {t.Fatal("fixture bytes")}
        l.exact("exact projection")
        service,sig:=newTestServerAndSignerFor(t,l.s)
        server:=httptest.NewServer(service)
        defer server.Close()
        for _,off:=range []int{0,8191,len(raw)-4096} {
          h:=map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",off,off+4095)}
          resp:=doSignedRequest(t,server.Client(),server.URL,sig,http.MethodGet,"/b/target",nil,h)
          data,e:=io.ReadAll(resp.Body)
          resp.Body.Close()
          if e!=nil||resp.StatusCode!=http.StatusPartialContent||!bytes.Equal(data,raw[off:off+4096]) {t.Fatal("signed exact projection",e)}
        }
        t.Logf("MA2107 row span=%d rep=%d mode=%t cuts=%d record_pieces=%d alloc=%d wall=%d",span,rep,use,count,len(first),b.TotalAlloc-a.TotalAlloc,ns)
       })
      }
      if cuts[1]+1!=cuts[0] {t.Fatalf("want one avoided exact cut call, got %v",cuts)}
     }
   })
 }
}

func TestMA2107NumericCuts(t *testing.T) {
 defer ma2107Reuse.Store(false)
 var cuts [2]int64
 for idx:=0;idx<2;idx++ {
  t.Run(fmt.Sprint(idx),func(t *testing.T){
   ma2107Reuse.Store(idx==1)
   ma2107Cuts.Store(0)
   TestDF7DetachedNumericPublication(t)
   cuts[idx]=ma2107Cuts.Load()
  })
 }
 if cuts[0]-cuts[1]!=2 {t.Fatalf("expected two avoided cut lists, got %v",cuts)}
 t.Logf("MA2107 numeric cuts stock=%d candidate=%d",cuts[0],cuts[1])
}
