package main

import (
 "fmt"
 "sync"
 "testing"
 "time"
)

func TestLR77Screen(t *testing.T) {
 config125(t,8<<20)
 for _, name := range []string{"deflate","raw","loose"} {
  f:=pipeFixture125(t,name)
  before:=lr77Runs.Load()
  start:=time.Now()
  var peak int64
  for _,r:=range [][2]int64{{0,int64(len(f.body))-1},{197,int64(len(f.body))-579},{31,90101}}{
   p:=f.reader(t,r[0],r[1])
   peak=max(peak,take125(t,f,p,r[0],r[1],true))
  }
  if name=="deflate"&&lr77Mode!="off"&&lr77Runs.Load()==before{t.Fatal("no helper executed")}
  fmt.Printf("SCREEN\t%s\t%s\t%d\t%d\t%d\t%d\t%d\n",lr77Mode,name,peak,f.s.packTrace.ReadAts.Load(),f.s.packTrace.StoredBytes.Load(),lr77Runs.Load()-before,time.Since(start).Nanoseconds())
 }
}

func TestLR77Concurrent(t *testing.T) {
 config125(t,8<<20)
 f:=pipeFixture125(t,"deflate")
 var wg sync.WaitGroup
 for i:=range 6 {wg.Go(func(){
  lo:=int64(i*137)
  hi:=int64(len(f.body)-i*433-1)
  p:=f.s.newStreamReader(f.m,byteRange{lo,hi})
  defer p.close()
  n:=lo
  for n<=hi {
   v,e:=p.next()
   if e!=nil||len(v)==0||n+int64(len(v))>hi+1{t.Errorf("stream %d: %v",i,e);return}
   for j,b:=range v{if b!=f.body[n+int64(j)]{t.Errorf("stream %d byte mismatch",i);return}}
   n+=int64(len(v))
  }
 })}
 wg.Wait()
 if f.s.pipeStreams.Load()!=0{t.Fatal("stream slot leak")}
 fmt.Printf("CONCURRENT\t%s\t%d\t%d\t%d\n",lr77Mode,f.s.packTrace.ReadAts.Load(),f.s.packTrace.StoredBytes.Load(),lr77Grants.Load())
}
