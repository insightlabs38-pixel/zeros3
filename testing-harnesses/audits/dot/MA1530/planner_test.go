package planner

import(
 "crypto/sha256"
 "fmt"
 "math/rand/v2"
 "reflect"
 "slices"
 "testing"
 "time"
)

func fixture(n int,layout string, seed uint64)([]offloadMember,RemoteOffloadOptions){
 r:=rand.New(rand.NewPCG(1530,seed))
 now:=time.Unix(123456789,0)
 var pool [128]string
 for i:=range pool{pool[i]=fmt.Sprintf("%x",sha256.Sum256(fmt.Appendf(nil,"owner-%d",i)))}
 a:=make([]offloadMember,n)
 for i:=range a {
  id:=fmt.Sprintf("%x",sha256.Sum256(fmt.Appendf(nil,"pack-%d",i)))
  ns:=r.Int64N(7200)
  size:=int64(65536+r.IntN(65536))
  cohort:=pool[0]
  if layout!="one"{cohort=pool[r.IntN(len(pool))]}
  if layout=="mixed"&&i%3==1{size+=1<<20}
  if layout=="same-time"{ns=0}
  a[i]=offloadMember{packInfo{id:id,path:"/pack/"+id,size:size},now.Add(time.Duration(ns)*time.Second),cohort}
 }
 opt:=RemoteOffloadOptions{BundleBelow:1<<20,BundleTarget:8<<20,BundleSpan:time.Hour}
 if layout=="standalone"{opt.BundleBelow=0}
 return a,opt
}

func TestExactGroups(t *testing.T){
 for _,n:=range []int{0,1,9,158,512,4096}{
  for _,l:=range []string{"one","mixed","many","same-time","standalone"}{
   for seed:=range 4{
    a,o:=fixture(n,l,uint64(seed))
    want:=planRemoteObjects(slices.Clone(a),o)
    for id,f:=range []func([]offloadMember,RemoteOffloadOptions)[][]offloadMember{planShort,planSlab}{
     input:=slices.Clone(a)
     got:=f(input,o)
     if !reflect.DeepEqual(got,want){t.Fatal(n,l,seed,id)}
     if len(input)>0{input[0].info.id="mutation-test"}
     if !reflect.DeepEqual(got,want){t.Fatal("plan aliases input",n,l,id)}
    }
   }
  }
 }
}

var sink [][]offloadMember

func BenchmarkExactGroups(b *testing.B){
 for _,n:=range []int{64,16384}{
  for _,l:=range []string{"one","mixed","many","same-time","standalone"}{
   a,o:=fixture(n,l,41)
   scratch:=make([]offloadMember,n)
   for arm,f:=range []func([]offloadMember,RemoteOffloadOptions)[][]offloadMember{planRemoteObjects,planShort,planSlab}{
    b.Run(fmt.Sprintf("%d/%s/%d",n,l,arm),func(b *testing.B){
     b.ReportAllocs()
     for b.Loop(){
      b.StopTimer()
      copy(scratch,a)
      b.StartTimer()
      sink=f(scratch,o)
     }
    })
   }
  }
 }
}
