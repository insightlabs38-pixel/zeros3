package main
import(
 "bytes"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "sort"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)
type warmRead2532 struct {io.ReadCloser; remaining int; delay time.Duration}
func (r *warmRead2532) Read(p []byte)(int,error) {
 if r.remaining>0 {r.remaining--;time.Sleep(r.delay)}
 return r.ReadCloser.Read(p)
}
func TestMA2532ObserveRegistryCadence(t *testing.T){
 for _,mode:=range []struct{groups,n int;delay time.Duration}{
  {1,36,0},{4,24,0},{8,16,0},{8,16,time.Millisecond},
 }{
  t.Run(fmt.Sprintf("%d-%s",mode.groups,mode.delay),func(t *testing.T){
   p:=newDF86ReplPeers(t,4)
   dst,e:=url.Parse(p.cfg.Dest.Endpoint);mustOK(t,e)
   bodies:=make([][][]byte,mode.groups)
   for g:=range mode.groups{
    bodies[g]=make([][]byte,mode.n)
    for i:=range mode.n{
     seed:=int64(1000+g*100+i)
     if i%3==0{seed=int64(9000+i)} // retain a measured legitimate shared set
     bodies[g][i]=genRandomBytes(seed,48000+i*127)
     _,e:=p.src.store.PutObject("source",fmt.Sprintf("objects/g%02d/k%03d",g,i),bodies[g][i],"application/octet-stream",nil)
     mustOK(t,e)
    }
   }
   var sampleMu sync.Mutex
   snapshots:=map[chan struct{}]int{}
   var hist [33]int
   var requests atomic.Int64
   p.intercept=func(_ http.ResponseWriter,r *http.Request)bool{
    if r.Host!=dst.Host{return false}
    switch r.URL.Path{
    case nativeBatchNegotiate:
     f:=&p.dst.nativeStreams
     f.mu.Lock()
     var ids [32]chan struct{}
     n:=0
     for done:=range f.active{ids[n]=done;n++}
     f.mu.Unlock()
     sampleMu.Lock()
     hist[n]++
     for _,id:=range ids[:n]{snapshots[id]++}
     sampleMu.Unlock()
    case nativeBatchStream:
     requests.Add(1)
     if mode.delay>0 {r.Body=&warmRead2532{ReadCloser:r.Body,remaining:5,delay:mode.delay}}
    }
    return false
   }
   gate:=make(chan struct{})
   done:=make(chan error,mode.groups)
   for i:=range mode.groups{
    go func(g int){
     <-gate
     cfg:=p.cfg
     cfg.SourcePrefix=fmt.Sprintf("objects/g%02d",g)
     cfg.DestPrefix=fmt.Sprintf("copies/g%02d",g)
     cfg.Workers=2
     res,e:=replicateNamespace(cfg)
     if e==nil&&(!res.OK()||res.Replicated!=mode.n){e=fmt.Errorf("namespace %d failed: %+v",g,res)}
     done<-e
    }(i)
   }
   close(gate)
   for range mode.groups{mustOK(t,<-done)}
   for g:=range mode.groups{
    for i:=range mode.n{
     _,b,e:=p.dst.store.GetObject("destination",fmt.Sprintf("copies/g%02d/k%03d",g,i));mustOK(t,e)
     if !bytes.Equal(b,bodies[g][i]){t.Fatal("replicated fixture differs")}
    }
   }
   var total,max int
   for n,count:=range hist{total+=count;if count>0{max=n}}
   var appearances []int
   for _,n:=range snapshots{appearances=append(appearances,n)}
   sort.Ints(appearances)
   median,largest:=0,0
   if len(appearances)>0{median=appearances[len(appearances)/2];largest=appearances[len(appearances)-1]}
   if total==0||requests.Load()==0{t.Fatal("fixture not using native negotiation and stream")}
   t.Logf("MA2532 groups=%d delay_ms=%d objects=%d negotiates=%d streams=%d nonidle=%d maxactive=%d exposed=%d median_appearances=%d max_appearances=%d",
     mode.groups,mode.delay.Milliseconds(),mode.groups*mode.n,total,requests.Load(),total-hist[0],max,len(appearances),median,largest)
  })
 }
}
