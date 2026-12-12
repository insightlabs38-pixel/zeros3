package main

import (
 "cmp"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "math/rand/v2"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)

func ma1990MemberLookup(have,wanted []remoteBundleMember,ordinal bool)(int,bool){
 if ordinal && len(have)>=64 && len(wanted)>=32{
  for i:=1;i<len(have);i++{
   if have[i-1].Offset>=have[i].Offset{ordinal=false;break}
  }
 }else{ordinal=false}
 for i, p:=range wanted{
  if ordinal{
   j,ok:=slices.BinarySearchFunc(have,p.Offset,func(p remoteBundleMember, off int64)int{
    return cmp.Compare(p.Offset,off)
   })
   if !ok||have[j]!=p{return i,false}
  }else if !slices.Contains(have,p){return i,false}
 }
 return len(wanted),true
}
func ma1990CPU()time.Duration{
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return time.Duration(r.Utime.Nano()+r.Stime.Nano())
}
func TestMA1990BundleTrailerMembership(t *testing.T){
 for _,n:=range []int{8,63,96,384,2048,6144}{
  var off int64
  members:=make([]remoteBundleMember,n)
  for i:=range members{
   id:=sha256.Sum256(fmt.Appendf(nil,"ordinary distinct fixture pack marker %d",i))
   size:=int64(1273+i%53)
   members[i]=remoteBundleMember{ID:fmt.Sprintf("%x",id),Offset:off,Size:size};off+=size
  }
  rng:=rand.New(rand.NewPCG(6141513,uint64(n)))
  shuffled:=slices.Clone(members)
  rng.Shuffle(len(shuffled),func(i,j int){shuffled[i],shuffled[j]=shuffled[j],shuffled[i]})
  sortedRaw,e:=json.Marshal(remoteBundleTrailer{Members:members});if e!=nil{t.Fatal(e)}
  shuffledRaw,e:=json.Marshal(remoteBundleTrailer{Members:shuffled});if e!=nil{t.Fatal(e)}
  if len(sortedRaw)>1<<20-16||len(shuffledRaw)>1<<20-16{t.Fatal("fixture does not fit actual trailer suffix",len(sortedRaw))}
  for _,cfg:=range []struct{name string; raw []byte; want []remoteBundleMember}{
   {"sorted-all",sortedRaw,shuffled},{"sorted-sparse",sortedRaw,shuffled[:max(1,n/16)]},
   {"shuffled",shuffledRaw,members},
  }{
   reps:=max(5,min(5000,300000/max(n*n,1)))
   for rep:=range 4{for step:=range 2{
    next:=(rep+step)%2!=0
    runtime.GC()
    var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    begin:=ma1990CPU()
    for range reps{
     var tr remoteBundleTrailer
     if e:=json.Unmarshal(cfg.raw,&tr);e!=nil{t.Fatal(e)}
     if k,ok:=ma1990MemberLookup(tr.Members,cfg.want,next);!ok||k!=len(cfg.want){
      t.Fatal("exact record membership not preserved",k,n)
     }
    }
    cpu:=ma1990CPU()-begin;runtime.ReadMemStats(&b)
    t.Logf("MA1990 row %s n=%d wanted=%d reps=%d next=%t pair=%d json=%d cpu_each=%.1f alloc_each=%.1f",cfg.name,n,len(cfg.want),reps,next,rep,len(cfg.raw),float64(cpu.Nanoseconds())/float64(reps),float64(b.TotalAlloc-a.TotalAlloc)/float64(reps))
   }}
  }
 }
}
