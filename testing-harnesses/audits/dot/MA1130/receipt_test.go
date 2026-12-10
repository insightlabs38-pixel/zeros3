package main

import (
 "bytes"
 "fmt"
 "os"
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
 single:=&repDesc{Refs:make([]repChunkRef,128),offs:make([]int64,129)}
 many:=&repRoot{Descs:map[[32]byte]*repDesc{{}:single,{1}:single}}
 if repCachedRootCharge(many,size)!=6*size+512{t.Fatal("changed multi-descriptor pricing")}
 if repCachedRootCharge(&repRoot{Descs:map[[32]byte]*repDesc{{}:single}},1024)!=6656{t.Fatal("changed small wire pricing")}
 t.Logf("signed_ranges=48 roots=16 charge=%d total=%d",charged,total)
}

func TestMA1130GuardedFamilies(t *testing.T){
 useLooseLayout(t,"check actual descriptor size boundaries on signed manifest ranges")
 for _,n:=range []int{127,128,256,512,513,1024}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   l:=newAuthLab(t)
   l.s.setRepMode(repModePrefer)
   defer l.close()
   x:=ma1127PublishRoots(t,l.s,1,n)[0]
   read:=gf2SignedReader(t,l)
   fallback:=l.s.rep.fallbacks.Load()
   for _,pos:=range []int{13,4095,len(x.source)/2+7,len(x.source)-4096}{
    if y:=read(x.key,pos,4096);!bytes.Equal(y,x.source[pos:pos+4096]){t.Fatal("range bytes changed",n,pos)}
   }
   st,e:=os.Stat(l.s.repRootPath(x.uuid));mustOK(t,e)
   stock:=6*st.Size()+512
   c:=l.s.repCache()
   c.mu.Lock();entry,ok:=c.roots[x.uuid];c.mu.Unlock()
   if !ok||l.s.rep.fallbacks.Load()!=fallback{t.Fatal("not the intended native root route",n)}
   wants:=n>=128&&n<=512
   if wants&&(entry.cost>=stock||entry.cost<=0)||!wants&&entry.cost!=stock{t.Fatal("wrong guard charge",n,entry.cost,stock)}
   l.verifyOK("guarded root family")
   t.Logf("refs=%d signed=4 stock=%d applied=%d",n,stock,entry.cost)
  })
 }
}
