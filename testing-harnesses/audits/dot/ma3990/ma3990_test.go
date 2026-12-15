package main

import (
 "bytes"
 "fmt"
 "math/rand/v2"
 "runtime"
 "testing"
 "time"
)

var ma3990Mode int

func TestMA3990EntropyPricing(t *testing.T){
 defer func(){ma3990Mode=0}()
 models:=zn7Versions(1147,2)
 for _,length:=range []int{255,256,4096,65536,1<<20}{
  t.Run(fmt.Sprint(length),func(t *testing.T){
   rng:=rand.New(rand.NewPCG(uint64(length),8))
   random:=make([]byte,length)
   for i:=range random{random[i]=byte(rng.Uint32())}
   mixed:=bytes.Clone(random)
   for i:=len(mixed)*15/16;i<len(mixed);i++{mixed[i]=byte(i&7)}
   // Last bytes are raw BF16 weights, not the file header.
   numeric:=models[1][len(models[1])-length:]
   text:=bytes.Repeat([]byte("a repeated sentence with some digits 493806. "),length/43+2)[:length]
   for _,q:=range []struct{name string;data []byte}{{"random",random},{"threshold",mixed},{"bf16",numeric},{"text",text}}{
    ma3990Mode=0
    expect:=packPriceLen(q.data)
    enc,kind:=newPackCompressor().encodeIndependent(q.data)
    if int64(len(enc))!=expect{t.Fatalf("reference price disagrees with actual writer for %s %d",q.name,length)}
    if kind==packCodecDeflate{
      got,e:=xdInflate(enc,int64(length));mustOK(t,e)
      if !bytes.Equal(got,q.data){t.Fatal("independent writer differs")}
    }
    reps,inner:=7,max(2,1<<20/length)
    if inner>64{inner=64}
    if testRace{reps,inner=1,1}
    for j:=range reps{
      for k:=range 3{
       m:=(j+k)%3;ma3990Mode=m
       var a,b runtime.MemStats
       runtime.ReadMemStats(&a);started:=time.Now()
       for range inner{if got:=packPriceLen(q.data);got!=expect{t.Fatalf("mode %d price %d wanted %d",m,got,expect)}}
       n:=time.Since(started).Nanoseconds();runtime.ReadMemStats(&b)
       t.Logf("MA3990 price shape=%s width=%d round=%d arm=%d inner=%d ns=%d alloc=%d calls=%d price=%d",q.name,length,j,m,inner,n,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,expect)
      }
    }
   }
   t.Logf("MA3990 exact: %d-byte bounded price, writer and decode",length)
  })
 }
}
