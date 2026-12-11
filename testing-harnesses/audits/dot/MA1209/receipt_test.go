package main
import("bytes";"runtime";"sync/atomic";"syscall";"testing";"time")
var ma1209Stack atomic.Bool
func ma1209CPU()int64{
 var r syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA1209ProbeKernel(t *testing.T){
 const n=512
 for _,lane:=range []string{"empty-file","missing-name","sparse","dense"}{
  t.Run(lane,func(t *testing.T){
   dir:=t.TempDir();stats:=new(remoteStats)
   c:=openRemoteDiskCache(dir,32<<20,stats);if c==nil{t.Fatal("open")}
   // Record a far out slot to ensure the holes are inside an existing
   // sparse file. A second name is entirely absent.
   c.put("slots.rpc",n+3,genRandomBytes(201,192))
   inputs:=map[int64][]byte{}
   for j:=int64(0);j<n;j++{
    if lane=="dense"||lane=="sparse"&&j%8==0{
     page:=genRandomBytes(120900+j,int(remotePageBytes))
     if j==n-1{page=page[:977]}
     inputs[j]=page;c.put("slots.rpc",j,page)
    }
   }
   c.close()
   name:="slots.rpc";if lane=="missing-name"{name="does-not-exist.rpc"}
   for pair:=0;pair<7;pair++{for arm:=0;arm<2;arm++{
    reuse:=(pair+arm)%2!=0
    c=openRemoteDiskCache(dir,32<<20,stats);if c==nil{t.Fatal("reopen")}
    var work []byte;var p *[]byte;if reuse{p=&work}
    var a,b runtime.MemStats;runtime.GC();runtime.ReadMemStats(&a)
    t0,tcpu:=time.Now(),ma1209CPU()
    h,m:=stats.DiskHits.Load(),stats.DiskMisses.Load()
    var first,firstWant []byte
    for j:=int64(0);j<n;j++{
     want:=inputs[j];size:=int(remotePageBytes)
     if len(want)>0{size=len(want)}
     got,ok:=c.getWithScratch(name,j,size,p)
     if ok!=(want!=nil)||!bytes.Equal(got,want){t.Fatal("disk result changed",lane,j)}
     if ok&&first==nil{first,firstWant=got,want}
    }
    cpu,wall:=ma1209CPU()-tcpu,time.Since(t0);runtime.ReadMemStats(&b)
    hits,miss:=stats.DiskHits.Load()-h,stats.DiskMisses.Load()-m
    if hits!=int64(len(inputs))||hits+miss!=n||!bytes.Equal(first,firstWant){t.Fatal("result accounting or old hit bytes changed",hits,miss)}
    c.close()
    t.Logf("lane=%s pair=%d reuse=%t hits=%d miss=%d cpu=%d wall=%d alloc=%d mallocs=%d retained=%d",lane,pair,reuse,hits,miss,cpu,wall,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,cap(work))
   }}
  })
 }
}
