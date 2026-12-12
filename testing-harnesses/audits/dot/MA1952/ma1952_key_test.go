//go:build linux

package main

import (
 "crypto/sha256"
 "encoding/binary"
 "math"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)
func ma1952CPU(t *testing.T)int64{
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{t.Fatal(e)}
 return r.Utime.Nano()+r.Stime.Nano()
}
func TestMA1952ShortlistKeyStreaming(t *testing.T){
 for _,fixture:=range []struct{
  name string
  rows,cands,probes int
 }{
  {"small",128,4,4096},{"mid",2048,12,1024},{"wide",16384,28,256},{"unequal-slice",2048,12,256},
 }{
 t.Run(fixture.name,func(t *testing.T){
  var g rgGraph
  g.pc=&rgPlanCache{}
  g.pc.params['D']=sha256.Sum256([]byte("existing exact shortlist cache domain"))
  g.nodes=make([]*rgNode,128)
  for i:=range g.nodes{
   g.nodes[i]=&rgNode{}
   var b [8]byte;binary.LittleEndian.PutUint64(b[:],uint64(i))
   g.nodes[i].sha=sha256.Sum256(b[:])
   g.nodes[i].size=int64(i)*649313+1
  }
  g.nodes[1].size=math.MinInt64
  inputs:=make([][]rsCand,32)
  for i:=range inputs{
   share:=make([]int32,fixture.rows)
   for j:=range share{
    share[j]=int32((i+j*31)%50)
    if (i+j)%37==0{share[j]=math.MaxInt32}
    if (i+j)%41==0{share[j]=math.MinInt32}
   }
   for j:=range fixture.cands{
    c:=rsCand{u:int32(j),lvl:uint8(i+j),cov:int64(1+i)*int64(j+1)*4033,w:int64(1)<<((i+j)%47),bits:make([]uint64,(fixture.rows+63)/64),share:share}
    for k:=range c.bits{c.bits[k]=uint64(1+i+j*19+k*13)*0x9e3779b97f4a7c15}
    if fixture.name=="unequal-slice" && j%5==0{c.share=slices.Clone(share);c.share[7]+=3}
    inputs[i]=append(inputs[i],c)
   }
  }
  exact:=make([][32]byte,len(inputs))
  for i,c:=range inputs{exact[i]=g.shortlistKeyMaterialized(int32(i),c)}
  for rep:=range 6{
   for step:=range 2{
    mode:=(rep+step)%2
    runtime.GC()
    var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    c:=ma1952CPU(t);now:=time.Now()
    for j:=range fixture.probes{
     i:=j%len(inputs)
     var k [32]byte
     if mode==0{k=g.shortlistKeyMaterialized(int32(i),inputs[i])}else{k=g.shortlistKey(int32(i),inputs[i])}
     if k!=exact[i]{t.Fatal("cache digest changed",mode,i)}
    }
    cpu:=ma1952CPU(t)-c;wall:=time.Since(now);runtime.ReadMemStats(&b)
    t.Logf("MA1952 row lane=%s mode=%d rep=%d features=%d candidates=%d keys=%d alloc=%d cpu_ns=%d wall_ns=%d",fixture.name,mode,rep,fixture.rows,fixture.cands,fixture.probes,b.TotalAlloc-a.TotalAlloc,cpu,wall.Nanoseconds())
   }
  }
 })
 }
}
