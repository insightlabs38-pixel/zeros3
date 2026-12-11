package main

import (
 "fmt"
 "math"
 "math/rand/v2"
 "testing"
)

const ma1521Width=1<<16
var ma1521Terms=func()(table [512]float64){
 for i:=1;i<len(table);i++{table[i]=float64(i)*math.Log2(float64(i)/float64(ma1521Width))}
 return table
}()

func ma1521Entropy64(h [256]uint32, useTable bool)float64{
 n:=float64(ma1521Width);var total float64
 if useTable{
  for _,k:=range h{
   if k==0{continue}
   if k<uint32(len(ma1521Terms)){total-=ma1521Terms[k]}else{total-=float64(k)*math.Log2(float64(k)/n)}
  }
 }else{
  for _,k:=range h{if k>0{total-=float64(k)*math.Log2(float64(k)/n)}}
 }
 return total/n
}
func ma1521Decision(b []byte)bool{
 if len(b)!=ma1521Width{return lzrcWorthTrying(b)}
 var h [256]uint32;for _,x:=range b{h[x]++}
 return ma1521Entropy64(h,true)<7.9
}
func TestMA1521ExactEntropyTerms(t *testing.T){
 for j:=1;j<len(ma1521Terms);j++{
   term:=float64(j)*math.Log2(float64(j)/float64(ma1521Width))
   if math.Float64bits(term)!=math.Float64bits(ma1521Terms[j]){t.Fatal("term differs",j)}
 }
 rng:=rand.New(rand.NewPCG(231,1521))
 near:=0
 for i:=0;i<256;i++{
  b:=make([]byte,ma1521Width)
  for k:=range b{
    v:=rng.IntN(256)
    if k%(17+i%61)==0{v=i%256}
    b[k]=byte(v)
  }
  h:=ma1519Histogram(b,1)
  a,z:=ma1521Entropy64(h,false),ma1521Entropy64(h,true)
  if math.Abs(a-7.9)<0.02{near++}
  if math.Float64bits(a)!=math.Float64bits(z)||lzrcWorthTrying(b)!=ma1521Decision(b){t.Fatal("exact entropy/admission moved",i,a,z)}
 }
 for _,r:=range ma1519Samples(t){
  if lzrcWorthTrying(r.b)!=ma1521Decision(r.b){t.Fatal("ordinary entropy approval differs",r.shape)}
 }
 t.Logf("MA1521 exact table_terms=%d random_distributions=256 within_point02=%d plus_native_controls=15",len(ma1521Terms)-1,near)
}
var ma1521Sum float64
func BenchmarkMA1521FullBlockEntropy(b *testing.B){
 for _,r:=range ma1519Samples(b){
  if len(r.b)!=ma1521Width&&len(r.b)!=65531{continue}
  for _,lookup:=range []bool{false,true}{
   b.Run(fmt.Sprintf("%s/lookup%t",r.shape,lookup),func(b *testing.B){
    b.SetBytes(int64(len(r.b)));b.ReportAllocs()
    if lookup{for b.Loop(){ma1519Accept=ma1521Decision(r.b)}}else{
     for b.Loop(){ma1519Accept=lzrcWorthTrying(r.b)}
    }
   })
  }
  if len(r.b)==ma1521Width{
   h:=ma1519Histogram(r.b,1)
   for _,lookup:=range []bool{false,true}{
    b.Run(fmt.Sprintf("%s/terms%t",r.shape,lookup),func(b *testing.B){
     b.ReportAllocs()
     for b.Loop(){ma1521Sum=ma1521Entropy64(h,lookup)}
    })
   }
  }
 }
}
