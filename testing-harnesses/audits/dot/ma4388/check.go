package main
import("encoding/binary";"fmt";"reflect";"runtime";"syscall";"testing";"time")
func foldKey4388(i int)(a [32]byte){binary.LittleEndian.PutUint64(a[:],uint64(i));return}
func foldCPU4388(t *testing.T)int64{var r syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{t.Fatal(e)};return r.Utime.Nano()+r.Stime.Nano()}
func TestMA4388FoldScratch(t *testing.T){
 for _,n:=range []int{4,31,511,2047,8191}{
  a:=&authReachCtx{closure:map[[32]byte]authFold{}}
  for i:=n;i>=1;i--{
   f:=authFold{own:[]chunkRef{{SHA256:fmt.Sprintf("%064x",i),Length:int64(i)}}}
   for _,child:=range []int{i*2,i*2+1,i*4+1}{if child<=n{f.bases=append(f.bases,xdBaseRef{SHA:foldKey4388(child)})}}
   a.closure[foldKey4388(i)]=f
  }
  scratch:=&ma4388FoldScratch{}
  for _,root:=range []int{1,2,1,n,1}{
   var want,got []chunkRef
   a.fold(foldKey4388(root),func(v []chunkRef){want=append(want,v...)},map[[32]byte]bool{})
   a.foldWithScratch(foldKey4388(root),func(v []chunkRef){got=append(got,v...)},scratch)
   if !reflect.DeepEqual(want,got){t.Fatal("fold changed",n,root)}
   if len(want)>4096&&scratch.seen!=nil{t.Fatal("retained outlier")}
  }
  rounds:=5
  for round:=range rounds{for j:=range 2{
   arm:=(round+j)&1
   state:=&ma4388FoldScratch{}
   var x,y runtime.MemStats;runtime.ReadMemStats(&x)
   c,now:=foldCPU4388(t),time.Now()
   count:=int64(0)
   want:=func(v []chunkRef){for _,r:=range v{count+=r.Length}}
   for range 75{
    if arm==0{a.fold(foldKey4388(1),want,map[[32]byte]bool{})}else{a.foldWithScratch(foldKey4388(1),want,state)}
   }
   w,cp:=time.Since(now).Nanoseconds(),foldCPU4388(t)-c;runtime.ReadMemStats(&y)
   if count!=75*int64(n*(n+1)/2){t.Fatal("wrong observer census",n,count)}
   t.Logf("MA4388 fold nodes=%d round=%d arm=%d alloc=%d cpu_ns=%d wall_ns=%d",n,round,arm,y.TotalAlloc-x.TotalAlloc,cp,w)
  }}
 }
}
