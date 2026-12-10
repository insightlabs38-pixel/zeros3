package lr407

import(
 "fmt"
 "math/bits"
 "math/rand/v2"
 "testing"
)
func TestLR407FractionalReciprocal(t *testing.T){
 r:=rand.New(rand.NewPCG(56322,47280))
 cases:=0
 for j:=uint32(1);j<=100000;j++{
  d:=j
  if j>65536{d=r.Uint32();if d==0{d=1}}
  inv,top,rot:=inverse(d)
  mu:=^uint64(0)/uint64(d)+1
  last:=^uint32(0)/d*d
  for _,x:=range []uint32{0,1,d-1,d,d+1,last-1,last,^uint32(0),r.Uint32(),r.Uint32()}{
   base:=x%d==0
   if (bits.RotateLeft32(x*inv,rot)<=top)!=base||(uint64(x)*mu<=mu-1)!=base{
    t.Fatalf("mismatch d=%d x=%d",d,x)
   }
   cases++
  }
 }
 t.Logf("valid total integer cases=%d",cases)
}
func TestLR407BoundaryTrace(t *testing.T){
 for _,target:=range []int{4096,8192,32768,19001,1,5187}{
  modes:=[]int{0,1,2}
  switch target{case 4096:modes=append(modes,3);case 8192:modes=append(modes,4);case 32768:modes=append(modes,5)}
  var cutters []repPQcutter
  for _,mode:=range modes{cutters=append(cutters,repPQnewCutter(&repPQOptions{Target:target,Variant:mode}))}
  r:=rand.New(rand.NewPCG(29,18));val:=make([]byte,511)
  for i:=0;i<50000;i++{
   p:=val[:r.IntN(len(val))]
   for j:=range p{p[j]=byte(r.Uint32())}
   want:=cutters[0].feed(p)
   for j:=1;j<len(cutters);j++{
    c:=&cutters[j]
    if c.feed(p)!=want||c.cur!=cutters[0].cur||c.h!=cutters[0].h{t.Fatalf("trace differs %d %d %d",target,i,j)}
   }
  }
 }
}
func BenchmarkLR407Cutter(b *testing.B){
 for _,width:=range []int{1,4,8,43,512}{
  x:=make([]byte,32768*width)
  r:=rand.New(rand.NewPCG(uint64(width),18))
  for j:=range x{x[j]=byte(r.Uint32())}
  for _,target:=range []int{4096,19001,32768}{
   modes:=[]int{0,1,2,0}
   switch target{case 4096:modes=[]int{0,1,2,3,0};case 32768:modes=[]int{0,1,2,5,0}}
   for k,m:=range modes{
    b.Run(fmt.Sprintf("t%d/w%d/%d-m%d",target,width,k,m),func(b *testing.B){
     b.SetBytes(int64(len(x)));b.ReportAllocs()
     for b.Loop(){
      c:=repPQnewCutter(&repPQOptions{Target:target,Variant:m})
      for j:=0;j<len(x);j+=width{c.feed(x[j:j+width])}
     }
    })
   }
  }
 }
}
