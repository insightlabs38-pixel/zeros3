package main

import (
 "crypto/sha256"
 "fmt"
 "net/http"
 "net/http/httptest"
 "runtime"
 "strings"
 "syscall"
 "testing"
 "time"
)
func ma1670CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestMA1670WindowedList(t *testing.T){
 defer func(){ma1670Size=0}()
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 root:=t.TempDir()
 s,e:=OpenStore(root);mustOK(t,e)
 for _,bucket:=range []string{"big","small"}{mustOK(t,s.CreateBucket(bucket))}
 key:=func(i int)string{return fmt.Sprintf("prefix-%02d/item-%06d-%016x",i/512,i,uint64(i)*0x9e3779b97f4a7c15)}
 for i:=range 4600{
  if i>0 && i%128==0{s.sealSegments()}
  _,e=s.PutObject("big",key(i),[]byte("stable list range candidate"),"application/octet-stream",nil);mustOK(t,e)
 }
 for i:=range 7{
  _,e=s.PutObject("small",key(i),[]byte("small list control"),"application/octet-stream",nil);mustOK(t,e)
 }
 mustOK(t,s.nsConsolidate(true));mustOK(t,s.Close())
 s,e=openStore(root,false,true);mustOK(t,e);defer s.Close()
 h,signer:=newTestServerAndSignerFor(t,s)
 q:=func(path string)*httptest.ResponseRecorder{
  r:=httptest.NewRequest(http.MethodGet,path,nil)
  p,raw,_:=strings.Cut(path,"?")
  signTestRequest(t,r,signer,p,raw,nil,time.Now(),nil)
  w:=httptest.NewRecorder();h.ServeHTTP(w,r)
  if w.Code!=200{t.Fatal("signed listing status",w.Code)}
  return w
 }
 for _,l:=range []struct{name,path string;reps int}{
  {"wide","/big?list-type=2&max-keys=1000",16},
  {"small","/small?list-type=2&max-keys=1000",40},
  {"prefix","/big?list-type=2&prefix=prefix-00%2F&max-keys=1000",16},
  {"delimiter","/big?list-type=2&delimiter=%2F&max-keys=1000",40},
 }{
  want:=sha256.Sum256(q(l.path).Body.Bytes())
  for pair:=range 9{
   for step:=range 3{
    arm:=(pair+step)%3
    ma1670Size=[3]int64{0,8<<10,32<<10}[arm]
    // Warm identical request/manifest cache state before all timed passes.
    if sha256.Sum256(q(l.path).Body.Bytes())!=want{t.Fatal("protocol output differs",l.name,arm)}
    replies:=make([]*httptest.ResponseRecorder,l.reps)
    ma1670Reads,ma1670Hits,ma1670Bytes=0,0,0
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a)
    cpu,wall:=ma1670CPU(t),time.Now()
    for i:=range replies{replies[i]=q(l.path)}
    elapsed,pCPU:=time.Since(wall).Nanoseconds(),ma1670CPU(t)-cpu
    runtime.ReadMemStats(&b)
    for i,w:=range replies{
     if sha256.Sum256(w.Body.Bytes())!=want{t.Fatal("signed XML differs",l.name,arm,i)}
    }
    t.Logf("MA1670 row lane=%s arm=%d pair=%d requests=%d alloc=%d count=%d window_reads=%d window_hits=%d window_bytes=%d cpu_ns=%d wall_ns=%d signed_proof=%x",l.name,arm,pair,l.reps,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,ma1670Reads,ma1670Hits,ma1670Bytes,pCPU,elapsed,want)
   }
  }
 }
}
