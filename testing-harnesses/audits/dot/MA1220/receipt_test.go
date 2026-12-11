package main
import("fmt";"slices";"strings";"runtime";"sync/atomic";"syscall";"testing";"time")
var ma1220Mode atomic.Int64
func ma1220CPU()int64{
 var r syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA1220ReadIndexLRUKernel(t *testing.T){
 const ops=4096
 for _,n:=range []int{1,32,512,4096}{for _,lane:=range []string{"same","pair","rotate"}{t.Run(fmt.Sprintf("%d/%s",n,lane),func(t *testing.T){
  c:=&remoteReadIndexes
  ids:=make([]remoteReadIndexKey,n)
  values:=make([]*remoteReadIndex,n)
  sha:=strings.Repeat("a",64)
  for i:=range ids{ids[i]=remoteReadIndexKey{fmt.Sprintf("fixture-%06d",i),sha};values[i]=&remoteReadIndex{bytes:int64(i+1)}}
  body:=&remoteBody{side:remoteSidecar{ReadIndexBytes:1,ReadIndexSHA256:sha}}
  var expected []remoteReadIndexKey
  for pair:=0;pair<7;pair++{for a:=0;a<3;a++{
   mode:=int64((pair+a)%3);ma1220Mode.Store(mode)
   c.Lock();clear(c.m);c.order=append(c.order[:0],ids...);c.used=0
   for i,k:=range ids{c.m[k]=values[i];c.used+=values[i].bytes}
   before:=c.used;c.Unlock()
   var one,two runtime.MemStats
   runtime.GC();runtime.ReadMemStats(&one)
   cpu0,t0:=ma1220CPU(),time.Now()
   for i:=0;i<ops;i++{
    j:=n-1
    if lane=="pair"&&n>1{j=n-1-i%2}
    if lane=="rotate"{j=(17*i)%n}
    out:=body.readIndex(ids[j].path)
    if out!=values[j]{t.Fatal("cached pointer changed",lane,j)}
   }
   cpu,wall:=ma1220CPU()-cpu0,time.Since(t0)
   runtime.ReadMemStats(&two)
   c.Lock()
   if c.used!=before||len(c.m)!=n||len(c.order)!=n{t.Fatal("residency changed")}
   if pair==0&&a==0{expected=slices.Clone(c.order)}else if !slices.Equal(c.order,expected){t.Fatal("LRU ordering changed",lane,n,mode)}
   c.Unlock()
   t.Logf("rows=%d lane=%s pair=%d mode=%d cpu=%d wall=%d alloc=%d",n,lane,pair,mode,cpu,wall,two.TotalAlloc-one.TotalAlloc)
  }}
  c.Lock();clear(c.m);c.order=nil;c.used=0;c.Unlock();ma1220Mode.Store(0)
 })}}
}
