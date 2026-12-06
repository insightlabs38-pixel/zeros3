package main
import(
 "fmt"
 "math/bits"
 "testing"
)
func probe86(i,k int)bool{
 x:=uint64(i)*11400714819323198485
 switch k {
 case 1:return ((x>>45)%100)!=0
 case 2:return x>>63!=0
 case 3:return i%6400>=128
 case 4:return false
 }
 return true
}
func fused86(n,k,w int)mark86{
 m:=mark86{}
 if w==0 {
  have:=make([]bool,n)
  missing:=0
  for i:=range have{
   have[i]=probe86(i,k)
   if !have[i]{missing++}
  }
  if missing>0{
   for i,x:=range have{if !x{m.add(i)}}
  }
 }else if w==32{
  out:=make([]uint32,(n+31)/32)
  missing:=n
  for wi:=range out{
   lo:=wi*32
   var value uint32
   for i:=lo;i<min(n,lo+32);i++{
    if probe86(i,k){value|=uint32(1)<<uint(i-lo)}
   }
   out[wi]=value
  }
  for _,x:=range out{missing-=bits.OnesCount32(x)}
  if missing==n {for i:=range n{m.add(i)}} else if missing>0 {each32(out,n,m.add)}
 }else{
  out:=make([]uint64,(n+63)/64)
  missing:=n
  for wi:=range out{
   lo:=wi*64
   var value uint64
   for i:=lo;i<min(n,lo+64);i++{
    if probe86(i,k){value|=uint64(1)<<uint(i-lo)}
   }
   out[wi]=value
  }
  for _,x:=range out{missing-=bits.OnesCount64(x)}
  if missing==n {for i:=range n{m.add(i)}} else if missing>0 {each64(out,n,m.add)}
 }
 return m
}
func TestFused86(t *testing.T){
 for n:=0;n<4097;n+=13{
  for k:=0;k<5;k++{
   a,b,c:=fused86(n,k,0),fused86(n,k,32),fused86(n,k,64)
   if a!=b||a!=c {t.Fatalf("fused order n=%d mask=%d",n,k)}
  }
 }
}
func BenchmarkFused86(b *testing.B){
 for _,n:=range []int{257,32768,262144}{
  for k,name:=range []string{"all-hit","random-sparse","half","clustered","all-miss"}{
   for _,w:= range []int{0,32,64}{
    b.Run(fmt.Sprintf("%d/%s/%d",n,name,w),func(b *testing.B){
     b.ReportAllocs()
     for i:=0;i<b.N;i++{result86=fused86(n,k,w)}
    })
   }
  }
 }
}
