package main

import (
 "fmt"
 "math/bits"
 "math/rand"
 "slices"
 "testing"
)

type mark86 struct{ n int; hash uint64 }
func (m *mark86) add(i int){m.n++; m.hash=(m.hash^uint64(i+1))*0x100000001b3}
type span86 struct{start,end uint32}

func words32(have []bool)[]uint32{
 out:=make([]uint32,(len(have)+31)/32)
 for i:=range out {
  first:=i*32
  for j:=first;j<min(len(have),first+32);j++{
   if have[j] {out[i]|=uint32(1)<<uint(j-first)}
  }
 }
 return out
}
func words64(have []bool)[]uint64{
 out:=make([]uint64,(len(have)+63)/64)
 for i:=range out{
  first:=i*64
  for j:=first;j<min(len(have),first+64);j++{
   if have[j] {out[i]|=uint64(1)<<uint(j-first)}
  }
 }
 return out
}
func each32(have []uint32,n int,fn func(int)){
 for i,w:=range have{
  lo:=i*32
  width:=min(n-lo,32)
  valid:=^uint32(0)
  if width<32 {valid=(uint32(1)<<uint(width))-1}
  need:=^w&valid
  if need==valid{
   for j:=lo;j<lo+width;j++{fn(j)}
   continue
  }
  for need!=0 {p:=bits.TrailingZeros32(need);fn(lo+p);need&=need-1}
 }
}
func each64(have []uint64,n int,fn func(int)){
 for i,w:=range have{
  lo:=i*64
  width:=min(n-lo,64)
  valid:=^uint64(0)
  if width<64 {valid=(uint64(1)<<uint(width))-1}
  need:=^w&valid
  if need==valid{
   for j:=lo;j<lo+width;j++{fn(j)}
   continue
  }
  for need!=0 {p:=bits.TrailingZeros64(need);fn(lo+p);need&=need-1}
 }
}
func bytes86(have []bool,fn func(int)){
 buf:=append([]bool(nil),have...)
 for i,x:=range buf{if !x{fn(i)}}
}
func ordinals86(have []bool,fn func(int)){
 var idx []uint32
 for i,x:=range have{if !x{idx=append(idx,uint32(i))}}
 for _,i:=range idx{fn(int(i))}
}
func runs86(have []bool,fn func(int)){
 var spans []span86
 start:=-1
 for i,x:=range have {
  if !x && start<0{start=i}
  if x && start>=0{spans=append(spans,span86{uint32(start),uint32(i)});start=-1}
 }
 if start>=0{spans=append(spans,span86{uint32(start),uint32(len(have))})}
 for _,s:=range spans{for i:=s.start;i<s.end;i++{fn(int(i))}}
}
var enc86=map[string]func([]bool,func(int)){
 "bytes":bytes86,
 "word32":func(h []bool,f func(int)){each32(words32(h),len(h),f)},
 "word64":func(h []bool,f func(int)){each64(words64(h),len(h),f)},
 "ordinals":ordinals86,"runs":runs86,
}
func TestOrdered86(t *testing.T){
 random:=rand.New(rand.NewSource(8699))
 for i:=range 8400{
  n:=i%300
  h:=make([]bool,n)
  var want []int
  for k:=range h{h[k]=random.Intn(100)<i%101;if !h[k]{want=append(want,k)}}
  for label,f:=range enc86{
   var got []int
   f(h,func(j int){got=append(got,j)})
   if !slices.Equal(want,got){t.Fatalf("%s n=%d test=%d lost or reordered ordinals",label,n,i)}
  }
  thirty,two:=words32(h),words64(h)
  got,wide:=0,0
  for _,v:=range thirty{got+=bits.OnesCount32(v)}
  for _,v:=range two{wide+=bits.OnesCount64(v)}
  if got!=n-len(want)||wide!=got{t.Fatal("padding leaked into count",n,got,wide)}
 }
}
var result86 mark86
func BenchmarkMask86(b *testing.B){
 for _,n:=range []int{257,32768,262144}{
  for _,shape:=range []string{"all-hit","random-sparse","run-sparse","half","all-miss"}{
   have:=make([]bool,n)
   for i:=range have {
    switch shape{
    case "all-hit":have[i]=true
    case "random-sparse":have[i]=(uint64(i)*11400714819323198485>>44)%100 !=0
    case "run-sparse":have[i]=i%6400>=64
    case "half":have[i]=(uint64(i)*11400714819323198485>>63)==0
    }
   }
   for _,lane:=range []string{"bytes","word32","word64","ordinals","runs"}{
    fn:=enc86[lane]
    b.Run(fmt.Sprintf("%d/%s/%s",n,shape,lane),func(b *testing.B){
     b.ReportAllocs()
     for i:=0;i<b.N;i++ {
      m:=mark86{}
      fn(have,m.add)
      result86=m
     }
    })
   }
  }
 }
}
