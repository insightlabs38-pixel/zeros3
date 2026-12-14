package main
import (
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "testing"
 "syscall"
 "time"
)

func ma3053CPU()int64{var r syscall.Rusage; if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{panic("rusage")};return r.Utime.Nano()+r.Stime.Nano()}

func TestMA3053MultiFrameReservation(t *testing.T){
 defer func(){ma3047Reserve=false}()
 n:=0
 for _,f:=range []string{"libarchive-3.8.7.tar.gz","libarchive-3.8.9.tar.gz"}{
  path:=filepath.Join(os.Getenv("MA2777_ARCHIVES"),f)
  for _,plain:=range []bool{false,true}{
   fd,e:=os.Open(path);if e!=nil{t.Fatal(e)}
   var rr io.Reader=fd
   var g *gzip.Reader
   if plain{g,e=gzip.NewReader(fd);if e!=nil{t.Fatal(e)};rr=g}
   b,e:=io.ReadAll(io.LimitReader(rr,4<<20))
   if g!=nil{g.Close()};fd.Close()
   if e!=nil||len(b)!=4<<20{t.Fatalf("input %s %d %v",f,len(b),e)}
   for _,limit:=range []int64{64<<10,256<<10}{
    key:=fmt.Sprintf("%s-plain=%t-limit=%d",f,plain,limit)
    target,ops:=b,[]xdOp{{base:-1,n:int64(len(b)),lit:b}}
    sum:=sha256.Sum256(target)
    ma3047Reserve=false
    a,ar,ac,e:=xdEncodeFramed(nil,ops,target,sum,128<<10,limit,xdEncOpts{})
    if e!=nil{t.Fatal(e)}
    h,more,e:=xdParseHeader(a)
    if e!=nil||more||len(h.frames)<int(4<<20/limit){t.Fatalf("not multi-frame %s: %d %v",key,len(h.frames),e)}
    t.Logf("MA3053 shape=%s frames=%d envelope=%d",key,len(h.frames),len(a))
    ma3047Reserve=true
    c,cr,cc,e:=xdEncodeFramed(nil,ops,target,sum,128<<10,limit,xdEncOpts{})
    if e!=nil||!bytes.Equal(a,c)||!reflect.DeepEqual(ar,cr)||!reflect.DeepEqual(ac,cc){t.Fatalf("not exact %s %v",key,e)}
    round:=0
    for ;round<5;round++{
     order:=[]bool{false,true,false};if round%2!=0{order=[]bool{true,false,false}}
     for _,arm:=range order{
      ma3047Reserve=arm
      runtime.GC()
      _=xdDeflate(target[:4096],6)
      var m0,m1 runtime.MemStats
      runtime.ReadMemStats(&m0)
      cpu,start:=ma3053CPU(),time.Now()
      z,zr,zc,e:=xdEncodeFramed(nil,ops,target,sum,128<<10,limit,xdEncOpts{})
      wall,cpu:=time.Since(start).Nanoseconds(),ma3053CPU()-cpu
      runtime.ReadMemStats(&m1)
      if e!=nil||!bytes.Equal(a,z)||!reflect.DeepEqual(ar,zr)||!reflect.DeepEqual(ac,zc){t.Fatalf("timed %s %v",key,e)}
      t.Logf("MA3053 timing shape=%s pair=%d arm=%t cpu=%d wall=%d alloc=%d",key,round,arm,cpu,wall,m1.TotalAlloc-m0.TotalAlloc)
     }
    }
    n++
   }
  }
 }
 t.Logf("MA3053 exact multi-frame shapes=%d",n)
}
