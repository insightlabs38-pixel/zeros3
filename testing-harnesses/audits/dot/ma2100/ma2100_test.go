//go:build linux

package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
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

func ma2100CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e := syscall.Getrusage(syscall.RUSAGE_SELF,&r); e!=nil { t.Fatal(e) }
 return r.Stime.Nano()+r.Utime.Nano()
}

func TestMA2100SignedPinBookkeeping(t *testing.T) {
 defer ma2100Mode.Store(0)
 files,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),"nginx-*.tar.gz"))
 if e!=nil || len(files)!=4 {t.Fatal("official nginx corpus")}
 archive,e:=os.ReadFile(files[3])
 if e!=nil {t.Fatal(e)}
 contents:=lr651Tar(t,files[3])
 var names []string
 for name,b:=range contents { if len(b)>=16<<10 {names=append(names,name)} }
 slices.Sort(names)
 var one []byte
 for _,name:=range names {
   sample:=contents[name][:16<<10]
   chunks,e:=chunkData(bytes.NewReader(sample))
   if e!=nil {t.Fatal(e)}
   if len(chunks)==1 {one=sample;break}
 }
 if one==nil {t.Fatal("need a deterministic singleton CDC fixture")}
 for k,fixture:=range [][]byte{one,archive} {
  t.Run(fmt.Sprint(k),func(t *testing.T){
   l := newAuthLab(t)
   l.put("pin", fixture)
   sum,e:=g1Pin(l.s,fixture)
   if e!=nil || sum!=sha256.Sum256(fixture) {t.Fatal("pin",e)}
   rec,e:=l.s.authLoad(sum)
   if e!=nil || rec==nil || rec.Form!=authFormPin || (k==0)!=(len(rec.Pieces)==1){t.Fatal("native pin shape",e)}
   l.verifyOK("exact signed pin fixture")
   service,sig:=newTestServerAndSignerFor(t,l.s)
   server:=httptest.NewServer(service)
   defer server.Close()
   check:=func(i int) {
    start:=(i*4049+97)%(len(fixture)-(4<<10))
    h:=map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",start,start+4095)}
    resp:=doSignedRequest(t,server.Client(),server.URL,sig,http.MethodGet,"/b/pin",nil,h)
    b,e:=io.ReadAll(resp.Body)
    resp.Body.Close()
    if e!=nil || resp.StatusCode!=http.StatusPartialContent || !bytes.Equal(b,fixture[start:start+4096]) {t.Fatal("signed bytes",e)}
   }
   for i:=range 64 {check(i)}
   for rep:=range 8 {
    for arm:=range 4 {
     mode:=(arm+rep)%4
     ma2100Mode.Store(int32(mode))
     rd:=l.s.openObjectReader(l.man("pin"),byteRange{97,4192})
     pr,ok:=rd.(*primedReader)
     if !ok {rd.close(); t.Fatal("no primed authority reader")}
     ar,ok:=pr.rd.(*authObjReader)
     if !ok {rd.close(); t.Fatal("no native pin reader")}
     pin,ok:=ar.body.(*authPinBody)
     if !ok || pin.q==nil {rd.close(); t.Fatal("no piece sequence")}
     if (len(pin.q.offs)==0)!=(k==0 && mode&1!=0) {rd.close(); t.Fatal("wrong offset state")}
     if (ar.ctx.pf==nil)!=(mode&2!=0) {rd.close(); t.Fatal("warm requests should need zero worker slots")}
     rd.close()
     runtime.GC()
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     hits:=l.s.ccache.stats().Hits
     start,c:=time.Now(),ma2100CPU(t)
     for i:=range 64 {check(i)}
     cpu,ns:=ma2100CPU(t)-c,time.Since(start).Nanoseconds()
     hits=l.s.ccache.stats().Hits-hits
     runtime.ReadMemStats(&b)
     if hits<64 {t.Fatal("not using warm native chunk cache",hits)}
     t.Logf("MA2100 row fixture=%d pieces=%d rep=%d mode=%d signed=64 cache_hits=%d bytes=%d allocs=%d cpu=%d wall=%d",k,len(rec.Pieces),rep,mode,hits,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,cpu,ns)
    }
   }
  })
 }
}
