package main
import (
 "bytes"
 "crypto/sha256"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "syscall"
 "testing"
 "time"
)
func ma3059CPU()int64{var r syscall.Rusage;if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{panic("rusage")};return r.Utime.Nano()+r.Stime.Nano()}
func TestMA3059ExactDict(t *testing.T){
 defer func(){ma3054DropCommon=false;ma3054LazyFilter=false}()
 p,e:=os.ReadFile(filepath.Join(os.Getenv("MA2777_ARCHIVES"),"libarchive-3.8.8.tar.gz"));if e!=nil{t.Fatal(e)}
 core:=p[:128<<10]
 common:=bytes.Repeat([]byte("alpha/bravo/delta/log/stdout\n"),5200)
 mix:=append(bytes.Clone(common),core...)
 type input struct{name string;src,lit []byte}
 xs:=[]input{{"repeated",common,common[17:38500]},{"unique",core,core[31003:63999]},{"mixed",mix,append(bytes.Clone(mix[37:27000]),core[11:17000]...)},{"none",core,nil},{"short",core,[]byte("abcde")}}
 n:=0
 for _,x:=range xs{
  // Prebuild one valid copy followed by exactly the literal body under test.
  const c=7900
  target:=append(bytes.Clone(x.src[:c]),x.lit...)
  ops:=[]xdOp{{n:c,base:0,off:0}}
  if len(x.lit)>0{ops=append(ops,xdOp{tpos:c,n:int64(len(x.lit)),base:-1,lit:x.lit})}
  f:=xdEncFrame{span:int64(len(target)),ops:ops,prog:bytes.Clone(x.lit)}
  if len(x.lit)>0{f.lits=append(f.lits,[2]int{0,len(x.lit)})}
  bs:=[]xdSrc{{sha256.Sum256(x.src),x.src}}
  sum:=sha256.Sum256(target)
  opts:=xdEncOpts{dict:true,coding:true,dictWindow:true}
  ma3054DropCommon=false;ma3054LazyFilter=false
  idx:=xdBuildDictIndex([]xdEncFrame{f},[][]byte{x.src})
  wanted,segments:=idx.need(&f),idx.candidates(&f)
  a,ar,ac,e:=xdEncodeFramed(bs,ops,target,sum,64<<10,32<<10,opts);if e!=nil{t.Fatal(e)}
  if len(idx.common)==0&&(x.name=="repeated"||x.name=="mixed"){t.Fatal("common-gram control did not reach the cap")}
  for _,arm:=range []int{1,2,3}{
   ma3054DropCommon=arm&1!=0;ma3054LazyFilter=arm&2!=0
   m:=xdBuildDictIndex([]xdEncFrame{f},[][]byte{x.src})
   if !reflect.DeepEqual(wanted,m.need(&f))||!reflect.DeepEqual(segments,m.candidates(&f)){t.Fatalf("changed candidates %s arm=%d",x.name,arm)}
   for k,v:=range idx.pos{if len(v)>0&&!reflect.DeepEqual(v,m.pos[k]){t.Fatalf("changed position %s: %x",x.name,k)}}
   b,br,bc,e:=xdEncodeFramed(bs,ops,target,sum,64<<10,32<<10,opts)
   if e!=nil||!bytes.Equal(a,b)||!reflect.DeepEqual(ar,br)||!reflect.DeepEqual(ac,bc){t.Fatalf("changed envelope %s arm=%d %v",x.name,arm,e)}
   n++
  }
  for pair:=0;pair<7;pair++{
   order:=[]bool{false,true,false};if pair%2!=0{order=[]bool{true,false,false}}
   for _,arm:=range order{
    ma3054DropCommon=arm;ma3054LazyFilter=arm
    runtime.GC()
    _=xdDeflate(target[:min(len(target),4096)],6)
    var m0,m1 runtime.MemStats
    runtime.ReadMemStats(&m0)
    cpu,st:=ma3059CPU(),time.Now()
    var blob []byte
    var br []xdBaseRef
    var bc [][]xdOp
    for i:=0;i<3;i++{blob,br,bc,e=xdEncodeFramed(bs,ops,target,sum,64<<10,32<<10,opts);if e!=nil{t.Fatal(e)}}
    wall,cpu:=time.Since(st).Nanoseconds(),ma3059CPU()-cpu
    runtime.ReadMemStats(&m1)
    if !bytes.Equal(a,blob)||!reflect.DeepEqual(ar,br)||!reflect.DeepEqual(ac,bc){t.Fatalf("timed output changed: %s",x.name)}
    t.Logf("MA3059 timed shape=%s pair=%d arm=%t cpu=%d wall=%d alloc=%d common=%d",x.name,pair,arm,cpu,wall,m1.TotalAlloc-m0.TotalAlloc,len(idx.common))
   }
  }
 }
 t.Logf("MA3059 exact dict and envelope arms=%d",n)
}
