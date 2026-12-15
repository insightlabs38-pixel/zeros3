package main

import (
 "fmt"
 "runtime"
 "syscall"
 "unsafe"
)

func threadCPU()int64{
 var t syscall.Timespec
 _,_,e:=syscall.RawSyscall(syscall.SYS_CLOCK_GETTIME,3,uintptr(unsafe.Pointer(&t)),0)
 runtime.KeepAlive(&t)
 if e!=0 {panic(e)}
 return t.Sec*1e9+t.Nsec
}
func main(){
 runtime.LockOSThread()
 defer runtime.UnlockOSThread()
 state:=uint64(threadCPU())
 zero,subMillisecond:=0,0
 minimum:=int64(1<<62)
 for range 128{
  begin:=threadCPU()
  for range 200{state=state*1664525+1013904223}
  dt:=threadCPU()-begin
  if dt<0{panic("thread clock reversed")}
  if dt==0{zero++}
  if dt>0&&dt<1000000{subMillisecond++;minimum=min(minimum,dt)}
 }
 fmt.Printf("samples=128 zero=%d sub_millisecond=%d minimum_nonzero_ns=%d sink=%x\n",zero,subMillisecond,minimum,state)
 if subMillisecond<96{panic("clock resolution did not qualify")}
}
