package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "io"
 "net/http"
 "os"
 "runtime"
 "syscall"
 "testing"
 "time"
)
func lr762CPU()int64{
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return r.Utime.Nano()+r.Stime.Nano()
}
func lr761Scan(path string)([]syncLocalChunk,int64,error){
 f,e:=os.Open(path);if e!=nil{return nil,0,e};defer f.Close()
 d,e:=pipeline759(f,512<<10,2);if e!=nil{return nil,0,e}
 got:=make([]syncLocalChunk,len(d));var size int64
 for i,c:=range d{got[i]=syncLocalChunk{SHA256:hex.EncodeToString(c.sum[:]),Length:int64(c.size),Offset:c.off};size+=int64(c.size)}
 return got,size,nil
}
func TestLR762SignedSingleScan(t *testing.T){
 path:=os.Getenv("LR762_INPUT")
 f,e:=os.Open(path);mustOK(t,e)
 sh:=sha256.New();size,e:=io.Copy(sh,f);mustOK(t,e);mustOK(t,f.Close())
 digest:=sh.Sum(nil)
 var wanted [2]syncStats
 for rep:=range 3{for q:=range 3{
  arm:=(rep+q)%3
  for mode:=range 2{
   t.Run("signed",func(t *testing.T){
    p:=newDF86Peer(t,"b")
    cfg:=p.cfg();cfg.LocalPath,cfg.Bucket,cfg.Key=path,"b","target"
    if mode==1{
     _,e:=syncFile(cfg);mustOK(t,e)
    }
    prior:=p.count(http.MethodPost+" "+zeros3SyncCommitPath)
    runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    cpu,start:=lr762CPU(),time.Now()
    if arm==2{lr761ScanHook=lr761Scan}
    got,e:=syncFile(cfg)
    lr761ScanHook=nil
    elapsed:=time.Since(start);cpu=lr762CPU()-cpu;runtime.ReadMemStats(&b)
    mustOK(t,e)
    if initial:=wanted[mode];initial.LogicalBytes==0{wanted[mode]=got}else if got!=initial{t.Fatal("signed stats changed",got,initial)}
    if got.LogicalBytes!=size||p.count(http.MethodPost+" "+zeros3SyncCommitPath)!=prior+1||got.FellBackToPlainPut||(mode==1&&got.UploadedBytes!=0){t.Fatal("wrong signed lane",got)}
    _,body,e:=p.srv.store.GetObject("b","target");mustOK(t,e)
    hash:=sha256.Sum256(body)
    if int64(len(body))!=size||!bytes.Equal(hash[:],digest){t.Fatal("published bytes changed")}
    t.Logf("LR762 mode=%d rep=%d arm=%d size=%d upload=%d elapsed_ns=%d cpu_ns=%d alloc=%d",mode,rep,arm,size,got.UploadedBytes,elapsed.Nanoseconds(),cpu,b.TotalAlloc-a.TotalAlloc)
   })
  }
 }}
}
