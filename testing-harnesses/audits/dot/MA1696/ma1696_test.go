package main

import(
 "bytes"
 "fmt"
 "maps"
 "net/http"
 "net/http/httptest"
 "runtime"
 "syscall"
 "testing"
 "time"
)
func ma1696CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestMA1696SparseMemoSortScratch(t *testing.T){
 defer func(){ma1696Sparse=false}()
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 s,e:=openStoreWith(t.TempDir(),true,true,true);mustOK(t,e);defer s.Close()
 mustOK(t,s.CreateBucket("b"))
 const n=8192
 body:=[]byte("stable active mark object")
 for i:=range n{
  _,e=s.PutObject("b",fmt.Sprintf("item-%05d",i),body,"application/octet-stream",nil);mustOK(t,e)
 }
 s.sealSegments();mustOK(t,s.nsConsolidate(true))
 s.maintMu.Lock();defer s.maintMu.Unlock()
 capture:=func()(*maintMark,func()) {
  ep,e:=s.maintBegin();mustOK(t,e)
  jEnd,_:=s.journalEnd()
  mans,parts,e:=s.journalRoots(ep.jOff,jEnd,ep.jSeq);mustOK(t,e)
  return &maintMark{ep:ep,mans:mans,parts:parts,jEnd:jEnd},func(){s.maintEnd(ep)}
 }
 mk,release:=capture()
 first:=&markMemoUse{rot:8,slice:2,next:&markMemo{m:map[[32]byte]*reachManifest{}}}
 base,e:=s.reachabilityScanOpts(reachOpts{mark:mk,memo:first});mustOK(t,e)
 release()
 base.materializeChunkMaps()
 if !base.OK()||len(first.next.m)<n{t.Fatal("no verified memo",base.OK(),len(first.next.m))}
 h,signer:=newTestServerAndSignerFor(t,s)
 for _,reuse:=range []bool{false,true}{
  for pair:=range 7{
   for step:=range 2{
    arm:=(pair+step)%2;ma1696Sparse=arm==1
    var memo *markMemoUse
    if reuse{
     memo=&markMemoUse{rot:8,slice:2,prev:first.next,next:&markMemo{m:make(map[[32]byte]*reachManifest,n)}}
    }
    mk,release:=capture()
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a);cpu,wall:=ma1696CPU(t),time.Now()
    res,e:=s.reachabilityScanOpts(reachOpts{mark:mk,memo:memo})
    ns,elapsed:=ma1696CPU(t)-cpu,time.Since(wall).Nanoseconds()
    runtime.ReadMemStats(&b)
    release()
    mustOK(t,e);res.materializeChunkMaps()
    if !res.OK()||!maps.Equal(base.ManifestSHA,res.ManifestSHA)||!maps.Equal(base.ChunkLength,res.ChunkLength){t.Fatal("mapped live set changed")}
    reused:=int64(0)
    if memo!=nil{reused=memo.reused.Load();if reused<7000{t.Fatal("sparse memo control not reached",reused)}}
    const uri="/b/item-08191"
    q:=httptest.NewRequest(http.MethodGet,uri,nil);signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
    w:=httptest.NewRecorder();h.ServeHTTP(w,q)
    if w.Code!=200||!bytes.Equal(w.Body.Bytes(),body){t.Fatal("signed data differs",w.Code)}
    t.Logf("MA1696 row reuse=%v reused=%d pair=%d arm=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d",reuse,reused,pair,arm,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,ns,elapsed)
   }
  }
 }
}
