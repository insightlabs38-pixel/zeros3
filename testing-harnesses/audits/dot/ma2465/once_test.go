package main
import("math/rand";"reflect";"testing")
func ma2465Input(mode string,objects int,seed int64)(*digestTable,[]wholeMember,[]packLoc) {
 r:=rand.New(rand.NewSource(seed))
 t:=&digestTable{lens:make([]int64,objects*3+1)}
 for i:=range t.lens{t.lens[i]=1+int64((i%47)*4096)}
 m:=make([]wholeMember,objects)
 at:=make([]packLoc,objects)
 for i:=range m{
  at[i]=packLoc{int32(r.Intn(13)),uint64(r.Intn(25))}
  switch mode {
   case "unique":m[i].refs=[]uint32{uint32(i*3),uint32(i*3+1),uint32(i*3+2)}
   case "shared":m[i].refs=[]uint32{0,uint32(i*3+1),uint32(i*3+2),0}
   case "near-unique":
     c:=uint32(i*3);if i%7<=1{c=uint32((i-i%7)*3)}
     m[i].refs=[]uint32{c,uint32(i*3+1),uint32(i*3+2)}
   default:
    m[i].refs=make([]uint32,1+r.Intn(8))
    for j:=range m[i].refs{m[i].refs[j]=uint32(r.Intn(len(t.lens)))}
  }
 }
 return t,m,at
}
func TestMA2465OnceExact(t *testing.T){
 for i:=range 240{
  dt,m,at:=ma2465Input("random",i%59,int64(i))
  for _,b:=range []int64{0,1<<10,1<<15,1<<19,64<<20}{
   a,c:=planWhole(dt,m,at,b),ma2465Once(dt,m,at,b)
   if !reflect.DeepEqual(a,c){t.Fatal("changed plan",i,b)}
  }
 }
 for _,mode:=range []string{"unique","near-unique","shared"}{
  dt,m,at:=ma2465Input(mode,32768,0)
  a,c:=planWhole(dt,m,at,1<<20),ma2465Once(dt,m,at,1<<20)
  if !reflect.DeepEqual(a,c){t.Fatal("changed wide plan",mode)}
 }
}
func TestMA2465Method(t *testing.T){
 for _,mode:=range []string{"unique","near-unique","shared"}{
  for _,n:=range []int{64,32768}{
   dt,m,at:=ma2465Input(mode,n,0)
   for rep:=range 4{for j:=range 3{
    arm:=(rep+j)%3;fn:=planWhole;if arm==2{fn=ma2465Once}
    b:=testing.Benchmark(func(b *testing.B){b.ReportAllocs();for b.Loop(){_ = fn(dt,m,at,1<<20)}})
    t.Logf("MA2465 row mode=%s members=%d rep=%d arm=%d ns=%d bytes=%d allocs=%d",mode,n,rep,arm,b.NsPerOp(),b.AllocedBytesPerOp(),b.AllocsPerOp())
   }}
  }
 }
}
