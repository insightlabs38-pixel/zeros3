package main

import (
 "crypto/sha256"
 "fmt"
 "math/rand/v2"
 "runtime"
 "slices"
 "sync"
 "syscall"
 "testing"
 "time"
)

type ma1995Key struct{path,sha string}
type ma1995Val struct{key ma1995Key; bytes int64; id int}
type ma1995Answer struct{hit bool; victim int}
type ma1995Slice struct{
 sync.Mutex
 m map[ma1995Key]ma1995Val
 order []ma1995Key
 used,limit int64
}
func(s *ma1995Slice)touch(v ma1995Val)ma1995Answer{
 s.Lock();defer s.Unlock()
 if _,ok:=s.m[v.key];ok{
  i:=slices.Index(s.order,v.key)
  s.order=append(slices.Delete(s.order,i,i+1),v.key)
  return ma1995Answer{true,-1}
 }
 s.m[v.key]=v;s.order=append(s.order,v.key);s.used+=v.bytes
 out:=ma1995Answer{false,-1}
 for s.used>s.limit&&len(s.order)>1{
  k:=s.order[0];s.order=s.order[1:];p:=s.m[k]
  s.used-=p.bytes;delete(s.m,k)
  out.victim=(out.victim+1)*65537+p.id
 }
 return out
}
type ma1995Node struct{v ma1995Val;prev,next *ma1995Node}
type ma1995List struct{
 sync.Mutex
 m map[ma1995Key]*ma1995Node
 root ma1995Node
 free []*ma1995Node
 used,limit int64
}
func(s *ma1995List)unlink(p *ma1995Node){p.prev.next,p.next.prev=p.next,p.prev}
func(s *ma1995List)append(p *ma1995Node){
 p.prev,p.next=s.root.prev,&s.root
 p.prev.next,s.root.prev=p,p
}
func(s *ma1995List)touch(v ma1995Val)ma1995Answer{
 s.Lock();defer s.Unlock()
 if p:=s.m[v.key];p!=nil{
  if p.next!=&s.root{s.unlink(p);s.append(p)}
  return ma1995Answer{true,-1}
 }
 var p *ma1995Node
 if k:=len(s.free);k>0{p=s.free[k-1];s.free[k-1]=nil;s.free=s.free[:k-1]
 }else{p=new(ma1995Node)}
 p.v=v;s.m[v.key]=p;s.append(p);s.used+=v.bytes
 out:=ma1995Answer{false,-1}
 for s.used>s.limit&&len(s.m)>1{
  old:=s.root.next
  s.unlink(old);delete(s.m,old.v.key);s.used-=old.v.bytes
  out.victim=(out.victim+1)*65537+old.v.id
  *old=ma1995Node{}
  if len(s.free)<8{s.free=append(s.free,old)}
 }
 return out
}
func ma1995CPU()time.Duration{var r syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)};return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
func TestMA1995RemoteIndexLRUReplay(t *testing.T){
 for _,capN:=range []int{16,256,2048,8192}{
  const unit=4096
  vals:=make([]ma1995Val,capN*2+1)
  for i:=range vals{
   p:=fmt.Sprintf("tiers/cold/pack-%08d",i)
   h:=sha256.Sum256([]byte(p))
   vals[i]=ma1995Val{ma1995Key{p,fmt.Sprintf("%x",h)},int64(unit-(i%7)*64),i}
  }
  for _,pattern:=range []string{"hot","uniform","churn"}{
   n:=32768;if capN==8192{n=16384}
   q:=make([]int,n)
   rng:=rand.New(rand.NewPCG(uint64(capN),7801))
   for i:=range q{
    switch pattern{
    case "hot":q[i]=i%max(1,capN/8)
    case "uniform":q[i]=rng.IntN(capN)
    case "churn":q[i]=rng.IntN(len(vals))
    }
   }
   var ref []ma1995Answer
   var refFinal []ma1995Key
   var refUsed int64
   for p:=range 4{for step:=range 2{
    next:=(p+step)%2!=0
    var a,b runtime.MemStats
    s:=&ma1995Slice{m:make(map[ma1995Key]ma1995Val,capN),limit:int64(capN*unit)}
    z:=&ma1995List{m:make(map[ma1995Key]*ma1995Node,capN),limit:s.limit}
    z.root.prev,z.root.next=&z.root,&z.root
    for i:=range capN{if next{z.touch(vals[i])}else{s.touch(vals[i])}}
    var hits int
    got:=make([]ma1995Answer,len(q))
    runtime.GC();runtime.ReadMemStats(&a);cpu:=ma1995CPU()
    for i,x:=range q{
     if next{got[i]=z.touch(vals[x])}else{got[i]=s.touch(vals[x])}
     if got[i].hit{hits++}
    }
    dt:=ma1995CPU()-cpu;runtime.ReadMemStats(&b)
    var final []ma1995Key; var used int64
    if next{for p:=z.root.next;p!=&z.root;p=p.next{final=append(final,p.v.key)};used=z.used
    }else{final=slices.Clone(s.order);used=s.used}
    if p==0&&step==0{ref,refFinal,refUsed=got,final,used
    }else if used!=refUsed||!slices.Equal(got,ref)||!slices.Equal(final,refFinal){t.Fatal("exact replacement order differed",capN,pattern)}
    t.Logf("MA1995 row cap=%d pattern=%s pair=%d next=%t touches=%d hits=%d cpu_ns=%d alloc=%d",capN,pattern,p,next,n,hits,dt.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
   }}
  }
 }
}
