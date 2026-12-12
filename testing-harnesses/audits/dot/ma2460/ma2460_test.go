package main
import(
 "math/rand"
 "reflect"
 "testing"
)
func ma2460Input(mode string,n,w int,seed int64)(*digestTable,[]wholeMember,[]packLoc){
 t:=&digestTable{keys:make([][32]byte,n),lens:make([]int64,n)}
 for i:=range t.lens{t.lens[i]=int64(4096+(i%16)*4096)}
 p:=make([]wholeMember,w)
 at:=make([]packLoc,w)
 r:=rand.New(rand.NewSource(seed))
 for j:=range p{
  k:=512
  if mode=="unique"{k=n/w}; if mode=="random"{k=1+r.Intn(32)}
  p[j].refs=make([]uint32,k)
  for i:=range p[j].refs{
   c:=0
   switch mode{
   case "unique":c=j*k+i
   case "stable":c=i%min(32,n)
   case "pressure":c=(i*7+j*13) % n
   default:c=r.Intn(n)
   }
   p[j].refs[i]=uint32(c)
  }
 }
 return t,p,at
}
func TestMA2460ExactPlans(t *testing.T){
 for seed:=int64(0);seed<192;seed++{
  dt,ms,at:=ma2460Input("random",1+int(seed%53),1+int(seed%71),seed)
  for _,b:=range []int64{0,1<<14,1<<17,1<<20,64<<20}{
   if want,got:=ma2460Stock(dt,ms,at,b),planWhole(dt,ms,at,b);!reflect.DeepEqual(want,got){t.Fatal("different plan",seed,b)}
  }
 }
 for _,f:=range []struct { name string;n,w int;b int64 }{
   {"stable",32,1024,64<<20},{"pressure",4093,256,1<<20},{"unique",32768,128,64<<20},
 }{
  t.Run(f.name,func(t *testing.T){
   dt,ms,at:=ma2460Input(f.name,f.n,f.w,0)
   a,b:=0,0
   want:=ma2460MeasuredStock(dt,ms,at,f.b,&a)
   got:=ma2460MeasuredCandidate(dt,ms,at,f.b,&b)
   if !reflect.DeepEqual(want,got)||!reflect.DeepEqual(got,planWhole(dt,ms,at,f.b)){t.Fatal("different plan")}
   t.Logf("MA2460 heap mode=%s refs=%d reads=%d stock=%d bounded=%d",f.name,len(got.seqM),len(got.reads),a,b)
  })
 }
}
func TestMA2460PairedPlanner(t *testing.T){
 for _,f:=range []struct { name string;n,w int;b int64 }{
   {"stable",32,1024,64<<20},{"pressure",4093,256,1<<20},{"unique",32768,128,64<<20},
 }{
  dt,ms,at:=ma2460Input(f.name,f.n,f.w,0)
  for rep:=range 5{
   for arm:=range 2{
    which:=(rep+arm)%2
    run:=ma2460Stock;if which==1{run=planWhole}
    b:=testing.Benchmark(func(b *testing.B){
     b.ReportAllocs()
     for b.Loop(){_ = run(dt,ms,at,f.b)}
    })
    t.Logf("MA2460 row mode=%s rep=%d arm=%d ns=%d alloc_bytes=%d allocs=%d",f.name,rep,which,b.NsPerOp(),b.AllocedBytesPerOp(),b.AllocsPerOp())
   }
  }
 }
}
