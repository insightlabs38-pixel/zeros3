package main
import("bytes";"crypto/sha256";"fmt";"os";"path/filepath";"runtime";"sync/atomic";"syscall";"testing";"time")
var ma1197Stack atomic.Bool
func ma1197CPU() int64 {
 var ru syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&ru);e!=nil{panic(e)}
 return (ru.Utime.Sec+ru.Stime.Sec)*1000000000+(ru.Utime.Usec+ru.Stime.Usec)*1000
}
func TestMA1197DiskFrameExact(t *testing.T){
 for _,n:=range []int{16,768}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   inputs:=make([][]byte,n)
   for i:=range inputs{inputs[i]=genRandomBytes(int64(119700+i),int(remotePageBytes))}
   inputs[n-1]=inputs[n-1][:911]
   var fingerprint [32]byte
   for pair:=0;pair<7;pair++{for arm:=0;arm<2;arm++{
    stack:=(pair+arm)%2!=0;ma1197Stack.Store(stack)
    dir,e:=os.MkdirTemp(t.TempDir(),"slots");mustOK(t,e)
    stats:=new(remoteStats)
    c:=openRemoteDiskCache(dir,32<<20,stats);if c==nil{t.Fatal("cache open failed")}
    var a,b runtime.MemStats;runtime.GC();runtime.ReadMemStats(&a)
    start:=time.Now();cpuStart:=ma1197CPU()
    for i,data:=range inputs{c.put("fixture.rpc",int64(i),data)}
    cpu,wall:=ma1197CPU()-cpuStart,time.Since(start)
    runtime.ReadMemStats(&b)
    if stats.DiskWrites.Load()!=int64(n)||stats.DiskEvictions.Load()!=0{t.Fatal("write/eviction mismatch",stats.DiskWrites.Load(),stats.DiskEvictions.Load())}
    c.close()
    wire,e:=os.ReadFile(filepath.Join(dir,"fixture.rpc"));mustOK(t,e)
    digest:=sha256.Sum256(wire)
    if pair==0&&arm==0{fingerprint=digest}else if digest!=fingerprint{t.Fatal("different cache file wire bytes")}
    c=openRemoteDiskCache(dir,32<<20,stats)
    for _,i:=range []int{0,n/2,n-1}{
     got,ok:=c.get("fixture.rpc",int64(i),len(inputs[i]))
     if !ok||!bytes.Equal(got,inputs[i]){t.Fatal("cache round trip",i)}
    }
    c.close();mustOK(t,os.RemoveAll(dir))
    t.Logf("pages=%d pair=%d stack=%t cpu=%d wall=%d alloc=%d mallocs=%d file_sha=%x",n,pair,stack,cpu,wall,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,digest)
   }}
  })
 }
 ma1197Stack.Store(true)
 t.Cleanup(func(){ma1197Stack.Store(false)})
 for _,tc:=range []struct{name string;fn func(*testing.T)}{{"restart",TestDF23DiskCacheRestart},{"eviction",TestDF23DiskCacheEviction},{"torn",TestDF23DiskCacheTorn},{"corruption",TestDF23DiskCacheCorruption}}{t.Run(tc.name,tc.fn)}
}
