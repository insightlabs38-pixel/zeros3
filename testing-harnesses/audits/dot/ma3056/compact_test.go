package main

import (
 "bytes"
 "crypto/sha256"
 "math/rand"
 "os"
 "path/filepath"
 "reflect"
 "syscall"
 "testing"
 "time"
)

func ma3056CPU()int64{var r syscall.Rusage;if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{panic("rusage")};return r.Utime.Nano()+r.Stime.Nano()}

func TestMA3056Exact(t *testing.T){
 rand:=rand.New(rand.NewSource(3056))
 n:=0
 for i:=0;i<1024;i++{
  l:=10+i*7
  a,b:=make([]byte,l),make([]byte,l+3)
  _,_=rand.Read(a);_,_=rand.Read(b)
  for k:=0;k<l;k++{if (i+k)%9<i%9{b[k]=a[k]}}
  for _,back:=range []bool{true,false}{
   ma3056Bound=false;want:=xdResidReach(a,b,back)
   got:=ma3056ReachBound(a,b,min(len(a),len(b)),back)
   if got!=want{t.Fatalf("l=%d back=%t %d != %d",l,back,got,want)}
   n++
  }
 }
 t.Logf("MA3056 exact reach cases=%d",n)
}

func TestMA3056ActualFrames(t *testing.T){
 defer func(){ma3056Bound=false}()
 p,e:=os.ReadFile(filepath.Join(os.Getenv("MA2777_ARCHIVES"),"libarchive-3.8.9.tar.gz"));if e!=nil{t.Fatal(e)}
 base:=p[:4<<20]
 n:=0
 for _,aligned:=range []bool{true,false}{
  for _,width:=range []int{512,4096,131072,2<<20}{
   body:=bytes.Clone(base[:width+8192])
   if aligned {
    for i:=4101;i<width+4096;i+=16{body[i]^=0x35}
   }else{
    copy(body[4096:4096+width],p[4<<20:4<<20+width])
   }
   ops:=[]xdOp{{base:0,n:4096},{tpos:4096,base:-1,lit:body[4096:4096+width],n:int64(width)},{base:0,tpos:int64(4096+width),off:int64(4096+width),n:4096}}
   bs:=[]xdSrc{{sha256.Sum256(base),base}}
   sum:=sha256.Sum256(body)
   o:=xdEncOpts{resid:true,demote:false,coding:true}
   ma3056Bound=false;blob,rs,cp,e:=xdEncodeFramed(bs,ops,body,sum,4<<20,0,o);if e!=nil{t.Fatal(e)}
   ma3056Bound=true;after,ra,ca,e:=xdEncodeFramed(bs,ops,body,sum,4<<20,0,o)
   if e!=nil||!bytes.Equal(blob,after)||!reflect.DeepEqual(rs,ra)||!reflect.DeepEqual(cp,ca){t.Fatalf("aligned=%v width=%d exact proof failed %v",aligned,width,e)}
   n++
   if width<1024{continue}
   for _,back:=range []bool{true,false}{
    a,b:=body[4096:4096+width],base[4096:4096+width]
    ma3056Bound=false;want:=xdResidReach(a,b,back)
    for pair:=0;pair<7;pair++{
     order:=[3]bool{false,true,false};if pair%2!=0{order=[3]bool{true,false,false}}
     for _,arm:=range order{
      ma3056Bound=arm
      c,st:=ma3056CPU(),time.Now()
      var got int
      for i:=0;i<max(12,(3<<20)/width);i++{got=xdResidReach(a,b,back)}
      wall,cpu:=time.Since(st).Nanoseconds(),ma3056CPU()-c
      if want!=got{t.Fatal("timed reach proof")}
      t.Logf("MA3056 timed aligned=%t width=%d back=%t pair=%d arm=%t cpu=%d wall=%d reach=%d",aligned,width,back,pair,arm,cpu,wall,got)
     }
    }
   }
  }
 }
 t.Logf("MA3056 exact framed data=%d",n)
}
