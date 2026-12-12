//go:build linux
package main

import(
 "bytes"
 "encoding/hex"
 "os"
 "runtime"
 "strings"
 "syscall"
 "testing"
 "time"
)

func ma2115CPU(t *testing.T) int64{
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{t.Fatal(e)}
 return r.Utime.Nano()+r.Stime.Nano()
}
func TestMA2115ExactProducerSourceHash(t *testing.T){
 defer ma2115Mode.Store(0)
 stock,e:=os.ReadFile(os.Getenv("MA2115_BASE_SOURCE"))
 if e!=nil{t.Fatal(e)}
 want:=rgSourceDigest(stock)
 if hex.EncodeToString(want[:])!=rgProducerSource{t.Fatal("wrong pinned source")}
 insert:=bytes.Index(stock,[]byte("package main"))
 if insert<0 {t.Fatal("source fixture")}
 commented:=append(append(bytes.Clone(stock[:insert]), []byte("// ordinary comment before package\n")...),stock[insert:]...)
 longLiteral:=[]byte("package main\nvar p = `"+strings.Repeat("alpha beta ",4000)+"`\n")
 // Ordinary source edits: exact identity, not a new trust or acceptance rule.
 for _,s:=range [][]byte{stock,commented,longLiteral,[]byte("package main\nvar x=9;var y=10\n")} {
   ma2115Mode.Store(0)
   baseline:=rgSourceDigest(s)
   for m:=int32(1);m<=3;m++ {
     ma2115Mode.Store(m)
     if got:=rgSourceDigest(s);got!=baseline {t.Fatal("producer digest changed",m)}
   }
 }
 for rep:=0;rep<7;rep++ {
  for arm:=0;arm<4;arm++{
   mode:=int32((rep+arm)%4)
   ma2115Mode.Store(mode)
   runtime.GC()
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a)
   start,cpu0:=time.Now(),ma2115CPU(t)
   for range 4 {
     if rgSourceDigest(stock)!=want {t.Fatal("pinned digest changed")}
   }
   cpu,wall:=ma2115CPU(t)-cpu0,time.Since(start).Nanoseconds()
   runtime.ReadMemStats(&b)
   t.Logf("MA2115 row rep=%d mode=%d source=%d exact=4 alloc=%d cpu=%d wall=%d",rep,mode,len(stock),b.TotalAlloc-a.TotalAlloc,cpu,wall)
  }
 }
}
