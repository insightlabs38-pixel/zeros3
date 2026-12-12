package main

import (
 "context"
 "fmt"
 "runtime"
 "syscall"
 "testing"
 "time"
)
func ma1989CPU()time.Duration{
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return time.Duration(r.Utime.Nano()+r.Stime.Nano())
}
func TestMA1989ManagedVerifyTailIntegration(t *testing.T){
 r:=newDF22Remote(t)
 for _,cfg:=range []struct{name string; n int; below int64}{
  {"ordinary",12,0},{"bundle",32,4<<20},
 }{
  t.Run(cfg.name,func(t *testing.T){
   dir,_:=df38Setup(t,r,fmt.Sprintf("verify-tail-%s",cfg.name),cfg.n,cfg.below)
   rs,e:=remoteStoreFor(dir);if e!=nil{t.Fatal(e)}
   objs,e:=imageRemoteInventory(dir);if e!=nil{t.Fatal(e)}
   if len(objs)<2{t.Fatal("need multiple actual remote objects")}
   var want int64
   for _,o:=range objs{
    if (o.entry.Kind==2)!=(cfg.below!=0){t.Fatalf("unexpected kind %d",o.entry.Kind)}
    want+=o.entry.Size
   }
   for p:=range 6{for k:=range 2{
    use:=(p+k)%2!=0
    runtime.GC()
    var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    snap:=rs.snapshot()
    c:=ma1989CPU();start:=time.Now()
    var n int64; var err error
    if use{n,err=verifyRemoteObjects(context.Background(),rs,objs)}else{n,err=ma1989StockVerifyRemoteObjects(context.Background(),rs,objs)}
    elapsed,cpu:=time.Since(start),ma1989CPU()-c
    runtime.ReadMemStats(&b)
    after:=rs.snapshot()
    if n!=want||err!=nil||after.Gets-snap.Gets!=int64(len(objs))||after.GetBytes-snap.GetBytes!=want{
     t.Fatalf("exact remote verification: %d wanted %d, %v",n,want,err)
    }
    t.Logf("MA1989 row %s pair=%d candidate=%t wire=%d gets=%d cpu_ns=%d wall_ns=%d process_alloc=%d",cfg.name,p,use,n,len(objs),cpu.Nanoseconds(),elapsed.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
   }}
  })
 }
}
