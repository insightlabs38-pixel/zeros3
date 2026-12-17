package main

import (
 "bytes"
 "encoding/binary"
 "runtime"
 "reflect"
 "slices"
 "testing"
 "time"
)

type indexShape4550 struct {
 wire []byte
 positions []int
 entries, step int
}

func newIndexShape4550(wire []byte, stride int) indexShape4550 {
 n:=int(binary.LittleEndian.Uint32(wire[8:12]))
 x:=indexShape4550{wire:wire,positions:make([]int,(n+stride-1)/stride),entries:n,step:stride}
 at:=remoteReadIndexHeader+n*remoteReadIndexEntry
 for i:=0;i<n;i++ {
  if i%stride==0 { x.positions[i/stride]=at }
  h:=remoteReadIndexHeader+i*remoteReadIndexEntry
  at+=int(binary.LittleEndian.Uint32(wire[h+12:]))
 }
 return x
}

func (x indexShape4550) find(off uint64) (remoteReadEntry,bool) {
 lo,hi:=0,x.entries
 for lo<hi {
  m:=lo+(hi-lo)/2
  h:=remoteReadIndexHeader+m*remoteReadIndexEntry
  if binary.LittleEndian.Uint64(x.wire[h:])<off{lo=m+1}else{hi=m}
 }
 if lo==x.entries {return remoteReadEntry{},false}
 h:=remoteReadIndexHeader+lo*remoteReadIndexEntry
 if binary.LittleEndian.Uint64(x.wire[h:])!=off{return remoteReadEntry{},false}
 pos:=lo/x.step
 at:=x.positions[pos]
 for i:=pos*x.step;i<lo;i++ {
  j:=remoteReadIndexHeader+i*remoteReadIndexEntry
  at+=int(binary.LittleEndian.Uint32(x.wire[j+12:]))
 }
 n:=int(binary.LittleEndian.Uint32(x.wire[h+12:]))
 return remoteReadEntry{off,x.wire[h+8],x.wire[at:at+n:at+n]},true
}

func compareShape4550(t *testing.T, wire []byte, stock *remoteReadIndex) {
 t.Helper()
 query:=[]uint64{0,^uint64(0)}
 for _,e:=range stock.entries {
  query=append(query,e.off,e.off+1,e.off-1)
 }
 probes:=[]struct{
  stride int
  find func(uint64)(remoteReadEntry,bool)
  owned int
 }{{0,stock.find,cap(stock.entries)*int(reflect.TypeFor[remoteReadEntry]().Size())}}
 for _,step:=range []int{1,4,16}{
  p:=newIndexShape4550(wire,step)
  probes=append(probes,struct{
   stride int
   find func(uint64)(remoteReadEntry,bool)
   owned int
  }{step,p.find,cap(p.positions)*int(reflect.TypeFor[int]().Size())})
  for _,q:=range query{
   a,ok:=stock.find(q); b,got:=p.find(q)
   if ok!=got||a.off!=b.off||a.kind!=b.kind||!bytes.Equal(a.data,b.data)||cap(a.data)!=cap(b.data){t.Fatal("wire-backed parity",step,q)}
  }
 }
 tape:=make([]uint64,16384)
 state:=uint64(990329)
 for i:=range tape{
  state=state*6364136223846793005+1
  tape[i]=query[(state>>32)%uint64(len(query))]
 }
 vals:=make([][]int64,len(probes))
 for r:=0;r<8;r++{
  for i:=range probes{
   ix:=(i+r)%len(probes)
   p:=probes[ix]
   var proof uint64
   begin:=time.Now()
   for j:=0;j<12;j++{
    for _,q:=range tape{
     e,ok:=p.find(q)
     if ok{proof+=uint64(len(e.data))+e.off}
    }
   }
   dt:=time.Since(begin).Nanoseconds()/int64(12*len(tape))
   vals[ix]=append(vals[ix],dt)
   runtime.KeepAlive(proof)
   if proof==0 {t.Fatal("missing reads")}
  }
 }
 for i,p:=range probes{
  slices.Sort(vals[i])
  t.Logf("MA4550 stride=%d owned=%d wire=%d exact_queries=%d timed_lookup_ns=%v median_ns=%d",p.stride,p.owned,len(wire),len(query),vals[i],(vals[i][3]+vals[i][4])/2)
 }
}
