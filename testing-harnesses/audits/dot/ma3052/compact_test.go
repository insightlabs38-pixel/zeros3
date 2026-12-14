package main

import (
 "bytes"
 "compress/flate"
 "crypto/sha256"
 "io"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "syscall"
 "testing"
 "time"
)
func ma3052Time()int64{var r syscall.Rusage;if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{panic("rusage")};return r.Utime.Nano()+r.Stime.Nano()}

func TestMA3052ResetBytes(t *testing.T){
 src:=authHistory(184,2,540000)[0]
 n:=0
 for _,limit:=range []int{0,17,4096,32768,36000}{
  d:=src[:limit]
  var w *flate.Writer
  var old [][]byte
  for _,b:=range [][]byte{src[:0],src[:65],src[:7000],src[17000:93000],src[9000:13891]} {
   a:=xdDeflateDict(b,d)
   z:=ma3052ResetDict(&w,b,d)
   if !bytes.Equal(a,z){t.Fatalf("limit=%d input=%d",limit,len(b))}
   r:=flate.NewReaderDict(bytes.NewReader(z),d)
   out,e:=io.ReadAll(r);r.Close()
   if e!=nil||!bytes.Equal(out,b){t.Fatal(e)}
   old=append(old,z);n++
  }
  if !bytes.Equal(old[0],xdDeflateDict(nil,d)){t.Fatal("output borrowed mutable buffer")}
 }
 t.Logf("MA3052 exact reset streams=%d",n)
}
func TestMA3052ActualFrames(t *testing.T){
 defer func(){ma3052Reuse=false}()
 n,active:=0,0
 for _,f:=range []string{"libarchive-3.8.7.tar.gz","libarchive-3.8.9.tar.gz"}{
  p,e:=os.ReadFile(filepath.Join(os.Getenv("MA2777_ARCHIVES"),f));if e!=nil{t.Fatal(e)}
  base:=p[:192<<10]
  var target []byte
  var ops []xdOp
  for i:=0;i<8;i++{
   copyPart:=base[i*12071:i*12071+8192]
   literal:=base[i*9011+68000:i*9011+68000+7700]
   ops=append(ops,xdOp{tpos:int64(len(target)),base:0,n:8192,off:int64(i*12071)})
   target=append(target,copyPart...)
   ops=append(ops,xdOp{tpos:int64(len(target)),base:-1,n:int64(len(literal)),lit:literal})
   target=append(target,literal...)
  }
  bs:=[]xdSrc{{sha256.Sum256(base),base}}
  sum:=sha256.Sum256(target)
  for _,window:=range []bool{false,true}{for _,coding:=range []bool{false,true}{
   opts:=xdEncOpts{coding:coding,dict:true,dictWindow:window}
   ma3052Reuse=false
   a,ar,ac,e:=xdEncodeFramed(bs,ops,target,sum,64<<10,32<<10,opts);if e!=nil{t.Fatal(e)}
   ma3052Reuse=true
   prev:=ma3052Resets.Load()
   b,br,bc,e:=xdEncodeFramed(bs,ops,target,sum,64<<10,32<<10,opts)
   resets:=ma3052Resets.Load()-prev
   if e!=nil||!bytes.Equal(a,b)||!reflect.DeepEqual(ar,br)||!reflect.DeepEqual(ac,bc){t.Fatalf("bytes changed for %s win=%t coding=%t err=%v",f,window,coding,e)}
   if !coding&&resets!=0 {t.Fatalf("single arm used reset: %s window=%t",f,window)}
   if resets>0{active++}
   n++
   for pair:=0;pair<6;pair++{
    order:=[]bool{false,true,false};if pair%2!=0{order=[]bool{true,false,false}}
    for _,arm:=range order{
     ma3052Reuse=arm
     runtime.GC()
     var m0,m1 runtime.MemStats
     runtime.ReadMemStats(&m0)
     clk,cpu:=time.Now(),ma3052Time()
     z,_,_,e:=xdEncodeFramed(bs,ops,target,sum,64<<10,32<<10,opts)
     wall,cpu:=time.Since(clk).Nanoseconds(),ma3052Time()-cpu
     runtime.ReadMemStats(&m1)
     if e!=nil||!bytes.Equal(a,z){t.Fatalf("timed bytes changed %v",e)}
     t.Logf("MA3052 timed source=%s window=%t coding=%t pair=%d reuse=%t resets=%d cpu=%d wall=%d alloc=%d",f,window,coding,pair,arm,resets,cpu,wall,m1.TotalAlloc-m0.TotalAlloc)
    }
   }
  }}
 }
 if active==0 {t.Fatal("no same-dictionary second trial was exercised")}
 t.Logf("MA3052 exact envelopes=%d, reset-active shapes=%d",n,active)
}
