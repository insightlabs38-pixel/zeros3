package main

import (
 "sync"
 "testing"
)

func TestMA2428WideTotalsConcurrentReplacement(t *testing.T) {
 s:=ma2421Store(2,128)
 q:=statsScope{bucket:"bucket01",key:"prefix1/key-00000001"}
 oldN,oldBytes:=s.statsMultipartTotals(q)
 if oldN!=1{t.Fatal("incorrect fixture",oldN)}
 u:=s.uploads["00000001"]
 base:=u.parts[87]
 high:=&multipartPart{partNumber:87,size:base.size+100007}
 start:=make(chan struct{})
 errs:=make(chan int64,1)
 var wg sync.WaitGroup
 wg.Add(2)
 go func(){
  defer wg.Done()
  <-start
  for i:=range 1000 {
   next:=base;if i%2==1{next=high}
   s.mu.Lock();u.parts[87]=next;s.mu.Unlock()
  }
 }()
 go func(){
  defer wg.Done()
  <-start
  for range 600 {
   n,z:=s.statsMultipartTotals(q)
   if n!=1 || (z!=oldBytes&&z!=oldBytes+100007){errs<-z;return}
  }
 }()
 close(start);wg.Wait();close(errs)
 if z,ok:=<-errs;ok{t.Fatal("non-atomic captured totals",z)}
}
