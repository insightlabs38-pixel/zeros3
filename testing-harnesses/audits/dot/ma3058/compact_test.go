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

func ma3058CPU()int64{var r syscall.Rusage; if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{panic("rusage")};return r.Utime.Nano()+r.Stime.Nano()}

func TestMA3058MultiFrameReservation(t *testing.T){
 defer func(){ma3058Reserve=0}()
 n:=0
 for _,f:=range []string{"curl-8.24.0.tar.gz","cmake-4.3.6.tar.gz"}{
  path:=filepath.Join(os.Getenv("MA3058_ARCHIVES"),f)
  for _,plain:=range []bool{false,true}{
   fd,e:=os.Open(path);if e!=nil{t.Fatal(e)}
   var rr io.Reader=fd
   var g *gzip.Reader
   if plain{g,e=gzip.NewReader(fd);if e!=nil{t.Fatal(e)};rr=g}
   b,e:=io.ReadAll(io.LimitReader(rr,4<<20))
   if g!=nil{g.Close()};fd.Close()
   if e!=nil||len(b)!=4<<20{t.Fatalf("input %s %d %v",f,len(b),e)}
   for _,limit:=range []int64{0,64<<10,256<<10}{
    key:=fmt.Sprintf("%s-plain=%t-limit=%d",f,plain,limit)
    target,ops:=b,[]xdOp{{base:-1,n:int64(len(b)),lit:b}}
    sum:=sha256.Sum256(target)
    ma3058Reserve=0
    a,ar,ac,e:=xdEncodeFramed(nil,ops,target,sum,128<<10,limit,xdEncOpts{})
    if e!=nil{t.Fatal(e)}
    h,more,e:=xdParseHeader(a)
        if e!=nil||more|| (limit==0&&len(h.frames)!=1) || (limit>0&&len(h.frames)<int(4<<20/limit)){t.Fatalf("wrong geometry %s: %d %v",key,len(h.frames),e)}
    t.Logf("MA3058 shape=%s frames=%d envelope=%d",key,len(h.frames),len(a))
    for arm:=1;arm<=2;arm++{
     ma3058Reserve=arm
     c,cr,cc,e:=xdEncodeFramed(nil,ops,target,sum,128<<10,limit,xdEncOpts{})
     if e!=nil||!bytes.Equal(a,c)||!reflect.DeepEqual(ar,cr)||!reflect.DeepEqual(ac,cc){t.Fatalf("not exact %s %v",key,e)}
    }
    round:=0
    for ;round<5;round++{
     order:=[]int{0,1,2,0};if round%2!=0{order=[]int{2,1,0,0}}
     for _,arm:=range order{
      ma3058Reserve=arm
      runtime.GC()
      _=xdDeflate(target[:4096],6)
      var m0,m1 runtime.MemStats
      runtime.ReadMemStats(&m0)
      cpu,start:=ma3058CPU(),time.Now()
      z,zr,zc,e:=xdEncodeFramed(nil,ops,target,sum,128<<10,limit,xdEncOpts{})
      wall,cpu:=time.Since(start).Nanoseconds(),ma3058CPU()-cpu
      runtime.ReadMemStats(&m1)
      if e!=nil||!bytes.Equal(a,z)||!reflect.DeepEqual(ar,zr)||!reflect.DeepEqual(ac,zc){t.Fatalf("timed %s %v",key,e)}
      t.Logf("MA3058 timing shape=%s pair=%d arm=%d cpu=%d wall=%d alloc=%d",key,round,arm,cpu,wall,m1.TotalAlloc-m0.TotalAlloc)
     }
    }
    n++
   }
  }
 }
 t.Logf("MA3058 exact frame geometries=%d",n)
}
