package main

import (
 "compress/gzip"
 "io"
 "os"
 "slices"
 "testing"
 "time"
)
func TestLR764ExactState(t *testing.T){
 var seed uint64=764
 next:=func()uint64{seed=seed*6364136223846793005+1;return seed}
 for round:=range 5000{
  p:=make([]byte,round%227);for i:=range p{p[i]=byte(next()>>55)}
  for _,mask:=range []uint64{cdcMaskL,cdcMaskS,0xff,1,0,^uint64(0)}{
   start:=next()
   j,h:=cdcScan(p,start,mask)
   for _,alt:=range []func([]byte,uint64,uint64)(int,uint64){cdcScan8,cdcScan12}{
    at,got:=alt(p,start,mask);if at!=j||got!=h{t.Fatalf("scan state changed round=%d mask=%x",round,mask)}
   }
  }
 }
}
func TestLR764Archives(t *testing.T){
 f,e:=os.Open(os.Getenv("LR764_FIXTURE"));if e!=nil{t.Fatal(e)};defer f.Close()
 g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer g.Close()
 in,e:=io.ReadAll(io.LimitReader(g,128<<20));if e!=nil||len(in)>=128<<20{t.Fatal(e,len(in))}
 fn:=[]func([]byte,int,uint64)(int,int,uint64){cdcCut,cdcCut,cdcCut8,cdcCut12}
 scan:=func(arm int)[]int{
  var out []int
  for b:=0;b<len(in);{
   n,_,_:=fn[arm](in[b:min(b+cdcMaxChunkSize,len(in))],0,0)
   if n==0{n=len(in)-b}
   b+=n;out=append(out,b)
  }
  return out
 }
 want:=scan(0)
 for rep:=range 9{for k:=range len(fn){
  arm:=(rep+k)%len(fn);start:=time.Now();got:=scan(arm);dur:=time.Since(start)
  if !slices.Equal(want,got){t.Fatal("archive boundaries changed",rep,arm)}
  t.Logf("LR764 rep=%d arm=%d logical=%d chunks=%d elapsed_ns=%d",rep,arm,len(in),len(got),dur.Nanoseconds())
 }}
}
