package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "math/rand"
 "runtime"
 "testing"
 "time"
)

type input struct{
 ctx *authCtx
 pieces []authPiece
 whole []byte
}
type start func(*authCtx,[]authPiece) io.ReaderAt
var factories=[]start{
 func(c *authCtx,p []authPiece)io.ReaderAt{return newStock(c,p)},
 func(c *authCtx,p []authPiece)io.ReaderAt{return newCursor(c,p)},
 func(c *authCtx,p []authPiece)io.ReaderAt{return newUniform(c,p)},
}
func fixture(n int, mode string, sparse bool)input{
 r:=rand.New(rand.NewSource(2790))
 v:=input{ctx:&authCtx{pieces:map[[32]byte][]byte{},sparse:sparse,ranged:sparse}}
 for i:=0;i<n;i++ {
  m:=64
  switch mode{
   case "irregular":m=1+r.Intn(128)
   case "nearuniform":if i==n-2 {m=65}
   case "tail":if i==n-1 {m=5}
   case "zero":if i%13==0 {m=0}
  }
  data:=make([]byte,m)
  r.Read(data)
  sum:=sha256.Sum256(data)
  v.pieces=append(v.pieces,authPiece{sum,int64(m)})
  v.ctx.pieces[sum]=data
  v.whole=append(v.whole,data...)
 }
 return v
}
func TestModelExact(t *testing.T){
 r:=rand.New(rand.NewSource(2394))
 tests:=0
 for _,n:=range []int{0,1,2,8,32,128,1024} {
  for _,mode:=range []string{"flat","irregular","nearuniform","tail","zero"} {
   for _,sparse:=range []bool{false,true} {
    f:=fixture(n,mode,sparse)
    a,b,c:=factories[0](f.ctx,f.pieces),factories[1](f.ctx,f.pieces),factories[2](f.ctx,f.pieces)
    for i:=0;i<300;i++ {
     start:=int64(r.Intn(len(f.whole)+3))
     size:=r.Intn(max(2,len(f.whole)/3))
     if i%51==0 {start=0;size=len(f.whole)+1}
     x,y,z:=make([]byte,size),make([]byte,size),make([]byte,size)
     na,ea:=a.ReadAt(x,start)
     nb,eb:=b.ReadAt(y,start)
     nc,ec:=c.ReadAt(z,start)
     if na!=nb||na!=nc||ea!=eb||ea!=ec||!bytes.Equal(x,y)||!bytes.Equal(x,z)||!bytes.Equal(x[:na],f.whole[min(len(f.whole),int(start)):min(len(f.whole),int(start)+na)]) {
      t.Fatalf("case %d %s sparse %v off %d want %d got %d/%v %d/%v %d/%v",n,mode,sparse,start,size,na,ea,nb,eb,nc,ec)
     }
     tests++
    }
   }
  }
 }
 t.Log("MA2790 exact three-arm valid synthetic reads",tests)
}

var sink uint64
func TestModelPaired(t *testing.T){
 for _,count:=range []int{8,128,1024} {
  for _,mode:=range []string{"tail","irregular","nearuniform"}{
   f:=fixture(count,mode,false)
   for _,shape:=range []string{"create","whole","random"}{
    w:=4096
    if shape=="whole"{w=len(f.whole)}
    if shape=="random"{w=29}
    b:=make([]byte,min(w,len(f.whole)))
    for pair:=0;pair<6;pair++{
     for j:=0;j<3;j++{
      arm:=(pair+j)%3
      setup:=factories[arm]
      existing:=setup(f.ctx,f.pieces)
      loops:=4096
      if shape=="whole" && count>=128 {loops=384}
      runtime.GC()
      var a,z runtime.MemStats
      runtime.ReadMemStats(&a)
      began:=time.Now()
      for i:=0;i<loops;i++{
       q:=existing
       if shape=="create" {q=setup(f.ctx,f.pieces)}
       at:=0
       if shape!="whole" {at=(i*33+1)%(1+len(f.whole)-len(b))}
       n,e:=q.ReadAt(b,int64(at))
       if n!=len(b)||e!=nil{t.Fatal("wrong model read",n,e)}
       sink+=uint64(b[0])
      }
      elapsed:=time.Since(began)
      runtime.ReadMemStats(&z)
      fmt.Printf("MA2790 pieces=%d mode=%s shape=%s pair=%d arm=%d loops=%d ns=%d alloc=%d\n",count,mode,shape,pair,arm,loops,elapsed.Nanoseconds(),z.TotalAlloc-a.TotalAlloc)
     }
    }
   }
  }
 }
 if sink==0{t.Fatal("no data used")}
}
