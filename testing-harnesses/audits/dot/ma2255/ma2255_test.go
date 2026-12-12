//go:build linux

package main

import(
 "crypto/sha256"
 "fmt"
 "math/rand/v2"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)

func ma2255CPU()int64{
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA2255OffloadPlanGroupMaterialization(t *testing.T){
 defer ma2255PlanMode.Store(0)
 for _,shape:=range []string{"unique","mixed","dense","small"}{
  t.Run(shape,func(t *testing.T){
   const n=4096
   input:=make([]offloadMember,n)
   rng:=rand.New(rand.NewPCG(551,2255))
   for i:=range input{
    id:=fmt.Sprintf("%x",sha256.Sum256(fmt.Append(nil,i)))
    cohort:=""
    size:=int64(2300000+rng.IntN(2200000))
    switch shape{
    case "unique":cohort=fmt.Sprintf("key-%04x",i)
    case "mixed":cohort=fmt.Sprintf("key-%02x",rng.IntN(128));if i%3!=0{size=int64(300000+rng.IntN(1000000))}
    case "dense":cohort="shared";if rng.IntN(10)!=0{size=int64(300000+rng.IntN(1000000))}
    case "small":cohort=fmt.Sprintf("key-%x",rng.IntN(4));size=int64(300000+rng.IntN(500000))
    }
    input[i]=offloadMember{info:packInfo{id:id,size:size,tier:tierCold},mod:time.Unix(int64(utcBase+rng.IntN(120)),0),cohort:cohort}
   }
   const reps=7
   opts:=DefaultRemoteOffloadOptions();opts.BundleBelow=2<<20;opts.BundleTarget=4<<20
   var base [32]byte
   for rep:=range reps{
    for arm:=range 4{
     mode:=(arm+rep)%4;ma2255PlanMode.Store(int32(mode))
     in:=slices.Clone(input)
     runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before)
     start:=ma2255CPU()
     groups:=planRemoteObjects(in,opts)
     cpu:=ma2255CPU()-start;runtime.ReadMemStats(&after)
     hash:=sha256.New()
     single,pack:=0,0
     for _,g:=range groups{
      if len(g)==1{single++}
      pack+=len(g)
      hash.Write([]byte{byte(len(g))})
      for _,p:=range g{hash.Write([]byte(p.info.id))}
     }
     digest:=[32]byte(hash.Sum(nil))
     if rep==0&&arm==0{base=digest}
     if base!=digest||pack!=n{t.Fatal("sorting or exact grouping changed",shape,rep,mode)}
     t.Logf("MA2255 row shape=%s rep=%d mode=%d groups=%d single=%d cpu=%d alloc=%d allocs=%d digest=%x",shape,rep,mode,len(groups),single,cpu,after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs,digest)
    }
   }
  })
 }
}

const utcBase=1797020000
