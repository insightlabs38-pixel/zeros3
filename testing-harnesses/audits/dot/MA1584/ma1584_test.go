package main

import (
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "sync/atomic"
 "syscall"
 "testing"
 "time"
)

// A shadow for ordinary immutable unsealed ranges only. The caller in a
// production cursor must still validate the earlier frame boundary, strictly
// match both digests, and use the existing seal-aware path for sealed prefixes.
func ma1584Both(f io.ReaderAt, to, prev, block int64, prior [][32]byte) (now,before [][32]byte, err error){
 k:=prev/block
 if prev%block==0||to<=prev||(to-1)/block!=k||k!=int64(len(prior)) {
  now,err=journalBlockHashesN(f,to,block,prior,int64(len(prior))*block)
  if err==nil {before,err=journalBlockHashesN(f,prev,block,now,prev/block*block)}
  return
 }
 off:=k*block
 buf:=make([]byte,min(1<<20,to-off))
 h:=sha256.New()
 copyRange:=func(from,end int64)error{
  if n,e:=io.CopyBuffer(h,io.NewSectionReader(f,from,end-from),buf);e!=nil{return e}else if n!=end-from{return io.ErrUnexpectedEOF}
  return nil
 }
 if err=copyRange(off,prev);err!=nil{return}
 before=make([][32]byte,k+1);copy(before,prior);h.Sum(before[k][:0])
 if err=copyRange(prev,to);err!=nil{return}
 now=make([][32]byte,k+1);copy(now,prior);h.Sum(now[k][:0])
 return
}

type ma1584Reader struct{f io.ReaderAt; bytes,calls atomic.Int64}
func (r *ma1584Reader) ReadAt(p []byte,off int64)(int,error){n,e:=r.f.ReadAt(p,off);r.bytes.Add(int64(n));r.calls.Add(1);return n,e}
func ma1584CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestMA1584PairedJournalProof(t *testing.T){
 // Model a buffer-sized and a nearly-block-sized verified prefix on local
 // storage. This measures only the SHA work, not journal open/frame scan.
 dir:=t.TempDir()
 f,e:=os.Create(filepath.Join(dir,"prefix"));mustOK(t,e);defer f.Close()
 x:=make([]byte,128<<10)
 for row:=range 136 {
   for i:=range x {x[i]=byte((i^row)+(i>>11));}
   _,e=f.Write(x);mustOK(t,e)
 }
 mustOK(t,f.Sync())
 for _,v:=range []struct{name string; block, prev,to int64}{
  {"tiny-delta",16<<20, 1027,1664},
  {"nearly-full",16<<20, (16<<20)-3200,(16<<20)-700},
  {"after-first-block",4<<20,(7<<20)+133,(7<<20)+421},
  {"next-block",4<<20,(8<<20)-377,(8<<20)+230},
 } {
  off:=v.prev/v.block*v.block
  prior,e:=journalBlockHashesN(f,off,v.block,nil,0);mustOK(t,e)
  expectedN,e:=journalBlockHashesN(f,v.to,v.block,prior,off);mustOK(t,e)
  expectedP,e:=journalBlockHashesN(f,v.prev,v.block,expectedN,off);mustOK(t,e)
  for pair:=range 5{for a:=range 2{
   arm:=(a+pair)%2
   rr:=&ma1584Reader{f:f}
   var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0)
   cpu,st:=ma1584CPU(t),time.Now()
   for range 4{
    var n,p [][32]byte
    if arm==0{
     n,e=journalBlockHashesN(rr,v.to,v.block,prior,off);mustOK(t,e)
     p,e=journalBlockHashesN(rr,v.prev,v.block,n,off);mustOK(t,e)
    }else{
     n,p,e=ma1584Both(rr,v.to,v.prev,v.block,prior);mustOK(t,e)
    }
    if !slices.Equal(n,expectedN)||!slices.Equal(p,expectedP){t.Fatal(fmt.Sprintf("%s: prefix digest changed",v.name))}
   }
   wall,used:=time.Since(st).Nanoseconds(),ma1584CPU(t)-cpu
   runtime.ReadMemStats(&m1)
   t.Logf("MA1584 exact lane=%s pair=%d arm=%d bytes=%d calls=%d wall_ns=%d cpu_ns=%d alloc=%d",v.name,pair,arm,rr.bytes.Load(),rr.calls.Load(),wall,used,m1.TotalAlloc-m0.TotalAlloc)
  }}
 }
}
