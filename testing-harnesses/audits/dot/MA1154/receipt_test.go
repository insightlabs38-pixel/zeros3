package main

import (
 "bytes"
 "maps"
 "runtime"
 "slices"
 "sync/atomic"
 "syscall"
 "testing"
)

var ma1154Mode atomic.Int32
var ma1154Channels,ma1154Workers atomic.Int64

func ma1154CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestMA1154AuthoritySignedPrefetch(t *testing.T){
 defer ma1154Mode.Store(0)
 l:=authHistoryLab(t,70,4,3<<20)
 defer l.close()
 l.migrate(AuthPolicy{AllowDelta:true,NoReadCost:true})
 l.reclaim()
 defer func(v bool){authPrefetch=v}(authPrefetch)
 authPrefetch=true
 if !l.s.ccache.enabled(){t.Fatal("fixture requires chunk cache")}
 keys:=slices.Sorted(maps.Keys(l.want))
 read:=gf2SignedReader(t,l)
 fallback:=l.s.auth.fallbacks.Load()
 var coldWorkers,warmHits int64
 for _,cold:=range []bool{false,true}{
  for r,order:=range [4][4]int32{{0,1,2,3},{1,2,3,0},{2,3,0,1},{3,0,1,2}}{
   for _,mode:=range order{
    ma1154Mode.Store(mode)
    l.s.ccache.purge()
    check:=func(k string,off,n int){
     d:=l.want[k]
     if b:=read(k,off,n);!bytes.Equal(b,d[off:off+n]){t.Fatal("signed data mismatch",k,off,n)}
    }
    for _,k:=range keys{check(k,0,min(2<<20,len(l.want[k])))}
    runtime.GC()
    var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    initial:=l.s.ccache.stats()
    makes,workers:=ma1154Channels.Load(),ma1154Workers.Load()
    cpu:=ma1154CPU()
    for i:=0;i<32;i++{
     if cold{l.s.ccache.purge()}
     k:=keys[i%len(keys)]
     n:=1<<20
     if i%4==0{n=4096}
     size:=len(l.want[k])
     off:=(7919*r+9419*i)%(size-n)
     check(k,off,n)
    }
    cpu=ma1154CPU()-cpu
    runtime.ReadMemStats(&b)
    st:=l.s.ccache.stats()
    if cold{coldWorkers+=ma1154Workers.Load()-workers}else{warmHits+=st.Hits-initial.Hits}
    t.Logf("cold=%v round=%d variant=%d signed=32 cpu=%d alloc=%d channels=%d workers=%d hits=%d misses=%d",cold,r,mode,cpu,b.TotalAlloc-a.TotalAlloc,ma1154Channels.Load()-makes,ma1154Workers.Load()-workers,st.Hits-initial.Hits,st.Misses-initial.Misses)
   }
  }
 }
 ma1154Mode.Store(0)
 if l.s.auth.fallbacks.Load()!=fallback || coldWorkers==0 || warmHits==0{t.Fatal("authority/workload route missing",coldWorkers,warmHits)}
 l.verifyOK("latest authority prefetch micro changes")
}
