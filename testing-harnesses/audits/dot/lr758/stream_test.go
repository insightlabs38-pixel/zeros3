package main

import (
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "runtime"
 "slices"
 "sync"
 "syscall"
 "testing"
 "time"
)

type rescanned758 struct { sum [32]byte; off int64; size int }
func stock758(r io.Reader)(out []rescanned758, err error){
 c:=newCDCChunker(r); defer c.release()
 var off int64
 for {
  p,e:=c.nextView();if e==io.EOF{return out,nil};if e!=nil{return nil,e}
  out=append(out,rescanned758{sha256.Sum256(p),off,len(p)});off+=int64(len(p))
 }
}
func buffered758(r io.Reader,window,workers,hashWorkers int)(out []rescanned758,err error){
 if window<=cdcMaxChunkSize || workers<1 || hashWorkers<1{return nil,fmt.Errorf("invalid window/worker bounds")}
 buf:=make([]byte,window);n,empty:=0,0; var off int64
 for {
  eof:=false
  for n<len(buf){
   m,e:=r.Read(buf[n:]);n+=m
   if e==io.EOF{eof=true;break};if e!=nil{return nil,e}
   if m!=0{empty=0}else{empty++;if empty==100{return nil,io.ErrNoProgress}}
  }
  if n==0{return out,nil}
  cuts,_,_:=candidate757(buf[:n],workers,1<<20,4096)
  if !eof && len(cuts)>0 {cuts=cuts[:len(cuts)-1]}
  if len(cuts)==0{return nil,fmt.Errorf("window does not cover a complete cut")}
  i0:=len(out)
  out=append(out,make([]rescanned758,len(cuts))...)
  var wg sync.WaitGroup
  for j:=range hashWorkers{
   fill:=func(){
    for i:=j;i<len(cuts);i+=hashWorkers{
     lo:=0;if i!=0{lo=cuts[i-1]};hi:=cuts[i]
     out[i0+i]=rescanned758{sha256.Sum256(buf[lo:hi]),off+int64(lo),hi-lo}
    }
   }
   if hashWorkers==1{fill()}else{wg.Go(fill)}
  }
  wg.Wait()
  if eof{return out,nil}
  last:=cuts[len(cuts)-1];n=copy(buf,buf[last:n]);off+=int64(last)
 }
}
type noProgress758 struct{}
func(noProgress758)Read([]byte)(int,error){return 0,nil}
type split758 struct{r io.Reader; m int}
func(s split758)Read(p []byte)(int,error){return s.r.Read(p[:min(s.m,len(p))])}
func TestLR758Edge(t *testing.T){
 input:=make([]byte,9<<20)
 var x uint64=234
 for i:=range input{x=x*6364136223846793005+1;input[i]=byte(x>>54)}
 for _,n:=range []int{0,1,cdcMinChunkSize-1,cdcMaxChunkSize,2<<20,(4<<20)+3,len(input)}{
  want,e:=stock758(bytes.NewReader(input[:n]));if e!=nil{t.Fatal(e)}
  for _,fragment:=range []int{17,63367,4<<20}{
   got,e:=buffered758(split758{bytes.NewReader(input[:n]),fragment},2<<20,2,2)
   if e!=nil||!slices.Equal(want,got){t.Fatal(n,fragment,e)}
  }
 }
 if _,e:=buffered758(noProgress758{},2<<20,2,1);e!=io.ErrNoProgress{t.Fatal("wrong stalled-source result",e)}
}
func cpu758()int64{
 var v syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&v);e!=nil{panic(e)}
 return v.Utime.Nano()+v.Stime.Nano()
}
func TestLR758File(t *testing.T){
 fn:=os.Getenv("LR758_FIXTURE"); gz:=os.Getenv("LR758_MODE")=="gzip"
 run:=func(arm int)([]rescanned758,error){
  f,e:=os.Open(fn);if e!=nil{return nil,e};defer f.Close()
  var r io.Reader=f
  if gz{z,e:=gzip.NewReader(f);if e!=nil{return nil,e};defer z.Close();r=z}
  switch arm{case 0,1:return stock758(r);case 2:return buffered758(r,4<<20,4,1);case 3:return buffered758(r,4<<20,4,4);case 4:return buffered758(r,8<<20,4,4)}
  panic("unknown arm")
 }
 want,e:=run(0);if e!=nil{t.Fatal(e)}
 total:=0;for _,c:=range want{total+=c.size}
 for rep:=range 5{for k:=range 5{
  arm:=(rep+k)%5
  runtime.GC(); var a,b runtime.MemStats;runtime.ReadMemStats(&a)
  cpu:=cpu758();started:=time.Now(); got,e:=run(arm); elapsed:=time.Since(started); cpu=cpu758()-cpu
  runtime.ReadMemStats(&b)
  if e!=nil||!slices.Equal(want,got){t.Fatal("file result differs",arm,e)}
  t.Logf("LR758 mode=%s rep=%d arm=%d logical=%d chunks=%d elapsed_ns=%d cpu_ns=%d alloc=%d",os.Getenv("LR758_MODE"),rep,arm,total,len(got),elapsed.Nanoseconds(),cpu,b.TotalAlloc-a.TotalAlloc)
 }}
}
