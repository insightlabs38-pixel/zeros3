package main

import (
 "bytes"
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "syscall"
 "testing"
 "time"
)

func TestMA3050LiveRing(t *testing.T){
 defer func(){ma3050LogicalReset=false}()
 var control,next dwDcore_diags
 proofs:=0
 for step:=0;step<4096;step++{
  if step%71==70 {ma3050LogicalReset=false;control.reset();ma3050LogicalReset=true;next.reset()}
  d:=int64(step%5);s:=step%101
  ma3050LogicalReset=false;control.put(d,s,s+7)
  ma3050LogicalReset=true;next.put(d,s,s+7)
  for v:=-1;v<=6;v++ {for _,i:=range []int{0,s,s+6,s+7,65} {
   ma3050LogicalReset=false;a,b,c:=control.get(int64(v),i)
   ma3050LogicalReset=true;x,y,z:=next.get(int64(v),i)
   if a!=x||b!=y||c!=z{t.Fatalf("step=%d query=(%d,%d) got=%d/%d/%v want=%d/%d/%v",step,v,i,x,y,z,a,b,c)}
   proofs++
  }}
 }
 t.Logf("MA3050 exact ring query controls=%d",proofs)
}
func ma3050Time() int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{panic("rusage")}
 return r.Utime.Nano()+r.Stime.Nano()
}
func TestMA3050RealAndFragmented(t *testing.T){
 defer func(){ma3050LogicalReset=false}()
 path:=filepath.Join(os.Getenv("MA2777_ARCHIVES"),"libarchive-3.8.8.tar.gz")
 raw,err:=os.ReadFile(path);if err!=nil{t.Fatal(err)}
 base:=raw[:750<<10]
 other:=raw[2<<20:2<<20+750<<10]
 frag:=bytes.Clone(base)
 for i:=211;i+43<len(frag);i+=368{copy(frag[i:i+43],other[i:i+43])}
 good:=bytes.Clone(base)
 for i:=2203;i+71<len(good);i+=5731{copy(good[i:i+71],other[i:i+71])}
 index,err:=dwDcoreBuildIndex([][]byte{base},dwDcoreDefaultParams());if err!=nil{t.Fatal(err)}
 tests:=map[string][]byte{"fragmented":frag,"light-edit":good,"unrelated":other}
 n:=0
 for _,key:=range []string{"fragmented","light-edit","unrelated"}{for _,loc:=range []int{0,7,32,256}{
  body:=tests[key]
  ma3050LogicalReset=false;prior:=index.MatchLocal(body,loc)
  ma3050LogicalReset=true;trial:=index.MatchLocal(body,loc)
  if !reflect.DeepEqual(prior,trial){t.Fatalf("%s:%d exact ops",key,loc)}
  n++
  for pair:=0;pair<7;pair++{
   order:=[3]bool{false,true,false};if pair%2!=0{order=[3]bool{true,false,false}}
   for _,arm:=range order{
    ma3050LogicalReset=arm
    runtime.GC()
    start,cpu:=time.Now(),ma3050Time()
    var ops []dwDcoreOp
    for i:=0;i<5;i++{ops=index.MatchLocal(body,loc)}
    wall,cpu:=time.Since(start).Nanoseconds(),ma3050Time()-cpu
    if !reflect.DeepEqual(prior,ops){t.Fatalf("%s:%d timed ops",key,loc)}
    t.Log(fmt.Sprintf("MA3050 timing shape=%s loc=%d pair=%d arm=%t cpu=%d wall=%d copies=%d",key,loc,pair,arm,cpu,wall,len(ops)))
   }
  }
 }}
 t.Logf("MA3050 exact native match shapes=%d",n)
}
func TestMA3050ExistingWindowed(t *testing.T){
 ma3050LogicalReset=true
 defer func(){ma3050LogicalReset=false}()
 TestDF94WindowedLocalities(t)
 TestDF94DiagonalForgottenAfterCopy(t)
}
