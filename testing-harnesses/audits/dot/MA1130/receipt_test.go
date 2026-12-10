package main

import (
 "bytes"
 "testing"
)
func TestMA1130ScopedRootCharge(t *testing.T){
 useLooseLayout(t,"exact manifest-backed root-cache charge")
 l:=newAuthLab(t)
 l.s.setRepMode(repModePrefer)
 defer l.close()
 a:=ma1127PublishRoots(t,l.s,16,128)
 read:=gf2SignedReader(t,l);cache:=l.s.repCache()
 cache.mu.Lock();prior:=cache.max;cache.max=4<<20;cache.mu.Unlock()
 defer func(){cache.purge();cache.mu.Lock();cache.max=prior;cache.mu.Unlock()}()
 initial:=l.s.rep.fallbacks.Load()
 for pass:=0;pass<3;pass++{
  for i,x:=range a{
   at:=153+i*3181+pass*11741
   if b:=read(x.key,at,4096);!bytes.Equal(b,x.source[at:at+4096]){t.Fatal("signed root bytes differ",i,pass)}
  }
 }
 cache.mu.Lock()
 var charged int64
 for _,x:=range a{
  e,ok:=cache.roots[x.uuid]
  if !ok||e.cost!=8804{cache.mu.Unlock();t.Fatal("scoped root price not resident",x.key,e.cost)}
  charged+=e.cost
 }
 total:=cache.cost;cache.mu.Unlock()
 if charged!=140864||total>4<<20||l.s.rep.fallbacks.Load()!=initial{t.Fatal("root costs/fallback changed",charged,total)}
 l.verifyOK("scoped root charge native verification")
 const size=8192
 for _,n:=range []int{2,127,1025}{
  d:=&repDesc{Refs:make([]repChunkRef,n),offs:make([]int64,n+1)}
  r:=&repRoot{Descs:map[[32]byte]*repDesc{{}:d}}
  if repCachedRootCharge(r,size)!=6*size+512{t.Fatal("changed ineligible shape",n)}
 }
 t.Logf("signed_ranges=48 roots=16 charge=%d total=%d",charged,total)
}
