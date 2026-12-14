package main
import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "math/rand"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "syscall"
 "testing"
 "time"
)
func ma3047CPU() int64 {
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil {panic("rusage")}
 return r.Utime.Nano()+r.Stime.Nano()
}

func TestMA3047CutoffParity(t *testing.T){
 defer func(){ma3047Cutoff=false}()
 r:=rand.New(rand.NewSource(31047))
 n:=0
 for _,l:=range []int{0,1,31,64,4095,4096,32768,131072,4194304}{
  u:=make([]byte,l);_,_=r.Read(u)
  m:=bytes.Clone(u);clear(m[len(m)/3:])
  comp:=bytes.Repeat([]byte{17},l)
  for _,b:=range [][]byte{u,m,comp}{
   ma3047Cutoff=false;z:=xdDeflate(b,6)
   ma3047Cutoff=true
   for _,k:=range []int{0,1,7,len(z)/2,len(z),len(z)+1,len(z)+64}{
    want:=len(z)<k
    got,ok:=ma3047Deflate(b,6,k)
    if ok!=want || (want&&!bytes.Equal(got,z)){t.Fatalf("bytes=%d limit=%d full=%d got=%d %t want=%t",len(b),k,len(z),len(got),ok,want)}
    n++
   }
  }
 }
 t.Logf("MA3047 exact cutoff controls=%d",n)
}
func TestMA3047FrameQualification(t *testing.T){
 defer func(){ma3047Cutoff=false;ma3047Reserve=false}()
 cases:=[]struct{key string; target []byte; bases []xdSrc; ops []xdOp}{}
 for _,f:=range []string{"libarchive-3.8.7.tar.gz","libarchive-3.8.9.tar.gz"} {
  b,e:=os.ReadFile(filepath.Join(os.Getenv("MA2777_ARCHIVES"),f));if e!=nil{t.Fatal(e)}
  b=b[:4<<20]
  cases=append(cases,struct{key string;target []byte;bases []xdSrc;ops []xdOp}{f,b,nil,[]xdOp{{n:int64(len(b)),base:-1,lit:b}}})
 }
 for _,rep:=range []bool{false,true}{
  var base []byte
  if rep{base=bytes.Repeat([]byte("package goexample\nfunc q() { println(1) }\n"),18000)}else{base=authHistory(32122,2,580000)[0]}
  target:=bytes.Clone(base)
  for i:=123;i+133<len(target);i+=3191{copy(target[i:i+128],bytes.Repeat([]byte{byte(i>>3)},128))}
  bs:=[]xdSrc{{sha256.Sum256(base),base}}
  ix,e:=dwDcoreBuildIndex([][]byte{base},dwDcoreDefaultParams());if e!=nil{t.Fatal(e)}
  ops:=xdFromDw(ix.MatchLocal(target,32))
  cases=append(cases,struct{key string;target []byte;bases []xdSrc;ops []xdOp}{fmt.Sprintf("matched-repetition=%t",rep),target,bs,ops})
 }
 n:=0
 for _,c:=range cases{
  for p,o:=range []xdEncOpts{{resid:true,demote:true},{resid:true,coding:true,demote:true,dict:true,dictWindow:true},{resid:true,demote:true,full:true}} {
   for _,span:=range []int64{128<<10,4<<20}{
    sum:=sha256.Sum256(c.target)
    ma3047Cutoff=false;ma3047Reserve=false
    ref,rr,rc,e:=xdEncodeFramed(c.bases,c.ops,c.target,sum,span,0,o);if e!=nil{t.Fatal(e)}
    for _,arm:=range []int{1,2,3}{
     ma3047Cutoff=arm&1!=0;ma3047Reserve=arm&2!=0
     out,ro,co,e:=xdEncodeFramed(c.bases,c.ops,c.target,sum,span,0,o)
     if e!=nil||!bytes.Equal(out,ref)||!reflect.DeepEqual(ro,rr)||!reflect.DeepEqual(co,rc){t.Fatalf("%s p=%d span=%d arm=%d len=%d/%d err=%v",c.key,p,span,arm,len(out),len(ref),e)}
     n++
    }
    if p==1{continue}
    for pair:=0;pair<5;pair++{
     order:=[]int{0,1,2,0};if pair%2!=0{order=[]int{2,1,0,0}}
     for _,arm:=range order {
      ma3047Cutoff=arm&1!=0;ma3047Reserve=arm&2!=0
      runtime.GC()
      _=xdDeflate(c.target[:min(len(c.target),4096)],6) // warm the shared level-6 pool before timing
      var m0,m1 runtime.MemStats
      runtime.ReadMemStats(&m0)
      start,cpu:=time.Now(),ma3047CPU()
      out,_,_,e:=xdEncodeFramed(c.bases,c.ops,c.target,sum,span,0,o)
      timed:=time.Since(start).Nanoseconds()
      cpu=ma3047CPU()-cpu
      runtime.ReadMemStats(&m1)
      if e!=nil||!bytes.Equal(out,ref){t.Fatalf("timed bytes %s",c.key)}
      t.Logf("MA3047 sample %s p=%d span=%d pair=%d arm=%d cpu=%d wall=%d alloc=%d bytes=%d",c.key,p,span,pair,arm,cpu,timed,m1.TotalAlloc-m0.TotalAlloc,len(ref))
     }
    }
   }
  }
 }
 t.Logf("MA3047 exact envelope/ref/layout cases=%d",n)
}
