package main
import("testing";"math";"math/rand";"bytes";"fmt")
var ma1054Bins=func()(z [240]uint8){
 for i:=range z {
  x:=float32(i-127)
  lo:=ncQcore_bestIndexInt8(&ncQcore_kvaluesIQ4NL,x)
  hi:=ncQcore_bestIndexInt8(&ncQcore_kvaluesIQ4NL,math.Nextafter32(x+1,float32(math.Inf(-1))))
  if hi-lo>1 {panic("more than one IQ4 threshold in unit bucket")}
  z[i]=uint8(lo)|uint8(hi)<<4
 }
 return
}()
func ma1054Near(x float32) int {
 if x<=-127{return 0}
 if !(x<113){return 15}
 i:=int(x)
 if float32(i)>x {i--}
 b:=ma1054Bins[i+127]
 lo,hi:=int(b&15),int(b>>4)
 if lo==hi{return lo}
 v:=&ncQcore_kvaluesIQ4NL
 if x-float32(v[lo])<float32(v[hi])-x{return lo}
 return hi
}
func TestMA1054IndexExact(t *testing.T) {
 check:=func(v float32){
  a,b:=ncQcore_bestIndexInt8(&ncQcore_kvaluesIQ4NL,v),ma1054Near(v);if a!=b{t.Fatalf("bits=%08x (%g): %d/%d",math.Float32bits(v),v,a,b)}
 }
 for _,x:=range []float32{0,math.Float32frombits(1<<31),math.Float32frombits(0x7fc00000),float32(math.Inf(-1)),float32(math.Inf(1))}{check(x)}
 levels:=ncQcore_kvaluesIQ4NL
 for j:=1;j<len(levels);j++ {
  m:=(float32(levels[j])+float32(levels[j-1]))/2
  x,y:=m,m
  for range 512 {check(x);check(y);x=math.Nextafter32(x,float32(math.Inf(-1)));y=math.Nextafter32(y,float32(math.Inf(1)))}
 }
 for i:=-128;i<=114;i++ {for j:=range 4096 {check(float32(i)+float32(j)/4096)}}
 r:=rand.New(rand.NewSource(988198))
 for range 2<<20 {check(math.Float32frombits(r.Uint32()));check(float32(r.Float64()*256-133))}
}
func ma1054RowData(k,n int)([]float32,[]float32){
 r:=rand.New(rand.NewSource(int64(4961+k)))
 x,w:=make([]float32,n),make([]float32,n)
 for i:=range x {
  w[i]=float32(0.15+r.Float64()*1.9)
  y:=float32(r.NormFloat64())
  switch k {
  case 0:x[i]=y
  case 1:if i%53==0{x[i]=y/4}
  case 2:if i/32%7!=0{x[i]=y/float32(1+i%519)}
  case 3:x[i]=float32(i%25-12)*float32(math.Exp2(float64((i%31)-20)))
  case 4:x[i]=math.Float32frombits(math.Float32bits(y)&0xffff0000)
  }
 }
 return x,w
}
var ma1054Rows=[]struct{m int;f func(bool,[]float32,[]byte,[]float32,int)}{
 {0,ncQcore_rowIQ4},{1,ma1054Row1},{2,ma1054Row2},{4,ma1054Row4},{7,ma1054Row7},{8,ncQcore_rowIQ4},
}
func TestMA1054RowsExact(t *testing.T) {
 for k:=range 5 {
  for _,s:=range []int{32,256} {
   x,w:=ma1054RowData(k,42*s);sz:=18
   if s==256 {sz=136}
   for _,fm:=range []bool{false,true} {
    for _,qw:=range [][]float32{nil,w} {
     expected:=make([]byte,len(x)/s*sz);ncQcore_rowIQ4(fm,x,expected,qw,s)
     for _,q:=range ma1054Rows[1:5] {
      y:=make([]byte,len(expected));q.f(fm,x,y,qw,s)
      if !bytes.Equal(expected,y){t.Fatalf("kind%d s%d fm%v weighted%v mode%d differs",k,s,fm,qw!=nil,q.m)}
     }
    }
   }
  }
 }
}
var ma1054Out byte
func BenchmarkMA1054(b *testing.B) {
 for _,k:=range []int{0,1,4} {
  for _,s:=range []int{32,256} {
   n:=16*s;x,w:=ma1054RowData(k,n);sz:=18
   if s==256{sz=136}
   for _,qw:=range [][]float32{nil,w} {
    for _,q:=range ma1054Rows {
     b.Run(fmt.Sprintf("k%d-s%d-weight%v/m%d",k,s,qw!=nil,q.m),func(b *testing.B){
      dst:=make([]byte,16*sz);b.ReportAllocs();b.SetBytes(int64(n*4))
      for b.Loop(){q.f(true,x,dst,qw,s);ma1054Out^=dst[0]}
     })
    }
   }
  }
 }
}
