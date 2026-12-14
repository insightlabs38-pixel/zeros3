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
 "slices"
 "runtime"
 "testing"
 "syscall"
 "time"
)

func ma3053CPU()int64{var r syscall.Rusage; if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{panic("rusage")};return r.Utime.Nano()+r.Stime.Nano()}

// Header plus intersecting encoded frames, not an I/O or CPU benchmark.
func ma3053RangeModel(t *testing.T,h xdHeader,blob,target []byte)(int64,int64){
 t.Helper()
 sizes:=make([]int64,48)
 cached:=make(map[int][]xdOp)
 for i:=range sizes{
  lo:=int64((i+7)*104729)%(int64(len(target))-4096)
  hi:=lo+4096
  sizes[i]=h.hdrLen
  var got []byte
  for j,f:=range h.frames{
   if f.tpos>=hi||f.tpos+f.span<=lo{continue}
   sizes[i]+=f.plen
   ops,ok:=cached[j]
   if !ok{var e error;ops,e=xdDecodeFrame(&h,j,blob[f.poff:f.poff+f.plen]);if e!=nil{t.Fatal(e)};cached[j]=ops}
   for _,op:=range ops{
    if op.base!=-1{t.Fatal("all-literal geometry produced a copy")}
    start,end:=max(op.tpos,lo),min(op.tpos+op.n,hi)
    if start<end{got=append(got,op.lit[start-op.tpos:end-op.tpos]...)}
   }
  }
  if !bytes.Equal(got,target[lo:hi]) {t.Fatalf("range %d not exact: %d",i,len(got))}
 }
 slices.Sort(sizes)
 return sizes[len(sizes)/2],sizes[45]
}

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
    pres,pmore,e:=xdParseHeader(a);if e!=nil||pmore{t.Fatal(e)}
    mid,p95:=ma3053RangeModel(t,pres,a,target)
    single,_,_,e:=xdEncodeFramed(nil,ops,target,sum,128<<10,0,xdEncOpts{});if e!=nil{t.Fatal(e)}
    sh,smore,e:=xdParseHeader(single);if e!=nil||smore||len(sh.frames)!=1{t.Fatalf("one-frame control %d %v",len(sh.frames),e)}
    s50,s95:=ma3053RangeModel(t,sh,single,target)
    t.Logf("MA3053 exact parsed ranges=96 shape=%s budgeted_envelope=%d baseline_envelope=%d modeled_payload_p50=%d/%d p95=%d/%d",key,len(a),len(single),mid,s50,p95,s95)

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
