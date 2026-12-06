package main

import (
 "fmt"
 "runtime"
 "sync"
 "testing"
)
func TestMA127Live(t *testing.T){
 const count=48
 scoped := func(mode string){
  runtime.GC()
  var before,after runtime.MemStats
  runtime.ReadMemStats(&before)
  c:=make([]*packCompressor,count)
  for i:=range c{
   c[i]=ma127Worker(mode)
   // Retain worker state; do not retain outputs that are valid only
   // until the next operation on this worker.
   for j:=range 5{ _,_=c[i].encode(ma127Input(i+j,768)) }
  }
  runtime.GC();runtime.ReadMemStats(&after)
  ready:=0
  for _,v:=range c{if v.fw!=nil{ready++}}
  runtime.KeepAlive(c)
  fmt.Printf("LIVE127\t%s\t%d\t%d\t%d\n",mode,count,ready,int64(after.HeapAlloc)-int64(before.HeapAlloc))
 }
 scoped("small")
}
func TestMA127SharedContext(t *testing.T){
 const count=16
 maker:=ma127Worker("preset")
 d:=maker.blk
 var wg sync.WaitGroup
 for i:=range count{wg.Go(func(){
  c:=newPackCompressor();c.blk=d;c.preset=true
  v:=ma127Input(i+73,768)
  _,_=c.encode(v)
  if d.deflateContext()==nil{t.Error("prepared context not initialized")}
 })}
 wg.Wait()
}
