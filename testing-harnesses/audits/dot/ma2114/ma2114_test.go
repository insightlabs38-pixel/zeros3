//go:build linux
package main

import (
 "crypto/sha256"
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

type ma2114Reader struct{Reader io.ReaderAt; n,calls atomic.Int64}
func (r *ma2114Reader) ReadAt(b []byte,off int64)(int,error) {
 n,e:=r.Reader.ReadAt(b,off)
 r.n.Add(int64(n));r.calls.Add(1)
 return n,e
}
func ma2114CPU(t *testing.T)int64{
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil {t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}
func TestMA2114LargeJournalHashIO(t *testing.T) {
 defer ma2109Mode.Store(0)
 paths,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),"zstd-*.tar.gz"))
 if e!=nil || len(paths)!=4 {t.Fatal("public holdout corpus")}
 bytes,e:=os.ReadFile(paths[0])
 if e!=nil {t.Fatal(e)}
 const block=16<<20
 const tail=37921
 f,e:=os.CreateTemp(os.Getenv("LR642_EXT4"),"ma2114-*.bytes")
 if e!=nil {t.Fatal(e)}
 defer func(){f.Close();os.Remove(f.Name())}()
 end:=int64(3*block+tail)
 // Large-byte hash control only: honest file reads, not a constructed
 // journal or a durability simulation.
 for rem:=end;rem>0; {
   n,e:=f.Write(bytes[:min(int64(len(bytes)),rem)])
   if n<1||e!=nil{t.Fatal("holdout hash payload write",e)}
   rem-=int64(n)
 }
 if e=f.Sync();e!=nil {t.Fatal(e)}
 var want [][32]byte
 for at:=int64(0);at<end;at+=block {
   h:=sha256.New()
   in:=io.NewSectionReader(f,at,min(block,end-at))
   if _,e:=io.CopyBuffer(h,in,make([]byte,64<<10));e!=nil {t.Fatal(e)}
   var k [32]byte
   h.Sum(k[:0]);want=append(want,k)
 }
 for _,c:=range []struct{name string; already int64}{{"cold",0},{"one-block-and-tail",2},{"only-tail",3}} {
  t.Run(c.name,func(t *testing.T){
   for rep:=0;rep<7;rep++ {
    for arm:=0;arm<2;arm++ {
     mode:=int32(3*((rep+arm)%2))
     ma2109Mode.Store(mode)
     runtime.GC()
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     count:=&ma2114Reader{Reader:f}
     begin,start:=ma2114CPU(t),time.Now()
     for range 3 {
       actual,e:=journalBlockHashesN(count,end,block,want[:c.already],c.already*block)
       if e!=nil||!slices.Equal(actual,want){t.Fatal("exact holdout digests",e)}
     }
     ns,cpu:=time.Since(start).Nanoseconds(),ma2114CPU(t)-begin
     runtime.ReadMemStats(&b)
     if count.n.Load()!=3*(end-c.already*block) {t.Fatal("unexpected logical read bytes",count.n.Load())}
     t.Logf("MA2114 row case=%s rep=%d mode=%d bytes=%d calls=%d alloc=%d wall=%d cpu=%d",c.name,rep,mode,count.n.Load(),count.calls.Load(),b.TotalAlloc-a.TotalAlloc,ns,cpu)
    }
   }
  })
 }
}
